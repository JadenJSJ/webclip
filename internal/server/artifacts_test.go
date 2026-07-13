package server

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/JadenJSJ/webclip/internal/model"
)

func TestArtifactLifecycleUsesZeroBasedImmutableRevisions(t *testing.T) {
	app := testApp(t, "/wc/")
	created := uploadArtifact(t, app, "/wc/api/artifacts", "report.html", "<h1>Revision zero</h1>")
	if created.Kind != model.KindArtifact || created.Artifact == nil || created.Artifact.LatestRevision != 0 || created.Artifact.RevisionCount != 1 {
		t.Fatalf("unexpected created artifact: %+v", created)
	}
	if created.Title == "" || created.UpdatedAt == nil || created.Links == nil || created.Links.Content == "" {
		t.Fatalf("artifact response is missing versioned metadata: %+v", created)
	}

	contentPath := "/wc/content/" + created.ID + "/0/report.html"
	res := serveRequest(app, http.MethodGet, contentPath, nil, "")
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "Revision zero") {
		t.Fatalf("content status=%d body=%s", res.Code, res.Body.String())
	}
	if got := res.Header().Get("Cache-Control"); got != "public, no-cache" {
		t.Fatalf("Cache-Control = %q", got)
	}

	revised := uploadArtifact(t, app, "/wc/api/artifacts/"+created.ID+"/revisions", "report.html", "<h1>Revision one</h1>")
	if revised.Artifact == nil || revised.Artifact.LatestRevision != 1 || revised.Artifact.RevisionCount != 2 {
		t.Fatalf("unexpected revised artifact: %+v", revised)
	}
	res = serveRequest(app, http.MethodGet, contentPath, nil, "")
	if !strings.Contains(res.Body.String(), "Revision zero") {
		t.Fatalf("revision zero changed: %s", res.Body.String())
	}

	res = serveRequest(app, http.MethodPost, "/wc/api/artifacts/"+created.ID+"/revisions/0/restore", nil, "")
	if res.Code != http.StatusCreated {
		t.Fatalf("restore status=%d body=%s", res.Code, res.Body.String())
	}
	var restored struct {
		Artifact model.ClipDTO             `json:"artifact"`
		Revision model.ArtifactRevisionDTO `json:"revision"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Revision.Revision != 2 || restored.Artifact.Artifact.LatestRevision != 2 {
		t.Fatalf("restore did not copy forward: %+v", restored)
	}

	res = serveRequest(app, http.MethodDelete, "/wc/api/clips/"+created.ID, nil, "")
	if res.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d", res.Code)
	}
	res = serveRequest(app, http.MethodGet, contentPath, nil, "")
	if res.Code != http.StatusNotFound {
		t.Fatalf("deleted content status=%d", res.Code)
	}
}

func TestArtifactDocsAndLLMSTextRespectBasePath(t *testing.T) {
	app := testApp(t, "/wc/")
	res := serveRequest(app, http.MethodGet, "/wc/docs/artifact-api.md", nil, "")
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "revision `0`") {
		t.Fatalf("docs status=%d body=%s", res.Code, res.Body.String())
	}
	request := httptest.NewRequest(http.MethodGet, "/wc/llms.txt", nil)
	request.Host = "clips.example"
	request.Header.Set("X-Forwarded-Proto", "https")
	res = httptest.NewRecorder()
	app.Handler().ServeHTTP(res, request)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "https://clips.example/wc/") {
		t.Fatalf("llms status=%d body=%s", res.Code, res.Body.String())
	}
}

func uploadArtifact(t *testing.T, app *App, endpoint, name, content string) model.ClipDTO {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	res := serveRequest(app, http.MethodPost, endpoint, &body, writer.FormDataContentType())
	if res.Code != http.StatusCreated {
		t.Fatalf("upload status=%d body=%s", res.Code, res.Body.String())
	}
	if strings.Contains(endpoint, "/revisions") {
		var response struct {
			Artifact model.ClipDTO `json:"artifact"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response.Artifact
	}
	var response model.ClipDTO
	if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response
}

func serveRequest(app *App, method, target string, body *bytes.Buffer, contentType string) *httptest.ResponseRecorder {
	var requestBody = strings.NewReader("")
	if body != nil {
		requestBody = strings.NewReader(body.String())
	}
	request := httptest.NewRequest(method, target, requestBody)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
		request.Header.Set("Content-Length", strconv.Itoa(requestBody.Len()))
	}
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	return response
}
