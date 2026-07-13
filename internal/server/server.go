package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JadenJSJ/webclip/internal/api"
	"github.com/JadenJSJ/webclip/internal/buildinfo"
	"github.com/JadenJSJ/webclip/internal/config"
	"github.com/JadenJSJ/webclip/internal/events"
	"github.com/JadenJSJ/webclip/internal/files"
	"github.com/JadenJSJ/webclip/internal/model"
	"github.com/JadenJSJ/webclip/internal/store"
	"github.com/JadenJSJ/webclip/web"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type App struct {
	cfg       config.Config
	store     *store.Store
	events    *events.Broker
	pending   *pendingUploads
	mux       http.Handler
	cancel    context.CancelFunc
	workers   sync.WaitGroup
	closeOnce sync.Once
}

const deletedClipRetention = 24 * time.Hour

func New(cfg config.Config) (*App, error) {
	st, err := store.Open(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	workerCtx, cancel := context.WithCancel(context.Background())
	app := &App{cfg: cfg, store: st, events: events.NewBroker(), pending: newPendingUploads(), cancel: cancel}
	app.mux = app.routes()
	app.workers.Add(1)
	go func() {
		defer app.workers.Done()
		app.expiryLoop(workerCtx)
	}()
	return app, nil
}

func (a *App) Close() {
	a.closeOnce.Do(func() {
		a.cancel()
		a.events.Close()
		a.workers.Wait()
		_ = a.store.Close()
	})
}

func (a *App) CloseRealtime() {
	if a.events != nil {
		a.events.Close()
	}
}

func (a *App) Handler() http.Handler {
	return a.mux
}

func (a *App) routes() http.Handler {
	root := chi.NewRouter()
	base := a.cfg.BasePath
	app := chi.NewRouter()

	root.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok\n")
	})
	app.Get("/api/config", a.handleConfig)
	a.registerClipRoutes(app)
	a.registerArtifactRoutes(app)
	app.Get("/api/events", a.events.ServeHTTP)
	app.Get("/llms.txt", a.handleLLMSText)
	app.Handle("/docs/*", a.projectResources())
	app.Handle("/skills/webclip-upload/*", a.projectResources())
	app.Get("/content/{id}/{revision}", a.handleArtifactContent)
	app.Get("/content/{id}/{revision}/", a.handleArtifactContent)
	app.Get("/content/{id}/{revision}/*", a.handleArtifactContent)
	app.Handle("/*", a.frontend())

	if base == "/" {
		root.Mount("/", app)
		return root
	}
	prefix := strings.TrimSuffix(base, "/")
	root.Get(prefix, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, base, http.StatusMovedPermanently)
	})
	root.Mount(prefix, http.StripPrefix(prefix, app))
	root.NotFound(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	return root
}

func (a *App) registerClipRoutes(router chi.Router) {
	router.Get("/api/clips", a.handleList)
	router.Post("/api/clips/content-batch", a.handleBatchTextContent)
	router.Post("/api/clips/text", a.handleCreateText)
	router.Post("/api/clips/files", a.handleCreateFiles)
	router.Get("/api/clips/{id}", a.handleGet)
	router.Get("/api/clips/{id}/content", a.handleContent)
	router.Get("/api/clips/{id}/content/{filename}", a.handleContent)
	router.Get("/api/clips/{id}/thumbnail", a.handleThumbnail)
	router.Patch("/api/clips/{id}", a.handlePatch)
	router.Patch("/api/clips/{id}/pin", a.handlePin)
	router.Patch("/api/clips/{id}/rank", a.handleRank)
	router.Post("/api/clips/{id}/restore", a.handleRestore)
	router.Delete("/api/clips/{id}", a.handleDelete)
}

func (a *App) handleConfig(w http.ResponseWriter, r *http.Request) {
	api.JSON(w, http.StatusOK, map[string]any{
		"name":             "webclip",
		"description":      "Self-hosted web based clipboard for AI agents and cross device sharing",
		"basePath":         a.cfg.BasePath,
		"maxTextBytes":     a.cfg.MaxTextBytes,
		"maxFileBytes":     a.cfg.MaxFileBytes,
		"defaultPageLimit": a.cfg.DefaultPageLimit,
		"maxPageLimit":     a.cfg.MaxPageLimit,
		"version":          buildinfo.Version,
		"commit":           buildinfo.Commit,
		"buildDate":        buildinfo.BuildDate,
		"autoUpdate":       a.cfg.AutoUpdate,
		"updateRepository": a.cfg.UpdateRepository,
		"serverTime":       time.Now().UTC(),
	})
}

