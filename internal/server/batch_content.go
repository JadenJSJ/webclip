package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/JadenJSJ/webclip/internal/api"
	"github.com/JadenJSJ/webclip/internal/model"
)

const (
	maxBatchTextItems      = 100
	maxBatchTextItemBytes  = 256 << 10
	maxBatchTextTotalBytes = 4 << 20
	maxBatchTextRequest    = 32 << 10
)

type batchTextContentRequest struct {
	IDs []string `json:"ids"`
}

type batchTextContentItem struct {
	ID      string `json:"id"`
	Content string `json:"content"`
}

type batchTextContentOmission struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

func (a *App) handleBatchTextContent(w http.ResponseWriter, r *http.Request) {
	var request batchTextContentRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBatchTextRequest))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		api.Error(w, http.StatusBadRequest, "invalid batch request")
		return
	}

	ids := uniqueBatchIDs(request.IDs)
	if len(ids) > maxBatchTextItems {
		api.Error(w, http.StatusBadRequest, "too many clip ids")
		return
	}
	for _, id := range ids {
		if id == "" || len(id) > 128 {
			api.Error(w, http.StatusBadRequest, "invalid clip id")
			return
		}
	}

	clips, err := a.store.GetMany(r.Context(), ids)
	if err != nil {
		api.Error(w, http.StatusInternalServerError, "unable to load clip content")
		return
	}

	items := make([]batchTextContentItem, 0, len(ids))
	omitted := make([]batchTextContentOmission, 0)
	totalBytes := 0
	for _, id := range ids {
		clip, exists := clips[id]
		if !exists {
			omitted = append(omitted, batchTextContentOmission{ID: id, Reason: "not_found"})
			continue
		}
		if clip.Kind != model.KindArtifact && !isBatchTextClip(clip) {
			omitted = append(omitted, batchTextContentOmission{ID: id, Reason: "not_text"})
			continue
		}
		var content []byte
		var reason string
		if clip.Kind == model.KindArtifact {
			content, reason = a.batchArtifactTextContent(r.Context(), clip.ID)
		} else {
			content, reason = a.batchTextContent(clip)
		}
		if reason != "" {
			omitted = append(omitted, batchTextContentOmission{ID: id, Reason: reason})
			continue
		}
		if totalBytes+len(content) > maxBatchTextTotalBytes {
			omitted = append(omitted, batchTextContentOmission{ID: id, Reason: "total_limit"})
			continue
		}
		totalBytes += len(content)
		items = append(items, batchTextContentItem{ID: id, Content: string(content)})
	}

	w.Header().Set("Cache-Control", "no-store")
	api.JSON(w, http.StatusOK, map[string]any{"items": items, "omitted": omitted})
}

func uniqueBatchIDs(values []string) []string {
	ids := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		id := strings.TrimSpace(value)
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}

func isBatchTextClip(clip model.Clip) bool {
	switch clip.Kind {
	case model.KindText, model.KindHTML, model.KindMarkdown:
		return true
	}
	mimeType := strings.ToLower(strings.TrimSpace(strings.SplitN(clip.MimeType, ";", 2)[0]))
	return strings.HasPrefix(mimeType, "text/")
}

func (a *App) batchArtifactTextContent(ctx context.Context, id string) ([]byte, string) {
	revision, err := a.store.LatestArtifactRevision(ctx, id)
	if err != nil || revision.EntryKind != "markdown" {
		return nil, "not_text"
	}
	root := filepath.Join(a.store.ArtifactPath(revision.StorageKey), "files")
	filePath := filepath.Join(root, filepath.FromSlash(revision.EntryPath))
	if !strings.HasPrefix(filePath, root+string(os.PathSeparator)) {
		return nil, "unavailable"
	}
	return readBoundedBatchFile(filePath, 0)
}

func (a *App) batchTextContent(clip model.Clip) ([]byte, string) {
	if clip.Kind == model.KindText {
		content := []byte(clip.Content)
		if len(content) > maxBatchTextItemBytes {
			return nil, "too_large"
		}
		return content, ""
	}
	if clip.FileSize > maxBatchTextItemBytes {
		return nil, "too_large"
	}
	return readBoundedBatchFile(a.store.BlobPath(clip.DiskName), clip.FileSize)
}

func readBoundedBatchFile(path string, knownSize int64) ([]byte, string) {
	if knownSize > maxBatchTextItemBytes {
		return nil, "too_large"
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, "unavailable"
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maxBatchTextItemBytes+1))
	if err != nil {
		return nil, "unavailable"
	}
	if len(content) > maxBatchTextItemBytes {
		return nil, "too_large"
	}
	return content, ""
}
