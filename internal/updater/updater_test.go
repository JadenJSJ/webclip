package updater

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestParseVersion(t *testing.T) {
	version, err := parseVersion("v1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	if got := version.String(); got != "1.2.3" {
		t.Fatalf("version = %q", got)
	}
}

func TestParseVersionRejectsDevelopmentBuild(t *testing.T) {
	if _, err := parseVersion("dev"); !errors.Is(err, ErrDevelopmentBuild) {
		t.Fatalf("error = %v", err)
	}
}

func TestNewRejectsInvalidRepository(t *testing.T) {
	if _, err := New("webclip"); err == nil {
		t.Fatal("expected invalid repository to fail")
	}
}

func TestCheckFindsPlatformRelease(t *testing.T) {
	archive := archiveName(runtime.GOOS, runtime.GOARCH)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(githubRelease{
			TagName: "v1.2.0",
			HTMLURL: "https://example.test/release",
			Assets: []githubAsset{
				{Name: archive, BrowserDownloadURL: "https://example.test/archive"},
				{Name: "checksums.txt", BrowserDownloadURL: "https://example.test/checksums"},
			},
		})
	}))
	defer server.Close()
	client, err := New("example/webclip")
	if err != nil {
		t.Fatal(err)
	}
	client.apiBaseURL = server.URL
	result, err := client.Check(context.Background(), "1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Available || result.Latest != "1.2.0" {
		t.Fatalf("result = %+v", result)
	}
}

func TestApplyDownloadsVerifiesAndReplaces(t *testing.T) {
	payload := []byte("new executable")
	archiveData := tarball(t, payload)
	if runtime.GOOS == "windows" {
		archiveData = zipball(t, payload)
	}
	digest := sha256.Sum256(archiveData)
	archive := archiveName(runtime.GOOS, runtime.GOARCH)
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/example/webclip/releases/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "v1.2.0",
				HTMLURL: server.URL + "/release",
				Assets: []githubAsset{
					{Name: archive, APIURL: server.URL + "/archive"},
					{Name: "checksums.txt", APIURL: server.URL + "/checksums"},
				},
			})
		case "/archive":
			_, _ = w.Write(archiveData)
		case "/checksums":
			_, _ = w.Write([]byte(hex.EncodeToString(digest[:]) + "  " + archive + "\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	executable := filepath.Join(t.TempDir(), "webclip")
	if err := os.WriteFile(executable, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	client, err := New("example/webclip")
	if err != nil {
		t.Fatal(err)
	}
	client.apiBaseURL = server.URL
	client.http = server.Client()
	client.executable = func() (string, error) { return executable, nil }
	result, err := client.Apply(context.Background(), "1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Updated || result.Executable != executable {
		t.Fatalf("result = %+v", result)
	}
	got, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("executable = %q", got)
	}
}

func TestChecksumFor(t *testing.T) {
	digest := sha256.Sum256([]byte("archive"))
	data := []byte(hex.EncodeToString(digest[:]) + "  webclip_linux_amd64.tar.gz\n")
	got, err := checksumFor(data, "webclip_linux_amd64.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, digest[:]) {
		t.Fatalf("checksum = %x", got)
	}
}

func TestExtractTarball(t *testing.T) {
	payload := []byte("new executable")
	archive := tarball(t, payload)
	got, err := extractBinary("webclip_linux_amd64.tar.gz", archive)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("payload = %q", got)
	}
}

func tarball(t *testing.T, payload []byte) []byte {
	t.Helper()
	var archive bytes.Buffer
	gzipWriter := gzip.NewWriter(&archive)
	tarWriter := tar.NewWriter(gzipWriter)
	if err := tarWriter.WriteHeader(&tar.Header{Name: "webclip", Mode: 0o755, Size: int64(len(payload)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tarWriter.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

func TestExtractZip(t *testing.T) {
	payload := []byte("windows executable")
	got, err := extractBinary("webclip_windows_amd64.zip", zipball(t, payload))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("payload = %q", got)
	}
}

func zipball(t *testing.T, payload []byte) []byte {
	t.Helper()
	var archive bytes.Buffer
	zipWriter := zip.NewWriter(&archive)
	file, err := zipWriter.Create("webclip.exe")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := zipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

func TestReplaceExecutable(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "webclip")
	if err := os.WriteFile(executable, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := replaceExecutable(executable, []byte("new")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Fatalf("executable = %q", got)
	}
	info, err := os.Stat(executable)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %v", info.Mode().Perm())
	}
}