func (a *App) handleList(w http.ResponseWriter, r *http.Request) {
	limit := parseInt(r.URL.Query().Get("limit"), a.cfg.DefaultPageLimit)
	if limit > a.cfg.MaxPageLimit {
		limit = a.cfg.MaxPageLimit
	}
	var olderThan *time.Time
	if raw := r.URL.Query().Get("olderThan"); raw != "" && raw != "off" {
		t, err := parseOlderThan(raw)
		if err != nil {
			api.Error(w, http.StatusBadRequest, "invalid olderThan")
			return
		}
		olderThan = &t
	}
	result, err := a.store.List(r.Context(), store.ListOptions{
		Limit:     limit,
		Cursor:    r.URL.Query().Get("cursor"),
		Type:      r.URL.Query().Get("type"),
		OlderThan: olderThan,
	})
	if err != nil {
		api.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	items := make([]model.ClipDTO, 0, len(result.Items))
	for _, clip := range result.Items {
		a.attachArtifactSummary(r.Context(), &clip)
		items = append(items, a.dto(clip))
	}
	api.JSON(w, http.StatusOK, map[string]any{
		"items":      items,
		"nextCursor": result.NextCursor,
		"hasMore":    result.HasMore,
		"total":      result.Total,
		"serverTime": time.Now().UTC(),
	})
}

func (a *App) handleCreateText(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content   string  `json:"content"`
		Title     string  `json:"title"`
		ExpiresAt *string `json:"expiresAt"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, a.cfg.MaxTextBytes+4096)).Decode(&req); err != nil {
		api.Error(w, http.StatusBadRequest, "invalid text request")
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" {
		api.Error(w, http.StatusBadRequest, "content is required")
		return
	}
	if int64(len(req.Content)) > a.cfg.MaxTextBytes {
		api.Error(w, http.StatusRequestEntityTooLarge, "text too large")
		return
	}
	now := time.Now().UTC()
	sum := sha256.Sum256([]byte(req.Content))
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "Text clip"
	}
	clip := model.Clip{
		ID:             uuid.NewString(),
		Kind:           model.KindText,
		Hash:           hex.EncodeToString(sum[:]),
		Title:          title,
		Content:        req.Content,
		ContentPreview: files.Preview(req.Content, 15),
		MimeType:       "text/plain",
		CreatedAt:      now,
		UpdatedAt:      now,
		Rank:           float64(now.UnixMicro()),
	}
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		expires, err := parseExpiresAt(*req.ExpiresAt)
		if err != nil {
			api.Error(w, http.StatusBadRequest, "invalid expiresAt")
			return
		}
		clip.ExpiresAt = expires
	} else if req.ExpiresAt == nil && a.cfg.DefaultTTL > 0 {
		expires := now.Add(a.cfg.DefaultTTL)
		clip.ExpiresAt = &expires
	}
	if err := a.store.Create(r.Context(), clip); err != nil {
		api.Error(w, http.StatusInternalServerError, "create clip failed")
		return
	}
	dto := a.dto(clip)
	a.events.Publish(events.Event{Type: "created", ID: clip.ID, Data: map[string]any{"clip": dto}})
	api.JSON(w, http.StatusCreated, dto)
}

func (a *App) handleCreateFiles(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, a.cfg.MaxFileBytes+(8<<20))
	reader, err := r.MultipartReader()
	if err != nil {
		api.Error(w, http.StatusBadRequest, "invalid multipart request")
		return
	}
	var expiresAt *time.Time
	if a.cfg.DefaultTTL > 0 {
		value := time.Now().UTC().Add(a.cfg.DefaultTTL)
		expiresAt = &value
	}
	uploadID := uuid.NewString()
	var uploadIDExplicit bool
	var fileSize int64
	created := make([]model.ClipDTO, 0, 1)
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				api.Error(w, http.StatusRequestEntityTooLarge, "file too large")
				return
			}
			api.Error(w, http.StatusBadRequest, "invalid multipart request")
			return
		}
		name := part.FormName()
		if name != "files" {
			value, err := io.ReadAll(io.LimitReader(part, 4096))
			_ = part.Close()
			if err != nil {
				api.Error(w, http.StatusBadRequest, "invalid multipart field")
				return
			}
			switch name {
			case "expiresAt":
				if raw := string(value); raw != "" {
					t, err := parseExpiresAt(raw)
					if err != nil {
						api.Error(w, http.StatusBadRequest, "invalid expiresAt")
						return
					}
					expiresAt = t
				} else {
					expiresAt = nil
				}
			case "uploadId":
				if raw := strings.TrimSpace(string(value)); raw != "" {
					if _, err := uuid.Parse(raw); err != nil {
						api.Error(w, http.StatusBadRequest, "invalid uploadId")
						return
					}
					uploadID = raw
					uploadIDExplicit = true
				}
			case "fileSize":
				fileSize, _ = strconv.ParseInt(strings.TrimSpace(string(value)), 10, 64)
				if fileSize < 0 {
					fileSize = 0
				}
			}
			continue
		}
		filename := part.FileName()
		if filename == "" {
			_ = part.Close()
			continue
		}
		if len(created) > 0 || !uploadIDExplicit {
			uploadID = uuid.NewString()
		}
		upload, err := a.pending.start(uploadID, filename, fileSize, expiresAt)
		if errors.Is(err, errUploadConflict) {
			_ = part.Close()
			api.Error(w, http.StatusConflict, err.Error())
			return
		}
		if fileSize > a.cfg.MaxFileBytes {
			_ = part.Close()
			a.pending.fail(upload, errors.New("file too large"))
			a.events.Publish(events.Event{Type: "upload_failed", ID: uploadID, Data: map[string]any{"error": "file too large"}})
			api.Error(w, http.StatusRequestEntityTooLarge, "file too large")
			return
		}
		a.events.Publish(events.Event{Type: "upload_started", ID: uploadID, Data: map[string]any{
			"fileName":  filename,
			"fileSize":  fileSize,
			"uploaded":  0,
			"expiresAt": a.pending.expiresAt(upload),
			"startedAt": time.Now().UTC(),
		}})
		tmp, err := os.CreateTemp(a.store.BlobDir(), "upload-*")
		if err != nil {
			_ = part.Close()
			a.pending.fail(upload, errors.New("create temp file failed"))
			a.events.Publish(events.Event{Type: "upload_failed", ID: uploadID, Data: map[string]any{"error": "create temp file failed"}})
			api.Error(w, http.StatusInternalServerError, "create temp file failed")
			return
		}
		var lastProgress time.Time
		progressReader := &uploadProgressReader{reader: io.LimitReader(part, a.cfg.MaxFileBytes+1), shouldStop: func() bool {
			return a.pending.canceled(upload)
		}, onRead: func(uploaded int64) {
			now := time.Now()
			if uploaded < fileSize && now.Sub(lastProgress) < 150*time.Millisecond {
				return
			}
			lastProgress = now
			a.events.Publish(events.Event{Type: "upload_progress", ID: uploadID, Data: map[string]any{
				"fileName":  filename,
				"fileSize":  fileSize,
				"uploaded":  uploaded,
				"expiresAt": a.pending.expiresAt(upload),
			}})
		}}
		mimeType, hash, err := files.CopyDetectHash(progressReader, tmp, filename)
		_ = part.Close()
		_ = tmp.Close()
		if err != nil {
			_ = os.Remove(tmp.Name())
			if errors.Is(err, errUploadCanceled) {
				a.events.Publish(events.Event{Type: "upload_failed", ID: uploadID, Data: map[string]any{"error": "upload canceled"}})
				return
			}
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				a.pending.fail(upload, errors.New("file too large"))
				a.events.Publish(events.Event{Type: "upload_failed", ID: uploadID, Data: map[string]any{"error": "file too large"}})
				api.Error(w, http.StatusRequestEntityTooLarge, "file too large")
				return
			}
			a.pending.fail(upload, errors.New("save upload failed"))
			a.events.Publish(events.Event{Type: "upload_failed", ID: uploadID, Data: map[string]any{"error": "save upload failed"}})
			api.Error(w, http.StatusInternalServerError, "save upload failed")
			return
		}
		if progressReader.uploaded > a.cfg.MaxFileBytes {
			_ = os.Remove(tmp.Name())
			a.pending.fail(upload, errors.New("file too large"))
			a.events.Publish(events.Event{Type: "upload_failed", ID: uploadID, Data: map[string]any{"error": "file too large"}})
			api.Error(w, http.StatusRequestEntityTooLarge, "file too large")
			return
		}
		now := time.Now().UTC()
		id := uploadID
		diskName := id + files.SafeExt(filename, mimeType)
		finalPath := a.store.BlobPath(diskName)
		if err := os.Rename(tmp.Name(), finalPath); err != nil {
			_ = os.Remove(tmp.Name())
			a.pending.fail(upload, errors.New("store upload failed"))
			a.events.Publish(events.Event{Type: "upload_failed", ID: uploadID, Data: map[string]any{"error": "store upload failed"}})
			api.Error(w, http.StatusInternalServerError, "store upload failed")
			return
		}
		kind := files.KindFor(filename, mimeType)
		uploadState := a.pending.state(upload)
		clip := model.Clip{
			ID:             id,
			Kind:           kind,
			Hash:           hash,
			Title:          filename,
			ContentPreview: previewForFile(finalPath, kind, mimeType, filename),
			MimeType:       mimeType,
			FileName:       filename,
			DiskName:       diskName,
			FileSize:       progressReader.uploaded,
			CreatedAt:      now,
			UpdatedAt:      now,
			ExpiresAt:      uploadState.expiresAt,
			Rank:           float64(now.UnixMicro()),
		}
		if err := a.store.Create(r.Context(), clip); err != nil {
			_ = os.Remove(finalPath)
			a.pending.fail(upload, errors.New("create clip failed"))
			a.events.Publish(events.Event{Type: "upload_failed", ID: uploadID, Data: map[string]any{"error": "create clip failed"}})
			api.Error(w, http.StatusInternalServerError, "create clip failed")
			return
		}
		dto := a.dto(clip)
		if !a.pending.complete(upload, clip) {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			purgeErr := a.store.Purge(cleanupCtx, clip.ID)
			cancel()
			if purgeErr == nil {
				_ = os.Remove(finalPath)
			} else {
				log.Printf("clean canceled upload %s: %v", clip.ID, purgeErr)
			}
			api.Error(w, http.StatusConflict, "upload no longer active")
			return
		}
		a.events.Publish(events.Event{Type: "upload_completed", ID: uploadID, Data: map[string]any{
			"fileName": filename,
			"fileSize": progressReader.uploaded,
			"uploaded": progressReader.uploaded,
			"clipId":   clip.ID,
		}})
		a.events.Publish(events.Event{Type: "created", ID: clip.ID, Data: map[string]any{
			"uploadId": uploadID,
			"clip":     dto,
		}})
		created = append(created, dto)
	}
	if len(created) == 0 {
		api.Error(w, http.StatusBadRequest, "files are required")
		return
	}
	api.JSON(w, http.StatusCreated, map[string]any{"items": created})
}

func (a *App) handleGet(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	clip, err := a.store.Get(r.Context(), id)
	if err != nil {
		if upload, ok := a.pending.get(id); ok {
			api.JSON(w, http.StatusOK, a.pendingDTO(upload))
			return
		}
		handleStoreError(w, err)
		return
	}
	a.attachArtifactSummary(r.Context(), &clip)
	api.JSON(w, http.StatusOK, a.dto(clip))
}

func (a *App) handleContent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	clip, err := a.store.Get(r.Context(), id)
	if err != nil {
		if upload, ok := a.pending.get(id); ok {
			a.handlePendingContent(w, r, upload)
			return
		}
		handleStoreError(w, err)
		return
	}
	a.serveClipContent(w, r, clip)
}

func (a *App) serveClipContent(w http.ResponseWriter, r *http.Request, clip model.Clip) {
	if clip.Kind == model.KindText {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.URL.Query().Get("download") == "1" {
			w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": clip.Title + ".txt"}))
		}
		http.ServeContent(w, r, "", clip.CreatedAt, strings.NewReader(clip.Content))
		return
	}
	path := a.store.BlobPath(clip.DiskName)
	if clip.MimeType != "" {
		w.Header().Set("Content-Type", clip.MimeType)
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	disposition := "inline"
	if r.URL.Query().Get("download") == "1" {
		disposition = "attachment"
	}
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": clip.FileName}))
	http.ServeFile(w, r, path)
}

func (a *App) handlePendingContent(w http.ResponseWriter, r *http.Request, upload pendingUploadSnapshot) {
	if wantsUploadProgressPage(r) {
		a.servePendingProgressPage(w, upload)
		return
	}
	select {
	case <-r.Context().Done():
		return
	case <-upload.done:
		state := a.pending.state(upload.item)
		if state.err != nil {
			api.Error(w, http.StatusInternalServerError, state.err.Error())
			return
		}
		if state.clip == nil {
			api.Error(w, http.StatusInternalServerError, "upload did not complete")
			return
		}
		a.serveClipContent(w, r, *state.clip)
	}
}

func wantsUploadProgressPage(r *http.Request) bool {
	ua := strings.ToLower(r.UserAgent())
	if strings.Contains(ua, "curl") || strings.Contains(ua, "wget") || strings.Contains(ua, "httpie") {
		return false
	}
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}

func (a *App) servePendingProgressPage(w http.ResponseWriter, upload pendingUploadSnapshot) {
	eventsURL := html.EscapeString(config.JoinBase(a.cfg.BasePath, "api/events"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprintf(w, `<!doctype html>
<html>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>%s</title>
<style>
body{margin:0;min-height:100vh;display:grid;place-items:center;background:#020617;color:#dbeafe;font:15px/1.5 system-ui,-apple-system,Segoe UI,sans-serif}
main{width:min(28rem,calc(100vw - 2rem));border:1px solid #334155;border-radius:16px;background:#0f172a;padding:22px;box-shadow:0 24px 70px -42px #0ea5e9}
h1{margin:0 0 6px;font-size:18px;color:#f8fafc;overflow-wrap:anywhere}.meta{color:#94a3b8}.bar{height:9px;margin:18px 0 10px;border-radius:999px;background:#334155;overflow:hidden}.fill{height:100%%;width:0;background:linear-gradient(90deg,#0ea5e9,#22c55e)}
</style>
</head>
<body><main><h1>%s</h1><div class="meta" id="state">Upload in progress</div><div class="bar"><div class="fill" id="fill"></div></div><div class="meta" id="bytes">0 / %d bytes</div></main>
<script>
const id = %q;
const total = %d;
const fill = document.getElementById('fill');
const state = document.getElementById('state');
const bytes = document.getElementById('bytes');
const es = new EventSource(%q);
function update(uploaded, size) {
  const max = size || total || 0;
  const pct = max > 0 ? Math.min(100, Math.round(uploaded / max * 100)) : 0;
  fill.style.width = pct + '%%';
  bytes.textContent = uploaded + ' / ' + max + ' bytes';
}
for (const name of ['upload_started','upload_progress','upload_completed','upload_failed']) {
  es.addEventListener(name, (event) => {
    const payload = JSON.parse(event.data);
    if (payload.id !== id) return;
    const data = payload.data || {};
    if (name === 'upload_failed') {
      state.textContent = data.error || 'Upload failed';
      es.close();
      return;
    }
    update(Number(data.uploaded || 0), Number(data.fileSize || total || 0));
    if (name === 'upload_completed') {
      state.textContent = 'Upload complete. Downloading...';
      es.close();
      setTimeout(() => location.reload(), 250);
    }
  });
}
</script></body></html>`,
		html.EscapeString(upload.fileName),
		html.EscapeString(upload.fileName),
		upload.fileSize,
		upload.id,
		upload.fileSize,
		eventsURL,
	)
}

func (a *App) handleThumbnail(w http.ResponseWriter, r *http.Request) {
	clip, err := a.store.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		handleStoreError(w, err)
		return
	}
	if clip.Kind != model.KindImage {
		api.Error(w, http.StatusNotFound, "thumbnail not available")
		return
	}
	src := a.store.BlobPath(clip.DiskName)
	dst := a.store.JPEGThumbPath(clip.ID)
	format := files.ThumbnailJPEG
	contentType := "image/jpeg"
	if acceptsWebP(r.Header.Get("Accept")) {
		dst = a.store.ThumbPath(clip.ID)
		format = files.ThumbnailWebP
		contentType = "image/webp"
	}
	if err := files.Thumbnail(src, dst, a.cfg.ThumbMaxSize, format); err != nil {
		api.Error(w, http.StatusInternalServerError, "thumbnail failed")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("Vary", "Accept")
	http.ServeFile(w, r, dst)
}

func acceptsWebP(accept string) bool {
	for _, value := range strings.Split(accept, ",") {
		mediaType, parameters, err := mime.ParseMediaType(strings.TrimSpace(value))
		if err != nil || !strings.EqualFold(mediaType, "image/webp") {
			continue
		}
		if rawQuality, ok := parameters["q"]; ok {
			quality, err := strconv.ParseFloat(rawQuality, 64)
			if err == nil && quality <= 0 {
				return false
			}
		}
		return true
	}
	return false
}

func (a *App) handlePatch(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Title     *string `json:"title"`
		Content   *string `json:"content"`
		ExpiresAt *string `json:"expiresAt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.Error(w, http.StatusBadRequest, "invalid patch")
		return
	}
	if req.Title != nil || req.Content != nil {
		api.Error(w, http.StatusBadRequest, "standard clip content and titles are immutable; use the artifact API for versioned content")
		return
	}
	clip, err := a.store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			upload, ok := a.pending.get(id)
			if !ok {
				handleStoreError(w, err)
				return
			}
			if req.ExpiresAt != nil {
				expiresAt, err := parseExpiresAt(*req.ExpiresAt)
				if err != nil {
					api.Error(w, http.StatusBadRequest, "invalid expiresAt")
					return
				}
				upload, _ = a.pending.patchExpiry(id, expiresAt)
				a.events.Publish(events.Event{Type: "upload_updated", ID: id, Data: map[string]any{"expiresAt": expiresAt}})
			}
			api.JSON(w, http.StatusOK, a.pendingDTO(upload))
			return
		}
		handleStoreError(w, err)
		return
	}
	if req.ExpiresAt != nil {
		expiresAt, err := parseExpiresAt(*req.ExpiresAt)
		if err != nil {
			api.Error(w, http.StatusBadRequest, "invalid expiresAt")
			return
		}
		clip.ExpiresAt = expiresAt
	}
	if err := a.store.Update(r.Context(), clip); err != nil {
		handleStoreError(w, err)
		return
	}
	clip, _ = a.store.Get(r.Context(), clip.ID)
	a.attachArtifactSummary(r.Context(), &clip)
	a.events.Publish(events.Event{Type: "updated", ID: clip.ID})
	api.JSON(w, http.StatusOK, a.dto(clip))
}

func (a *App) handlePin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Pinned bool `json:"pinned"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.Error(w, http.StatusBadRequest, "invalid pin request")
		return
	}
	clip, err := a.store.Pin(r.Context(), chi.URLParam(r, "id"), req.Pinned)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	a.attachArtifactSummary(r.Context(), &clip)
	a.events.Publish(events.Event{Type: "updated", ID: clip.ID})
	api.JSON(w, http.StatusOK, a.dto(clip))
}

func (a *App) handleRank(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Rank float64 `json:"rank"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.Error(w, http.StatusBadRequest, "invalid rank request")
		return
	}
	clip, err := a.store.Rank(r.Context(), chi.URLParam(r, "id"), req.Rank)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	a.attachArtifactSummary(r.Context(), &clip)
	a.events.Publish(events.Event{Type: "updated", ID: clip.ID})
	api.JSON(w, http.StatusOK, a.dto(clip))
}

