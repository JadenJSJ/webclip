package server

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JadenJSJ/webclip/internal/config"
	"github.com/JadenJSJ/webclip/web"
)

func TestSubpathConfigAndFrontendBase(t *testing.T) {
	app := testApp(t, "/wc/")
	req := httptest.NewRequest(http.MethodGet, "/wc/api/config", nil)
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("config status = %d", res.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["basePath"] != "/wc/" {
		t.Fatalf("basePath = %#v", body["basePath"])
	}

	req = httptest.NewRequest(http.MethodGet, "/wc/view/example", nil)
	res = httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("view status = %d", res.Code)
	}
	if !strings.Contains(res.Body.String(), `<base href="/wc/"`) {
		t.Fatal("frontend index did not inject subpath base")
	}
}

func TestHealthCheckIsOutsideConfiguredBasePath(t *testing.T) {
	app := testApp(t, "/wc/")
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusOK || res.Body.String() != "ok\n" {
		t.Fatalf("health response = %d %q", res.Code, res.Body.String())
	}
}

func TestServiceWorkerUsesDeployedBuildID(t *testing.T) {
	app := testApp(t, "/wc/")
	req := httptest.NewRequest(http.MethodGet, "/wc/sw.js?v=stale-client-build", nil)
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("service worker status = %d", res.Code)
	}
	if got := res.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	want := "const VERSION = 'webclip-" + web.BuildID() + "';"
	if !strings.Contains(res.Body.String(), want) {
		t.Fatalf("service worker does not use deployed build ID %q", web.BuildID())
	}
	if strings.Contains(res.Body.String(), "stale-client-build") {
		t.Fatal("service worker version was overridden by the request query")
	}
}

func TestStandardClipPayloadAndContentAreImmutable(t *testing.T) {
	app := testApp(t, "/")
	req := httptest.NewRequest(http.MethodPost, "/api/clips/text", strings.NewReader(`{"content":"hello ranged world","title":"Custom title"}`))
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", res.Code, res.Body.String())
	}
	var clip map[string]json.RawMessage
	if err := json.Unmarshal(res.Body.Bytes(), &clip); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"fileName"} {
		if _, exists := clip[field]; exists {
			t.Fatalf("standard text response includes %q: %s", field, res.Body.String())
		}
	}
	for _, field := range []string{"links", "title", "updatedAt"} {
		if _, exists := clip[field]; !exists {
			t.Fatalf("standard text response is missing %q: %s", field, res.Body.String())
		}
	}
	var title string
	if err := json.Unmarshal(clip["title"], &title); err != nil || title != "Custom title" {
		t.Fatalf("title = %q err=%v", title, err)
	}
	var id string
	if err := json.Unmarshal(clip["id"], &id); err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/clips/"+id+"/content", nil)
	req.Header.Set("Range", "bytes=0-4")
	res = httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusPartialContent || res.Body.String() != "hello" {
		t.Fatalf("range response = %d %q", res.Code, res.Body.String())
	}
	if got := res.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("Cache-Control = %q", got)
	}
	req = httptest.NewRequest(http.MethodPatch, "/api/clips/"+id, strings.NewReader(`{"content":"updated ranged world"}`))
	res = httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("content update status = %d body=%s", res.Code, res.Body.String())
	}
}

