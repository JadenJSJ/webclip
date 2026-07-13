// webclip-migrate imports clip records created by the legacy flashnote service.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/JadenJSJ/webclip/internal/files"
	"github.com/JadenJSJ/webclip/internal/model"
	"github.com/JadenJSJ/webclip/internal/store"
)

type legacyClip struct {
	ID           string    `json:"id"`
	Type         string    `json:"type"`
	Hash         string    `json:"hash"`
	Content      string    `json:"content"`
	FileName     string    `json:"fileName"`
	DiskName     string    `json:"diskName"`
	FileSize     int64     `json:"fileSize"`
	MimeType     string    `json:"mimeType"`
	NeverExpires bool      `json:"neverExpires"`
	ExpiresAt    time.Time `json:"expiresAt"`
	CreatedAt    time.Time `json:"createdAt"`
}

type migrationItem struct {
	clip legacyClip
	path string
}

func main() {
	var source, dataDir string
	var dryRun bool
	flag.StringVar(&source, "source", "", "legacy flashnote data directory")
	flag.StringVar(&dataDir, "data-dir", "", "destination WebClip data directory")
	flag.BoolVar(&dryRun, "dry-run", false, "validate the source without importing")
	flag.Parse()

	if source == "" || dataDir == "" {
		fatal(errors.New("both -source and -data-dir are required"))
	}
	items, err := loadSource(source)
	if err != nil {
		fatal(err)
	}
	if dryRun {
		fmt.Printf("validated %d legacy clips (%d text, %d binary)\n", len(items), countType(items, "text"), len(items)-countType(items, "text"))
		return
	}
	if err := ensureEmptyDestination(dataDir); err != nil {
		fatal(err)
	}

	destination, err := store.Open(dataDir)
	if err != nil {
		fatal(fmt.Errorf("open destination: %w", err))
	}
	defer destination.Close()

	ctx := context.Background()
	for _, item := range items {
		clip := convert(item.clip)
		if item.path != "" {
			if err := linkOrCopy(item.path, destination.BlobPath(clip.DiskName)); err != nil {
				fatal(fmt.Errorf("copy file for clip %s: %w", clip.ID, err))
			}
		}
		if err := destination.Create(ctx, clip); err != nil {
			if item.path != "" {
				_ = os.Remove(destination.BlobPath(clip.DiskName))
			}
			fatal(fmt.Errorf("store clip %s: %w", clip.ID, err))
		}
	}
	fmt.Printf("imported %d legacy clips (%d text, %d binary) into %s\n", len(items), countType(items, "text"), len(items)-countType(items, "text"), dataDir)
}

func loadSource(source string) ([]migrationItem, error) {
	entries, err := os.ReadDir(source)
	if err != nil {
		return nil, fmt.Errorf("read source: %w", err)
	}
	items := make([]migrationItem, 0)
	seen := make(map[string]struct{})
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		path := filepath.Join(source, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		var clip legacyClip
		if err := json.Unmarshal(data, &clip); err != nil {
			return nil, fmt.Errorf("decode %s: %w", path, err)
		}
		if err := validateLegacy(clip); err != nil {
			return nil, fmt.Errorf("validate %s: %w", path, err)
		}
		if _, exists := seen[clip.ID]; exists {
			return nil, fmt.Errorf("duplicate clip ID %q", clip.ID)
		}
		seen[clip.ID] = struct{}{}
		item := migrationItem{clip: clip}
		if clip.Type != "text" {
			item.path = filepath.Join(source, filepath.Base(clip.DiskName))
			info, err := os.Stat(item.path)
			if err != nil {
				return nil, fmt.Errorf("stat file for clip %s: %w", clip.ID, err)
			}
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("file for clip %s is not regular", clip.ID)
			}
			if info.Size() != clip.FileSize {
				return nil, fmt.Errorf("file size for clip %s is %d, expected %d", clip.ID, info.Size(), clip.FileSize)
			}
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		return nil, errors.New("source contains no legacy clips")
	}
	sort.Slice(items, func(i, j int) bool { return items[i].clip.CreatedAt.Before(items[j].clip.CreatedAt) })
	return items, nil
}

func validateLegacy(clip legacyClip) error {
	if strings.TrimSpace(clip.ID) == "" || clip.CreatedAt.IsZero() {
		return errors.New("missing ID or creation time")
	}
	switch clip.Type {
	case "text":
		if clip.Content == "" {
			return errors.New("text clip has empty content")
		}
	case "image", "file":
		if clip.FileName == "" || clip.DiskName == "" || clip.FileSize < 0 {
			return errors.New("file clip has incomplete metadata")
		}
	default:
		return fmt.Errorf("unsupported clip type %q", clip.Type)
	}
	return nil
}

func ensureEmptyDestination(dataDir string) error {
	entries, err := os.ReadDir(dataDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read destination: %w", err)
	}
	if len(entries) != 0 {
		return fmt.Errorf("destination %s is not empty", dataDir)
	}
	return nil
}

func convert(source legacyClip) model.Clip {
	created := source.CreatedAt.UTC()
	clip := model.Clip{
		ID:        source.ID,
		Kind:      model.ClipKind(source.Type),
		Hash:      source.Hash,
		CreatedAt: created,
		UpdatedAt: created,
		Rank:      float64(created.UnixMicro()),
	}
	if source.Type == "text" {
		clip.Title = "Text clip"
		clip.Content = source.Content
		clip.ContentPreview = files.Preview(source.Content, 15)
		clip.MimeType = "text/plain"
	} else {
		clip.Title = source.FileName
		clip.FileName = source.FileName
		clip.DiskName = filepath.Base(source.DiskName)
		clip.FileSize = source.FileSize
		clip.MimeType = source.MimeType
	}
	if !source.NeverExpires {
		expires := source.ExpiresAt.UTC()
		clip.ExpiresAt = &expires
	}
	return clip
}

// linkOrCopy avoids consuming another full copy of the legacy data when both
// directories are on the same filesystem. The source is retained as rollback.
func linkOrCopy(source, destination string) error {
	if err := os.Link(source, destination); err == nil {
		return nil
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(destination)
		return copyErr
	}
	return closeErr
}

func countType(items []migrationItem, clipType string) int {
	count := 0
	for _, item := range items {
		if item.clip.Type == clipType {
			count++
		}
	}
	return count
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "webclip-migrate:", err)
	os.Exit(1)
}
