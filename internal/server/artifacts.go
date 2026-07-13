package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/JadenJSJ/webclip/internal/api"
	artifactpkg "github.com/JadenJSJ/webclip/internal/artifacts"
	"github.com/JadenJSJ/webclip/internal/config"
	"github.com/JadenJSJ/webclip/internal/events"
	"github.com/JadenJSJ/webclip/internal/files"
	"github.com/JadenJSJ/webclip/internal/model"
	"github.com/JadenJSJ/webclip/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	maxArtifactTitleBytes       = 512
	maxArtifactDescriptionBytes = 16 << 10
)

func (a *App) registerArtifactRoutes(router chi.Router) {
	router.Post("/api/artifacts", a.handleCreateArtifact)
	router.Get("/api/artifacts/{id}", a.handleGetArtifact)
	router.Patch("/api/artifacts/{id}", a.handlePatchArtifact)
	router.Get("/api/artifacts/{id}/revisions", a.handleListArtifactRevisions)
	router.Post("/api/artifacts/{id}/revisions", a.handleCreateArtifactRevision)
	router.Post("/api/artifacts/{id}/revisions/{revision}/restore", a.handleRestoreArtifactRevision)
	router.Get("/api/artifacts/{id}/download", a.handleDownloadArtifact)
	router.Get("/api/artifacts/{id}/revisions/{revision}/download", a.handleDownloadArtifactRevision)
}