func (a *App) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if upload, ok := a.pending.cancel(id); ok {
		a.events.Publish(events.Event{Type: "upload_failed", ID: id, Data: map[string]any{
			"fileName": upload.fileName,
			"fileSize": upload.fileSize,
			"error":    "upload canceled",
		}})
		w.WriteHeader(http.StatusNoContent)
		return
	}
	clip, err := a.store.Delete(r.Context(), id)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	a.events.Publish(events.Event{Type: "deleted", ID: clip.ID})
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleRestore(w http.ResponseWriter, r *http.Request) {
	clip, err := a.store.Restore(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		handleStoreError(w, err)
		return
	}
	a.attachArtifactSummary(r.Context(), &clip)
	dto := a.dto(clip)
	a.events.Publish(events.Event{Type: "created", ID: clip.ID, Data: map[string]any{"clip": dto}})
	api.JSON(w, http.StatusOK, dto)
}

func (a *App) attachArtifactSummary(ctx context.Context, clip *model.Clip) {
	if clip != nil && clip.Kind == model.KindArtifact {
		clip.Artifact, _ = a.store.GetArtifactSummary(ctx, clip.ID)
		if clip.Artifact != nil {
			clip.ContentPreview = files.Preview(clip.Artifact.Description, 8)
		}
	}
}

