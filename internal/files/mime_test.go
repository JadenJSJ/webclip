package files

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/JadenJSJ/webclip/internal/model"
	webpencoder "github.com/chai2010/webp"
)

func TestKindFor(t *testing.T) {
	tests := []struct {
		name string
		mime string
		want model.ClipKind
	}{
		{"page.html", "text/plain", model.KindHTML},
		{"note.md", "text/plain", model.KindMarkdown},
		{"image.png", "image/png", model.KindImage},
		{"archive.zip", "application/zip", model.KindFile},
	}
	for _, tt := range tests {
		if got := KindFor(tt.name, tt.mime); got != tt.want {
			t.Fatalf("KindFor(%q, %q) = %q, want %q", tt.name, tt.mime, got, tt.want)
		}
	}
}

func TestWebPThumbnailPreservesTransparency(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "in.png")
	dst := filepath.Join(dir, "thumb.webp")
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	img.Set(8, 8, color.RGBA{R: 20, G: 120, B: 90, A: 255})
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Thumbnail(src, dst, 8, ThumbnailWebP); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	_, _, hasAlpha, err := webpencoder.GetInfo(data)
	if err != nil {
		t.Fatal(err)
	}
	if !hasAlpha {
		t.Fatal("WebP thumbnail lost transparency")
	}
}

func TestDetectHashesAndUsesExtensionMIME(t *testing.T) {
	mimeType, hash, err := Detect("plan.md", strings.NewReader("# plan"))
	if err != nil {
		t.Fatal(err)
	}
	if mimeType != "text/markdown" {
		t.Fatalf("mime = %q", mimeType)
	}
	if hash == "" {
		t.Fatal("hash was empty")
	}
}

func TestThumbnailCreatesCachedFile(t *testing.T) {
	for _, tt := range []struct {
		name   string
		format ThumbnailFormat
		header []byte
	}{
		{name: "webp", format: ThumbnailWebP, header: []byte("RIFF")},
		{name: "jpeg", format: ThumbnailJPEG, header: []byte{0xff, 0xd8, 0xff}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			src := filepath.Join(dir, "in.png")
			dst := filepath.Join(dir, "thumb."+tt.name)
			img := image.NewRGBA(image.Rect(0, 0, 16, 16))
			for y := 0; y < 16; y++ {
				for x := 0; x < 16; x++ {
					img.Set(x, y, color.RGBA{R: 20, G: 120, B: 90, A: 255})
				}
			}
			f, err := os.Create(src)
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, img); err != nil {
				t.Fatal(err)
			}
			_ = f.Close()
			if err := Thumbnail(src, dst, 8, tt.format); err != nil {
				t.Fatal(err)
			}
			if info, err := os.Stat(dst); err != nil || info.Size() == 0 {
				t.Fatalf("thumbnail missing or empty: %v", err)
			}
			header, err := os.ReadFile(dst)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(header, tt.header) {
				t.Fatalf("thumbnail has unexpected format: %x", header[:min(12, len(header))])
			}
			if tt.format == ThumbnailWebP && (len(header) < 12 || string(header[8:12]) != "WEBP") {
				t.Fatalf("thumbnail is not WebP: %x", header[:min(12, len(header))])
			}
			if err := Thumbnail(src, dst, 8, tt.format); err != nil {
				t.Fatalf("cached thumbnail failed: %v", err)
			}
			var workers sync.WaitGroup
			for index := 0; index < 10; index++ {
				workers.Add(1)
				go func() {
					defer workers.Done()
					if err := Thumbnail(src, dst, 8, tt.format); err != nil {
						t.Errorf("concurrent thumbnail failed: %v", err)
					}
				}()
			}
			workers.Wait()
		})
	}
}
