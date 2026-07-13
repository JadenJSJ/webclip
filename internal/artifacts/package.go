package artifacts

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/JadenJSJ/webclip/internal/model"
	"github.com/google/uuid"
)

const (
	ManifestName     = "webclip.artifact.json"
	maxManifestBytes = 64 << 10
	maxArtifactFiles = 10_000
	maxPathBytes     = 1_024
)

var (
	ErrInvalidPackage   = errors.New("invalid artifact package")
	ErrManifestRequired = errors.New("webclip.artifact.json is required for ambiguous package contents")
	ErrTooLarge         = errors.New("artifact package is too large")
)

type Manifest struct {
	Schema      string `json:"$schema,omitempty"`
	Version     int    `json:"version"`
	Entry       string `json:"entry"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

type Prepared struct {
	Revision    model.ArtifactRevision
	Title       string
	Description string
	Path        string
}

func Prepare(root string, source io.Reader, sourceName string, maxBytes int64) (prepared Prepared, err error) {
	if maxBytes <= 0 {
		return Prepared{}, fmt.Errorf("%w: invalid size limit", ErrInvalidPackage)
	}
	sourceName = safeSourceName(sourceName)
	if sourceName == "" {
		return Prepared{}, fmt.Errorf("%w: source filename is required", ErrInvalidPackage)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return Prepared{}, err
	}
	stage, err := os.MkdirTemp(root, ".staging-")
	if err != nil {
		return Prepared{}, err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(stage)
		}
	}()
	if err := os.MkdirAll(filepath.Join(stage, "source"), 0o755); err != nil {
		return Prepared{}, err
	}
	sourcePath := filepath.Join(stage, "source", sourceName)
	out, err := os.OpenFile(sourcePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return Prepared{}, err
	}
	hasher := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(out, hasher), io.LimitReader(source, maxBytes+1))
	closeErr := out.Close()
	if copyErr != nil {
		return Prepared{}, copyErr
	}
	if closeErr != nil {
		return Prepared{}, closeErr
	}
	if written > maxBytes {
		return Prepared{}, ErrTooLarge
	}

	revision := model.ArtifactRevision{
		StorageKey: uuid.NewString(), SourceName: sourceName, Hash: hex.EncodeToString(hasher.Sum(nil)),
		SourceSize: written, CreatedAt: time.Now().UTC(),
	}
	ext := strings.ToLower(filepath.Ext(sourceName))
	var manifest Manifest
	if ext == ".zip" {
		revision.SourceFormat = "zip"
		manifest, revision.EntryPath, revision.ExtractedSize, revision.FileCount, err = extractZIP(sourcePath, filepath.Join(stage, "files"), maxBytes)
		if err != nil {
			return Prepared{}, err
		}
	} else {
		if !isHTML(sourceName) && !isMarkdown(sourceName) {
			return Prepared{}, fmt.Errorf("%w: single-file artifacts must be HTML or Markdown", ErrInvalidPackage)
		}
		revision.SourceFormat = "single"
		revision.EntryPath = sourceName
		revision.ExtractedSize = written
		revision.FileCount = 1
		if err := os.MkdirAll(filepath.Join(stage, "files"), 0o755); err != nil {
			return Prepared{}, err
		}
		destination := filepath.Join(stage, "files", sourceName)
		if err := os.Link(sourcePath, destination); err != nil {
			if err := copyFile(sourcePath, destination); err != nil {
				return Prepared{}, err
			}
		}
	}
	revision.EntryKind = entryKind(revision.EntryPath)
	finalPath := filepath.Join(root, revision.StorageKey)
	if err := os.Rename(stage, finalPath); err != nil {
		return Prepared{}, err
	}
	return Prepared{
		Revision: revision,
		Title:    strings.TrimSpace(manifest.Title), Description: strings.TrimSpace(manifest.Description), Path: finalPath,
	}, nil
}

func extractZIP(sourcePath, destination string, maxBytes int64) (Manifest, string, int64, int, error) {
	reader, err := zip.OpenReader(sourcePath)
	if err != nil {
		return Manifest{}, "", 0, 0, fmt.Errorf("%w: cannot open ZIP", ErrInvalidPackage)
	}
	defer reader.Close()
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return Manifest{}, "", 0, 0, err
	}
	seen := make(map[string]struct{}, len(reader.File))
	files := make([]string, 0, len(reader.File))
	var declaredSize uint64
	for _, item := range reader.File {
		name, err := safeArchivePath(item.Name)
		if err != nil {
			return Manifest{}, "", 0, 0, err
		}
		if _, exists := seen[name]; exists {
			return Manifest{}, "", 0, 0, fmt.Errorf("%w: duplicate path %q", ErrInvalidPackage, name)
		}
		seen[name] = struct{}{}
		if item.FileInfo().IsDir() {
			continue
		}
		if !item.Mode().IsRegular() && item.Mode() != 0 {
			return Manifest{}, "", 0, 0, fmt.Errorf("%w: non-regular ZIP entry %q", ErrInvalidPackage, name)
		}
		files = append(files, name)
		if len(files) > maxArtifactFiles {
			return Manifest{}, "", 0, 0, fmt.Errorf("%w: too many files", ErrTooLarge)
		}
		declaredSize += item.UncompressedSize64
		if declaredSize > uint64(maxBytes) {
			return Manifest{}, "", 0, 0, ErrTooLarge
		}
	}
	if len(files) == 0 {
		return Manifest{}, "", 0, 0, fmt.Errorf("%w: ZIP is empty", ErrInvalidPackage)
	}

	var extracted int64
	for _, item := range reader.File {
		name, _ := safeArchivePath(item.Name)
		target := filepath.Join(destination, filepath.FromSlash(name))
		if item.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return Manifest{}, "", 0, 0, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return Manifest{}, "", 0, 0, err
		}
		in, err := item.Open()
		if err != nil {
			return Manifest{}, "", 0, 0, fmt.Errorf("%w: cannot read %q", ErrInvalidPackage, name)
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			_ = in.Close()
			return Manifest{}, "", 0, 0, err
		}
		remaining := maxBytes - extracted
		n, copyErr := io.Copy(out, io.LimitReader(in, remaining+1))
		closeInErr := in.Close()
		closeOutErr := out.Close()
		extracted += n
		if copyErr != nil || closeInErr != nil || closeOutErr != nil {
			return Manifest{}, "", 0, 0, fmt.Errorf("%w: cannot extract %q", ErrInvalidPackage, name)
		}
		if extracted > maxBytes {
			return Manifest{}, "", 0, 0, ErrTooLarge
		}
	}

	manifest := Manifest{}
	manifestPath := filepath.Join(destination, ManifestName)
	if info, err := os.Stat(manifestPath); err == nil && info.Mode().IsRegular() {
		if info.Size() > maxManifestBytes {
			return Manifest{}, "", 0, 0, fmt.Errorf("%w: manifest too large", ErrInvalidPackage)
		}
		data, err := os.ReadFile(manifestPath)
		if err != nil || json.Unmarshal(data, &manifest) != nil {
			return Manifest{}, "", 0, 0, fmt.Errorf("%w: invalid %s", ErrInvalidPackage, ManifestName)
		}
		if manifest.Version != 1 {
			return Manifest{}, "", 0, 0, fmt.Errorf("%w: unsupported manifest version", ErrInvalidPackage)
		}
		entry, err := safeArchivePath(manifest.Entry)
		if err != nil {
			return Manifest{}, "", 0, 0, fmt.Errorf("%w: invalid manifest entry", ErrInvalidPackage)
		}
		info, err := os.Stat(filepath.Join(destination, filepath.FromSlash(entry)))
		if err != nil || !info.Mode().IsRegular() {
			return Manifest{}, "", 0, 0, fmt.Errorf("%w: manifest entry does not exist", ErrInvalidPackage)
		}
		return manifest, entry, extracted, len(files), nil
	}
	entry, err := inferEntry(files)
	if err != nil {
		return Manifest{}, "", 0, 0, err
	}
	return manifest, entry, extracted, len(files), nil
}

func inferEntry(files []string) (string, error) {
	conventional := make([]string, 0, 4)
	candidates := make([]string, 0)
	for _, name := range files {
		if !strings.Contains(name, "/") && isConventionalEntry(name) {
			conventional = append(conventional, name)
		}
		if isHTML(name) || isMarkdown(name) {
			candidates = append(candidates, name)
		}
	}
	if len(conventional) == 1 {
		return conventional[0], nil
	}
	if len(conventional) > 1 {
		return "", ErrManifestRequired
	}
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	return "", ErrManifestRequired
}

func safeArchivePath(name string) (string, error) {
	if name == "" || strings.ContainsAny(name, "\\\x00") || len(name) > maxPathBytes || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("%w: unsafe path %q", ErrInvalidPackage, name)
	}
	clean := path.Clean(name)
	clean = strings.TrimSuffix(clean, "/")
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || clean != strings.TrimSuffix(name, "/") {
		return "", fmt.Errorf("%w: unsafe path %q", ErrInvalidPackage, name)
	}
	return clean, nil
}

func safeSourceName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = strings.TrimSpace(path.Base(name))
	if name == "." || name == "/" || strings.ContainsRune(name, 0) || len(name) > 255 {
		return ""
	}
	return name
}

func isConventionalEntry(name string) bool {
	switch strings.ToLower(name) {
	case "index.html", "index.htm", "index.md", "index.markdown":
		return true
	default:
		return false
	}
}

func isHTML(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".html", ".htm":
		return true
	default:
		return false
	}
}

func isMarkdown(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".md", ".markdown":
		return true
	default:
		return false
	}
}

func entryKind(name string) string {
	if isHTML(name) {
		return "html"
	}
	if isMarkdown(name) {
		return "markdown"
	}
	return "file"
}

func copyFile(source, destination string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