func (a *App) dto(clip model.Clip) model.ClipDTO {
	if clip.Kind == model.KindArtifact && clip.Artifact != nil {
		content := config.JoinBase(a.cfg.BasePath, fmt.Sprintf("content/%s/%d/", url.PathEscape(clip.ID), clip.Artifact.LatestRevision))
		updatedAt := clip.UpdatedAt
		return model.ClipDTO{
			ID: clip.ID, Kind: clip.Kind, Title: clip.Title, ContentPreview: clip.ContentPreview,
			MimeType: clip.MimeType, FileName: clip.FileName, FileSize: clip.FileSize,
			CreatedAt: clip.CreatedAt, UpdatedAt: &updatedAt, ExpiresAt: clip.ExpiresAt,
			PinnedAt: clip.PinnedAt, Rank: clip.Rank, Artifact: clip.Artifact,
			Links: &model.ClipLinks{
				Content:   content,
				Download:  config.JoinBase(a.cfg.BasePath, "api/artifacts/"+url.PathEscape(clip.ID)+"/download"),
				Viewer:    config.JoinBase(a.cfg.BasePath, "view/"+url.PathEscape(clip.ID)),
				Revisions: config.JoinBase(a.cfg.BasePath, "api/artifacts/"+url.PathEscape(clip.ID)+"/revisions"),
			},
		}
	}
	contentSuffix := "api/clips/" + url.PathEscape(clip.ID) + "/content"
	if clip.FileName != "" {
		contentSuffix += "/" + url.PathEscape(clip.FileName)
	}
	content := config.JoinBase(a.cfg.BasePath, contentSuffix)
	links := &model.ClipLinks{Content: content, Download: content + "?download=1"}
	if clip.Kind == model.KindImage {
		links.Thumbnail = config.JoinBase(a.cfg.BasePath, "api/clips/"+url.PathEscape(clip.ID)+"/thumbnail")
	}
	if clip.Kind == model.KindText || clip.Kind == model.KindHTML || clip.Kind == model.KindMarkdown || isTextLikeFile(clip.MimeType, clip.FileName) {
		links.Viewer = config.JoinBase(a.cfg.BasePath, "view/"+url.PathEscape(clip.ID))
	}
	updatedAt := clip.UpdatedAt
	return model.ClipDTO{
		ID:             clip.ID,
		Kind:           clip.Kind,
		Title:          clip.Title,
		ContentPreview: clip.ContentPreview,
		MimeType:       clip.MimeType,
		FileName:       clip.FileName,
		FileSize:       clip.FileSize,
		CreatedAt:      clip.CreatedAt,
		UpdatedAt:      &updatedAt,
		ExpiresAt:      clip.ExpiresAt,
		PinnedAt:       clip.PinnedAt,
		Rank:           clip.Rank,
		Artifact:       clip.Artifact,
		Links:          links,
	}
}