func TestDefaultTTLAndExplicitNever(t *testing.T) {
	app := testAppWithLimits(t, "/", 8<<20, time.Hour)
	for _, test := range []struct {
		name       string
		body       string
		wantExpiry bool
	}{
		{"default", `{"content":"default ttl"}`, true},
		{"explicit never", `{"content":"never ttl","expiresAt":""}`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/clips/text", strings.NewReader(test.body))
			res := httptest.NewRecorder()
			app.Handler().ServeHTTP(res, req)
			var body struct {
				ExpiresAt *time.Time `json:"expiresAt"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if (body.ExpiresAt != nil) != test.wantExpiry {
				t.Fatalf("expiresAt = %v, want present=%v", body.ExpiresAt, test.wantExpiry)
			}
		})
	}
}

func TestPastExpiryIsRejected(t *testing.T) {
	app := testApp(t, "/")
	req := httptest.NewRequest(http.MethodPost, "/api/clips/text", strings.NewReader(`{"content":"already expired","expiresAt":"2020-01-01T00:00:00Z"}`))
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestUnknownSizeOversizedUploadReturns413(t *testing.T) {
	app := testAppWithLimits(t, "/", 32, 0)
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	addPart(t, writer, "large.txt", strings.Repeat("x", 64))
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/clips/files", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("upload status = %d body=%s", res.Code, res.Body.String())
	}
}

func TestAppCloseIsIdempotent(t *testing.T) {
	app := testApp(t, "/")
	done := make(chan struct{})
	go func() {
		app.Close()
		app.Close()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("App.Close did not stop background workers")
	}
}

func TestTextCreateListContent(t *testing.T) {
	app := testApp(t, "/")
	req := httptest.NewRequest(http.MethodPost, "/api/clips/text", strings.NewReader(`{"content":"hello webclip"}`))
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", res.Code, res.Body.String())
	}
	var clip map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &clip); err != nil {
		t.Fatal(err)
	}
	if clip["kind"] != "text" {
		t.Fatalf("kind = %#v", clip["kind"])
	}

	req = httptest.NewRequest(http.MethodGet, "/api/clips?limit=1", nil)
	res = httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "hello webclip") {
		t.Fatalf("list failed: %d %s", res.Code, res.Body.String())
	}
	if !strings.Contains(res.Body.String(), `"total":1`) {
		t.Fatalf("list response missing total: %s", res.Body.String())
	}

	id := clip["id"].(string)
	req = httptest.NewRequest(http.MethodGet, "/api/clips/"+id+"/content", nil)
	res = httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusOK || strings.TrimSpace(res.Body.String()) != "hello webclip" {
		t.Fatalf("content failed: %d %q", res.Code, res.Body.String())
	}
}

func TestBatchTextContent(t *testing.T) {
	app := testApp(t, "/")
	textID := createTextClip(t, app, "batch text")

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	addPart(t, writer, "notes.md", "# Batched markdown")
	addPart(t, writer, "binary.bin", "\x00\x01\x02")
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/clips/files", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("upload status = %d body=%s", res.Code, res.Body.String())
	}
	var uploaded struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &uploaded); err != nil {
		t.Fatal(err)
	}
	if len(uploaded.Items) != 2 {
		t.Fatalf("uploaded items = %d", len(uploaded.Items))
	}

	requestBody := `{"ids":["` + textID + `","` + uploaded.Items[0].ID + `","` + uploaded.Items[1].ID + `","missing","` + textID + `"]}`
	req = httptest.NewRequest(http.MethodPost, "/api/clips/content-batch", strings.NewReader(requestBody))
	res = httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("batch status = %d body=%s", res.Code, res.Body.String())
	}
	var response struct {
		Items   []batchTextContentItem     `json:"items"`
		Omitted []batchTextContentOmission `json:"omitted"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Items) != 2 || response.Items[0].Content != "batch text" || response.Items[1].Content != "# Batched markdown" {
		t.Fatalf("batch items = %#v", response.Items)
	}
	if len(response.Omitted) != 2 || response.Omitted[0].Reason != "not_text" || response.Omitted[1].Reason != "not_found" {
		t.Fatalf("batch omissions = %#v", response.Omitted)
	}
	if got := res.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
}

func TestBatchTextContentOmitsOversizedItems(t *testing.T) {
	app := testApp(t, "/")
	smallID := createTextClip(t, app, "small")
	largeID := createTextClip(t, app, strings.Repeat("x", maxBatchTextItemBytes+1))
	body := `{"ids":["` + largeID + `","` + smallID + `"]}`
	req := httptest.NewRequest(http.MethodPost, "/api/clips/content-batch", strings.NewReader(body))
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("batch status = %d body=%s", res.Code, res.Body.String())
	}
	if !strings.Contains(res.Body.String(), `"reason":"too_large"`) || !strings.Contains(res.Body.String(), `"content":"small"`) {
		t.Fatalf("unexpected batch response: %s", res.Body.String())
	}
}

func TestHTMLAndMarkdownUploadPayloadsAreConsistent(t *testing.T) {
	app := testApp(t, "/wc/")
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	addPart(t, writer, "plan.html", "<h1>Plan</h1>")
	addPart(t, writer, "note.md", "# Note\n\n- [x] done")
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/wc/api/clips/files", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("upload status = %d body=%s", res.Code, res.Body.String())
	}
	var response struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Items) != 2 {
		t.Fatalf("items = %d body=%s", len(response.Items), res.Body.String())
	}
	for _, item := range response.Items {
		for _, field := range []string{"links", "title", "updatedAt", "fileName"} {
			if _, exists := item[field]; !exists {
				t.Fatalf("standard file response is missing %q: %s", field, res.Body.String())
			}
		}
	}
}