func (a *App) handleCreateArtifact(w http.ResponseWriter, r *http.Request) {
	prepared, form, ok := a.prepareArtifactRequest(w, r)
	if !ok {
		return
	}
	keepSnapshot := false
	defer func() {
		if !keepSnapshot {
			_ = os.RemoveAll(prepared.Path)
		}
	}()
	title := strings.TrimSpace(form.title)
	if title == "" {
		title = prepared.Title
	}
	if title == "" {
		title = prepared.Revision.SourceName
	}
	description := strings.TrimSpace(form.description)
	if description == "" {
		description = prepared.Description
	}
	if err := validateArtifactMetadata(title, description); err != nil {
		api.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	now := time.Now().UTC()
	clip := model.Clip{
		ID: uuid.NewString(), Kind: model.KindArtifact, Hash: prepared.Revision.Hash, Title: title,
		ContentPreview: files.Preview(description, 8), MimeType: model.ArtifactEntryMimeType(prepared.Revision.EntryKind),
		FileName: prepared.Revision.SourceName, FileSize: prepared.Revision.SourceSize,
		CreatedAt: now, UpdatedAt: now, Rank: float64(now.UnixMicro()),
	}
	prepared.Revision.CreatedAt = now
	if form.expiresAt != nil {
		clip.ExpiresAt = form.expiresAt
	} else if !form.expiryExplicit && a.cfg.DefaultTTL > 0 {
		expires := now.Add(a.cfg.DefaultTTL)
		clip.ExpiresAt = &expires
	}
	if err := a.store.CreateArtifact(r.Context(), clip, description, prepared.Revision); err != nil {
		api.Error(w, http.StatusInternalServerError, "create artifact failed")
		return
	}
	keepSnapshot = true
	clip.Artifact, _ = a.store.GetArtifactSummary(r.Context(), clip.ID)
	dto := a.dto(clip)
	a.events.Publish(events.Event{Type: "created", ID: clip.ID, Data: map[string]any{"clip": dto}})
	a.events.Publish(events.Event{Type: "artifact_revision_created", ID: clip.ID, Data: map[string]any{"revision": a.revisionDTO(prepared.Revision)}})
	api.JSON(w, http.StatusCreated, dto)
}

func (a *App) handleCreateArtifactRevision(w http.ResponseWriter, r *http.Request) {
	if _, err := a.artifactClip(r, chi.URLParam(r, "id")); err != nil {
		handleStoreError(w, err)
		return
	}
	prepared, _, ok := a.prepareArtifactRequest(w, r)
	if !ok {
		return
	}
	keepSnapshot := false
	defer func() {
		if !keepSnapshot {
			_ = os.RemoveAll(prepared.Path)
		}
	}()
	revision, err := a.store.AppendArtifactRevision(r.Context(), chi.URLParam(r, "id"), prepared.Revision)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	keepSnapshot = true
	clip, _ := a.store.Get(r.Context(), revision.ArtifactID)
	clip.Artifact, _ = a.store.GetArtifactSummary(r.Context(), revision.ArtifactID)
	dto := a.dto(clip)
	a.events.Publish(events.Event{Type: "updated", ID: clip.ID, Data: map[string]any{"clip": dto}})
	a.events.Publish(events.Event{Type: "artifact_revision_created", ID: clip.ID, Data: map[string]any{"revision": a.revisionDTO(revision)}})
	api.JSON(w, http.StatusCreated, map[string]any{"artifact": dto, "revision": a.revisionDTO(revision)})
}

type artifactUploadForm struct {
	title          string
	description    string
	expiresAt      *time.Time
	expiryExplicit bool
}

func (a *App) prepareArtifactRequest(w http.ResponseWriter, r *http.Request) (artifactpkg.Prepared, artifactUploadForm, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, a.cfg.MaxFileBytes+(2<<20))
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			api.Error(w, http.StatusRequestEntityTooLarge, "artifact too large")
		} else {
			api.Error(w, http.StatusBadRequest, "invalid artifact upload")
		}
		return artifactpkg.Prepared{}, artifactUploadForm{}, false
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	upload, header, err := r.FormFile("file")
	if err != nil {
		api.Error(w, http.StatusBadRequest, "artifact file is required")
		return artifactpkg.Prepared{}, artifactUploadForm{}, false
	}
	defer upload.Close()
	prepared, err := artifactpkg.Prepare(a.store.ArtifactDir(), upload, header.Filename, a.cfg.MaxFileBytes)
	if err != nil {
		switch {
		case errors.Is(err, artifactpkg.ErrTooLarge):
			api.Error(w, http.StatusRequestEntityTooLarge, err.Error())
		case errors.Is(err, artifactpkg.ErrInvalidPackage), errors.Is(err, artifactpkg.ErrManifestRequired):
			api.Error(w, http.StatusBadRequest, err.Error())
		default:
			api.Error(w, http.StatusInternalServerError, "prepare artifact failed")
		}
		return artifactpkg.Prepared{}, artifactUploadForm{}, false
	}
	form := artifactUploadForm{title: r.FormValue("title"), description: r.FormValue("description")}
	if raw, exists := r.MultipartForm.Value["expiresAt"]; exists {
		form.expiryExplicit = true
		if value := strings.TrimSpace(firstString(raw)); value != "" {
			expires, err := parseExpiresAt(value)
			if err != nil {
				_ = os.RemoveAll(prepared.Path)
				api.Error(w, http.StatusBadRequest, "invalid expiresAt")
				return artifactpkg.Prepared{}, artifactUploadForm{}, false
			}
			form.expiresAt = expires
		}
	}
	return prepared, form, true
}

func (a *App) handleGetArtifact(w http.ResponseWriter, r *http.Request) {
	clip, err := a.artifactClip(r, chi.URLParam(r, "id"))
	if err != nil {
		handleStoreError(w, err)
		return
	}
	api.JSON(w, http.StatusOK, a.dto(clip))
}

