package files

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/JadenJSJ/webclip/internal/model"
)

func Detect(name string, r io.Reader) (mimeType string, hash string, err error) {
	return CopyDetectHash(r, io.Discard, name)
}

func CopyDetectHash(src io.Reader, dst io.Writer, name string) (mimeType string, hash string, err error) {
	h := sha256.New()
	var head [512]byte
	n, readErr := io.ReadFull(src, head[:])
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		return "", "", readErr
	}
	if _, err := dst.Write(head[:n]); err != nil {
		return "", "", err
	}
	if _, err := h.Write(head[:n]); err != nil {
		return "", "", err
	}
	if _, err := io.Copy(io.MultiWriter(dst, h), src); err != nil {
		return "", "", err
	}
	mimeType = http.DetectContentType(head[:n])
	if extType := mime.TypeByExtension(strings.ToLower(filepath.Ext(name))); extType != "" {
		mimeType = strings.Split(extType, ";")[0]
	}
	return mimeType, hex.EncodeToString(h.Sum(nil)), nil
}

func KindFor(name, mimeType string) model.ClipKind {
	ext := strings.ToLower(filepath.Ext(name))
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return model.KindImage
	case mimeType == "text/html" || ext == ".html" || ext == ".htm":
		return model.KindHTML
	case mimeType == "text/markdown" || ext == ".md" || ext == ".markdown":
		return model.KindMarkdown
	default:
		return model.KindFile
	}
}

func SafeExt(name, mimeType string) string {
	ext := strings.ToLower(filepath.Ext(name))
	if ext != "" && len(ext) <= 16 {
		return ext
	}
	exts, _ := mime.ExtensionsByType(mimeType)
	if len(exts) > 0 {
		return exts[0]
	}
	return ".bin"
}

func Preview(text string, maxLines int) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if text == "" || maxLines <= 0 {
		return ""
	}
	lines := strings.Split(text, "\n")
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	return strings.Join(lines, "\n")
}
