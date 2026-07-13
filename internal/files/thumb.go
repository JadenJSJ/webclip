package files

import (
	"bufio"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"sync"

	webpencoder "github.com/chai2010/webp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const maxThumbnailSourcePixels = 40_000_000

var thumbnailSlots = make(chan struct{}, 2)
var thumbnailLocks = keyedLocks{items: make(map[string]*keyedLock)}

type keyedLock struct {
	mu   sync.Mutex
	refs int
}

type keyedLocks struct {
	mu    sync.Mutex
	items map[string]*keyedLock
}

func (locks *keyedLocks) acquire(key string) func() {
	locks.mu.Lock()
	lock := locks.items[key]
	if lock == nil {
		lock = &keyedLock{}
		locks.items[key] = lock
	}
	lock.refs++
	locks.mu.Unlock()
	lock.mu.Lock()
	return func() {
		lock.mu.Unlock()
		locks.mu.Lock()
		lock.refs--
		if lock.refs == 0 {
			delete(locks.items, key)
		}
		locks.mu.Unlock()
	}
}

type ThumbnailFormat string

const (
	ThumbnailWebP ThumbnailFormat = "webp"
	ThumbnailJPEG ThumbnailFormat = "jpeg"
)

func Thumbnail(srcPath, dstPath string, maxSize int, format ThumbnailFormat) error {
	release := thumbnailLocks.acquire(dstPath)
	defer release()

	if validThumbnail(dstPath, format) {
		return nil
	}
	thumbnailSlots <- struct{}{}
	defer func() { <-thumbnailSlots }()
	if maxSize <= 0 {
		return fmt.Errorf("invalid thumbnail size")
	}

	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()

	config, _, err := image.DecodeConfig(in)
	if err != nil {
		return err
	}
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > maxThumbnailSourcePixels {
		return fmt.Errorf("image dimensions exceed thumbnail limit")
	}
	if _, err := in.Seek(0, 0); err != nil {
		return err
	}
	img, _, err := image.Decode(in)
	if err != nil {
		return err
	}

	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	scale := min(1, float64(maxSize)/float64(max(width, height)))
	outputWidth := max(1, int(float64(width)*scale))
	outputHeight := max(1, int(float64(height)*scale))
	output := image.NewRGBA(image.Rect(0, 0, outputWidth, outputHeight))
	if format == ThumbnailJPEG {
		// JPEG has no alpha channel, so flatten it onto white. WebP deliberately
		// starts transparent so image thumbnails retain their source alpha.
		for index := 0; index < len(output.Pix); index += 4 {
			output.Pix[index], output.Pix[index+1], output.Pix[index+2], output.Pix[index+3] = 255, 255, 255, 255
		}
	}
	draw.CatmullRom.Scale(output, output.Bounds(), img, bounds, draw.Over, nil)

	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(dstPath), ".thumbnail-*."+string(format))
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := encodeThumbnail(temp, output, format); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tempPath, 0o644); err != nil {
		return err
	}
	return os.Rename(tempPath, dstPath)
}

func encodeThumbnail(dst io.Writer, img image.Image, format ThumbnailFormat) error {
	switch format {
	case ThumbnailWebP:
		return webpencoder.Encode(dst, img, &webpencoder.Options{Quality: 80})
	case ThumbnailJPEG:
		return jpeg.Encode(dst, img, &jpeg.Options{Quality: 80})
	default:
		return fmt.Errorf("unsupported thumbnail format %q", format)
	}
}

func validThumbnail(path string, format ThumbnailFormat) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	header, err := bufio.NewReader(file).Peek(12)
	if err != nil {
		return false
	}
	switch format {
	case ThumbnailWebP:
		return string(header[:4]) == "RIFF" && string(header[8:12]) == "WEBP"
	case ThumbnailJPEG:
		return header[0] == 0xff && header[1] == 0xd8 && header[2] == 0xff
	default:
		return false
	}
}
