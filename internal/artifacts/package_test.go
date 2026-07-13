package artifacts

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareSingleHTML(t *testing.T) {
	prepared, err := Prepare(t.TempDir(), bytes.NewBufferString("<h1>Hello</h1>"), "report.html", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if prepared.Revision.Revision != 0 || prepared.Revision.EntryPath != "report.html" || prepared.Revision.EntryKind != "html" {
		t.Fatalf("unexpected revision: %+v", prepared.Revision)
	}
	if _, err := os.Stat(filepath.Join(prepared.Path, "files", "report.html")); err != nil {
		t.Fatal(err)
	}
}

func TestPrepareZIPEntryInferenceAndManifest(t *testing.T) {
	for _, test := range []struct {
		name  string
		files map[string]string
		entry string
		title string
	}{
		{name: "root index", files: map[string]string{"index.html": "<h1>Home</h1>", "other.html": "Other"}, entry: "index.html"},
		{name: "single nested page", files: map[string]string{"site/report.md": "# Report", "site/image.svg": "<svg/>"}, entry: "site/report.md"},
		{name: "manifest", files: map[string]string{
			"one.html": "One", "two.html": "Two",
			ManifestName: `{"version":1,"entry":"two.html","title":"Chosen"}`,
		}, entry: "two.html", title: "Chosen"},
	} {
		t.Run(test.name, func(t *testing.T) {
			archive := zipBytes(t, test.files)
			prepared, err := Prepare(t.TempDir(), bytes.NewReader(archive), "site.zip", 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			if prepared.Revision.EntryPath != test.entry || prepared.Title != test.title || prepared.Revision.Revision != 0 {
				t.Fatalf("unexpected prepared artifact: %+v", prepared)
			}
		})
	}
}

func TestPrepareZIPRejectsAmbiguityAndTraversal(t *testing.T) {
	for _, test := range []struct {
		name string
		file map[string]string
		want error
	}{
		{name: "ambiguous", file: map[string]string{"one.html": "1", "two.md": "2"}, want: ErrManifestRequired},
		{name: "traversal", file: map[string]string{"../index.html": "bad"}, want: ErrInvalidPackage},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := Prepare(t.TempDir(), bytes.NewReader(zipBytes(t, test.file)), "site.zip", 1<<20)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func zipBytes(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
