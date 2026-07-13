package web

import (
	"io/fs"
	"strings"
	"testing"
)

func TestBuiltServiceWorkerDoesNotCacheAPIResponses(t *testing.T) {
	source, err := fs.ReadFile(FS(), "sw.js")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	if strings.Contains(text, "RUNTIME_CACHE") || strings.Contains(text, "cacheFirst(event.request, RUNTIME") {
		t.Fatal("built service worker still caches API responses")
	}
	if !strings.Contains(text, "relative.startsWith('api/')") {
		t.Fatal("built service worker has no explicit API bypass")
	}
}