func (a *App) handlePatchArtifact(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	clip, err := a.artifactClip(r, id)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		ExpiresAt   *string `json:"expiresAt"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxArtifactDescriptionBytes+4096)).Decode(&req); err != nil {
		api.Error(w, http.StatusBadRequest, "invalid artifact patch")
		return
	}
	title := clip.Title
	description := clip.Artifact.Description
	expiresAt := clip.ExpiresAt
	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		description = strings.TrimSpace(*req.Description)
	}
	if req.ExpiresAt != nil {
		value, err := parseExpiresAt(*req.ExpiresAt)
		if err != nil {
			api.Error(w, http.StatusBadRequest, "invalid expiresAt")
			return
		}
		expiresAt = value
	}
	if err := validateArtifactMetadata(title, description); err != nil {
		api.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.store.UpdateArtifactMetadata(r.Context(), id, title, description, expiresAt); err != nil {
		handleStoreError(w, err)
		return
	}
	clip, _ = a.artifactClip(r, id)
	dto := a.dto(clip)
	a.events.Publish(events.Event{Type: "updated", ID: id, Data: map[string]any{"clip": dto}})
	api.JSON(w, http.StatusOK, dto)
}

func (a *App) handleListArtifactRevisions(w http.ResponseWriter, r *http.Request) {
	if _, err := a.artifactClip(r, chi.URLParam(r, "id")); err != nil {
		handleStoreError(w, err)
		return
	}
	items, err := a.store.ListArtifactRevisions(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		handleStoreError(w, err)
		return
	}
	result := make([]model.ArtifactRevisionDTO, 0, len(items))
	for _, item := range items {
		result = append(result, a.revisionDTO(item))
	}
	api.JSON(w, http.StatusOK, map[string]any{"items": result})
}

func (a *App) handleRestoreArtifactRevision(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := a.artifactClip(r, id); err != nil {
		handleStoreError(w, err)
		return
	}
	number, ok := parseRevision(w, chi.URLParam(r, "revision"))
	if !ok {
		return
	}
	source, err := a.store.GetArtifactRevision(r.Context(), id, number)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	source.CreatedAt = time.Now().UTC()
	revision, err := a.store.AppendArtifactRevision(r.Context(), id, source)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	clip, _ := a.artifactClip(r, id)
	dto := a.dto(clip)
	a.events.Publish(events.Event{Type: "updated", ID: id, Data: map[string]any{"clip": dto}})
	a.events.Publish(events.Event{Type: "artifact_revision_created", ID: id, Data: map[string]any{"revision": a.revisionDTO(revision)}})
	api.JSON(w, http.StatusCreated, map[string]any{"artifact": dto, "revision": a.revisionDTO(revision)})
}

func (a *App) handleDownloadArtifact(w http.ResponseWriter, r *http.Request) {
	revision, err := a.store.LatestArtifactRevision(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		handleStoreError(w, err)
		return
	}
	a.serveArtifactDownload(w, r, revision)
}

func (a *App) handleDownloadArtifactRevision(w http.ResponseWriter, r *http.Request) {
	number, ok := parseRevision(w, chi.URLParam(r, "revision"))
	if !ok {
		return
	}
	revision, err := a.store.GetArtifactRevision(r.Context(), chi.URLParam(r, "id"), number)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	a.serveArtifactDownload(w, r, revision)
}

func (a *App) serveArtifactDownload(w http.ResponseWriter, r *http.Request, revision model.ArtifactRevision) {
	if clip, err := a.store.Get(r.Context(), revision.ArtifactID); err != nil || artifactExpired(clip) {
		handleStoreError(w, store.ErrNotFound)
		return
	}
	filePath := filepath.Join(a.store.ArtifactPath(revision.StorageKey), "source", filepath.Base(revision.SourceName))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": revision.SourceName}))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, filePath)
}

func (a *App) handleArtifactContent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	number, ok := parseRevision(w, chi.URLParam(r, "revision"))
	if !ok {
		return
	}
	clip, err := a.store.Get(r.Context(), id)
	if err != nil || clip.Kind != model.KindArtifact || artifactExpired(clip) {
		handleStoreError(w, store.ErrNotFound)
		return
	}
	revision, err := a.store.GetArtifactRevision(r.Context(), id, number)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	relative := chi.URLParam(r, "*")
	if relative == "" {
		target := config.JoinBase(a.cfg.BasePath, fmt.Sprintf("content/%s/%d/%s", url.PathEscape(id), number, escapeArtifactPath(revision.EntryPath)))
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, target, http.StatusTemporaryRedirect)
		return
	}
	clean := path.Clean(relative)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(clean, "\\") {
		http.NotFound(w, r)
		return
	}
	root := filepath.Join(a.store.ArtifactPath(revision.StorageKey), "files")
	filePath := filepath.Join(root, filepath.FromSlash(clean))
	if !strings.HasPrefix(filePath, root+string(os.PathSeparator)) {
		http.NotFound(w, r)
		return
	}
	info, err := os.Stat(filePath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if info.IsDir() {
		if !strings.HasSuffix(r.URL.Path, "/") {
			http.Redirect(w, r, r.URL.Path+"/", http.StatusTemporaryRedirect)
			return
		}
		for _, index := range []string{"index.html", "index.htm"} {
			candidate := filepath.Join(filePath, index)
			if candidateInfo, err := os.Stat(candidate); err == nil && candidateInfo.Mode().IsRegular() {
				filePath = candidate
				info = candidateInfo
				break
			}
		}
		if info.IsDir() {
			http.NotFound(w, r)
			return
		}
	}
	w.Header().Set("Cache-Control", "public, no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(filePath)))
	if contentType == "" {
		file, err := os.Open(filePath)
		if err == nil {
			buffer := make([]byte, 512)
			n, _ := io.ReadFull(file, buffer)
			_ = file.Close()
			contentType = http.DetectContentType(buffer[:n])
		}
	}
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": filepath.Base(filePath)}))
	http.ServeFile(w, r, filePath)
}

func (a *App) artifactClip(r *http.Request, id string) (model.Clip, error) {
	clip, err := a.store.Get(r.Context(), id)
	if err != nil || clip.Kind != model.KindArtifact || artifactExpired(clip) {
		return model.Clip{}, store.ErrNotFound
	}
	clip.Artifact, err = a.store.GetArtifactSummary(r.Context(), id)
	if clip.Artifact != nil {
		clip.ContentPreview = files.Preview(clip.Artifact.Description, 8)
	}
	return clip, err
}

func (a *App) revisionDTO(revision model.ArtifactRevision) model.ArtifactRevisionDTO {
	base := config.JoinBase(a.cfg.BasePath, fmt.Sprintf("content/%s/%d/", url.PathEscape(revision.ArtifactID), revision.Revision))
	return model.ArtifactRevisionDTO{ArtifactRevision: revision, Links: model.ArtifactRevisionLinks{
		Viewer:   config.JoinBase(a.cfg.BasePath, fmt.Sprintf("view/%s/%d", url.PathEscape(revision.ArtifactID), revision.Revision)),
		Content:  base,
		Download: config.JoinBase(a.cfg.BasePath, fmt.Sprintf("api/artifacts/%s/revisions/%d/download", url.PathEscape(revision.ArtifactID), revision.Revision)),
	}}
}

func validateArtifactMetadata(title, description string) error {
	if title == "" {
		return errors.New("title is required")
	}
	if len(title) > maxArtifactTitleBytes {
		return errors.New("title is too long")
	}
	if len(description) > maxArtifactDescriptionBytes {
		return errors.New("description is too long")
	}
	return nil
}

func parseRevision(w http.ResponseWriter, raw string) (int, bool) {
	revision, err := strconv.Atoi(raw)
	if err != nil || revision < 0 {
		api.Error(w, http.StatusBadRequest, "invalid revision")
		return 0, false
	}
	return revision, true
}

func artifactExpired(clip model.Clip) bool {
	return clip.ExpiresAt != nil && !clip.ExpiresAt.After(time.Now().UTC())
}

func escapeArtifactPath(value string) string {
	parts := strings.Split(value, "/")
	for index := range parts {
		parts[index] = url.PathEscape(parts[index])
	}
	return strings.Join(parts, "/")
}

func firstString(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}