func (a *App) pendingDTO(upload pendingUploadSnapshot) model.ClipDTO {
	clip := model.Clip{
		ID:        upload.id,
		Kind:      model.KindFile,
		Title:     upload.fileName,
		FileName:  upload.fileName,
		FileSize:  upload.fileSize,
		CreatedAt: upload.startedAt,
		UpdatedAt: upload.startedAt,
		ExpiresAt: upload.expiresAt,
		Rank:      float64(upload.startedAt.UnixMicro()),
	}
	return a.dto(clip)
}

func (a *App) frontend() http.Handler {
	fsys := web.FS()
	fileServer := http.FileServer(http.FS(fsys))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" || strings.HasPrefix(path, "view/") {
			a.serveIndex(w, r)
			return
		}
		if path == "sw.js" {
			a.serveServiceWorker(w, r)
			return
		}
		if _, err := fsys.Open(path); err == nil {
			setStaticCache(w, path)
			fileServer.ServeHTTP(w, r)
			return
		}
		a.serveIndex(w, r)
	})
}

func (a *App) serveIndex(w http.ResponseWriter, r *http.Request) {
	data, err := web.Index()
	if err != nil {
		http.Error(w, "frontend not built", http.StatusInternalServerError)
		return
	}
	body := strings.ReplaceAll(string(data), "%WEBCLIP_BASE%", html.EscapeString(a.cfg.BasePath))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, body)
}