func TestAcceptsWebP(t *testing.T) {
	tests := []struct {
		accept string
		want   bool
	}{
		{accept: "image/avif,image/webp,image/png,*/*;q=0.8", want: true},
		{accept: "IMAGE/WEBP; q=0.8", want: true},
		{accept: "image/webp;q=0", want: false},
		{accept: "image/webp;q=0.0", want: false},
		{accept: "image/jpeg,image/*", want: false},
		{accept: "", want: false},
	}
	for _, tt := range tests {
		if got := acceptsWebP(tt.accept); got != tt.want {
			t.Errorf("acceptsWebP(%q) = %v, want %v", tt.accept, got, tt.want)
		}
	}
}

func TestThumbnailPrefersWebPWithJPEGFallback(t *testing.T) {
	app := testApp(t, "/")
	var imageData bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: 20, G: 120, B: 90, A: 255})
		}
	}
	if err := png.Encode(&imageData, img); err != nil {
		t.Fatal(err)
	}
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	addPart(t, writer, "image.png", imageData.String())
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/clips/files", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("upload status = %d body=%s", res.Code, res.Body.String())
	}
	var upload struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &upload); err != nil {
		t.Fatal(err)
	}
	if len(upload.Items) != 1 {
		t.Fatalf("uploaded items = %d", len(upload.Items))
	}

	for _, tt := range []struct {
		name        string
		accept      string
		contentType string
		header      []byte
	}{
		{name: "webp", accept: "image/avif,image/webp,*/*", contentType: "image/webp", header: []byte("RIFF")},
		{name: "jpeg fallback", accept: "image/jpeg,image/*", contentType: "image/jpeg", header: []byte{0xff, 0xd8, 0xff}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/clips/"+upload.Items[0].ID+"/thumbnail", nil)
			req.Header.Set("Accept", tt.accept)
			res := httptest.NewRecorder()
			app.Handler().ServeHTTP(res, req)
			if res.Code != http.StatusOK {
				t.Fatalf("thumbnail status = %d body=%s", res.Code, res.Body.String())
			}
			if got := res.Header().Get("Content-Type"); got != tt.contentType {
				t.Errorf("Content-Type = %q, want %q", got, tt.contentType)
			}
			if got := res.Header().Get("Vary"); got != "Accept" {
				t.Errorf("Vary = %q, want Accept", got)
			}
			if !bytes.HasPrefix(res.Body.Bytes(), tt.header) {
				t.Fatalf("unexpected thumbnail header: %x", res.Body.Bytes()[:min(12, res.Body.Len())])
			}
		})
	}
}

func testApp(t *testing.T, base string) *App {
	return testAppWithLimits(t, base, 8<<20, 0)
}

func testAppWithLimits(t *testing.T, base string, maxFileBytes int64, defaultTTL time.Duration) *App {
	t.Helper()
	app, err := New(config.Config{
		Addr:             ":0",
		BasePath:         config.NormalizeBasePath(base),
		DataDir:          t.TempDir(),
		MaxTextBytes:     1 << 20,
		MaxFileBytes:     maxFileBytes,
		DefaultPageLimit: 40,
		MaxPageLimit:     100,
		ThumbMaxSize:     64,
		DefaultTTL:       defaultTTL,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	return app
}

func addPart(t *testing.T, writer *multipart.Writer, name, content string) {
	t.Helper()
	part, err := writer.CreateFormFile("files", name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
}

func createTextClip(t *testing.T, app *App, content string) string {
	t.Helper()
	body, err := json.Marshal(map[string]string{"content": content})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/clips/text", bytes.NewReader(body))
	res := httptest.NewRecorder()
	app.Handler().ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", res.Code, res.Body.String())
	}
	var response struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.ID
}