func (a *App) serveServiceWorker(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(web.FS(), "sw.js")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	body := strings.ReplaceAll(string(data), "%WEBCLIP_BUILD%", web.BuildID())
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, body)
}

func (a *App) expiryLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		now := time.Now().UTC()
		expired, err := a.store.DeleteExpired(ctx, now)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			log.Printf("expiry cleanup: %v", err)
		} else {
			a.removeCleanupItems(expired)
			for _, item := range expired {
				a.events.Publish(events.Event{Type: "expired", ID: item.Clip.ID})
			}
		}
		deleted, err := a.store.PurgeDeletedBefore(ctx, now.Add(-deletedClipRetention))
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			log.Printf("deleted clip cleanup: %v", err)
		} else {
			a.removeCleanupItems(deleted)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (a *App) removeCleanupItems(items []store.CleanupItem) {
	for _, item := range items {
		clip := item.Clip
		if clip.DiskName != "" {
			_ = os.Remove(a.store.BlobPath(clip.DiskName))
		}
		_ = os.Remove(a.store.ThumbPath(clip.ID))
		_ = os.Remove(a.store.JPEGThumbPath(clip.ID))
		for _, key := range item.ArtifactStorageKeys {
			_ = os.RemoveAll(a.store.ArtifactPath(key))
		}
	}
}

func previewForFile(path string, kind model.ClipKind, mimeType, name string) string {
	if kind != model.KindMarkdown && kind != model.KindHTML && !isTextLikeFile(mimeType, name) {
		return ""
	}
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 65536))
	if err != nil {
		return ""
	}
	return filePreviewText(data, 15)
}

func filePreviewText(data []byte, maxLines int) string {
	text := strings.ToValidUTF8(string(data), "")
	return files.Preview(text, maxLines)
}

func isTextLikeFile(mimeType, name string) bool {
	if strings.HasPrefix(mimeType, "text/") {
		return true
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt", ".log", ".csv", ".tsv", ".json", ".jsonl", ".yaml", ".yml", ".toml", ".xml", ".css", ".js", ".ts", ".jsx", ".tsx", ".svelte", ".go", ".py", ".rb", ".rs", ".java", ".c", ".h", ".cpp", ".hpp", ".sh", ".bash", ".zsh", ".sql":
		return true
	default:
		return false
	}
}

func parseInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func parseOlderThan(raw string) (time.Time, error) {
	now := time.Now().UTC()
	switch raw {
	case "1h":
		return now.Add(-time.Hour), nil
	case "24h":
		return now.Add(-24 * time.Hour), nil
	case "7d":
		return now.AddDate(0, 0, -7), nil
	case "30d":
		return now.AddDate(0, 0, -30), nil
	default:
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			return t, nil
		}
		return time.Time{}, fmt.Errorf("invalid olderThan")
	}
}

func parseExpiresAt(raw string) (*time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	value, err := time.Parse(time.RFC3339, raw)
	if err != nil || !value.After(time.Now().UTC()) {
		return nil, fmt.Errorf("invalid expiresAt")
	}
	return &value, nil
}

func handleStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		api.Error(w, http.StatusNotFound, "clip not found")
		return
	}
	api.Error(w, http.StatusInternalServerError, "request failed")
}

func setStaticCache(w http.ResponseWriter, path string) {
	if strings.HasPrefix(path, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
}
