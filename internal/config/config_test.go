package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNormalizeBasePath(t *testing.T) {
	tests := map[string]string{
		"":         "/",
		"/":        "/",
		"wc":       "/wc/",
		"/wc":      "/wc/",
		"/wc/":     "/wc/",
		"tools/wc": "/tools/wc/",
	}
	for input, want := range tests {
		if got := NormalizeBasePath(input); got != want {
			t.Fatalf("NormalizeBasePath(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestLoadDefaultsToRootAndDisablesAutoUpdate(t *testing.T) {
	t.Setenv("WEBCLIP_CONFIG", "")
	t.Setenv("WEBCLIP_BASE_PATH", "")
	t.Setenv("WEBCLIP_AUTO_UPDATE", "")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BasePath != "/" {
		t.Fatalf("basePath = %q", cfg.BasePath)
	}
	if cfg.AutoUpdate {
		t.Fatal("auto update should be disabled by default")
	}
	if cfg.UpdateInterval != 24*time.Hour {
		t.Fatalf("update interval = %s", cfg.UpdateInterval)
	}
}

func TestLoadUpdateEnvironment(t *testing.T) {
	t.Setenv("WEBCLIP_CONFIG", "")
	t.Setenv("WEBCLIP_AUTO_UPDATE", "true")
	t.Setenv("WEBCLIP_UPDATE_INTERVAL", "2h")
	t.Setenv("WEBCLIP_UPDATE_REPOSITORY", "example/webclip")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AutoUpdate || cfg.UpdateInterval != 2*time.Hour || cfg.UpdateRepository != "example/webclip" {
		t.Fatalf("unexpected update config: %+v", cfg)
	}
}

func TestLoadRejectsShortUpdateInterval(t *testing.T) {
	t.Setenv("WEBCLIP_CONFIG", "")
	t.Setenv("WEBCLIP_UPDATE_INTERVAL", "5m")
	if _, err := Load(""); err == nil {
		t.Fatal("expected short update interval to fail")
	}
}

func TestLoadRejectsInvalidDefaultTTL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"defaultTTL":"later"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected invalid defaultTTL to fail")
	}
}

func TestJoinBase(t *testing.T) {
	if got := JoinBase("/", "api/config"); got != "/api/config" {
		t.Fatalf("root join = %q", got)
	}
	if got := JoinBase("/wc/", "/api/config"); got != "/wc/api/config" {
		t.Fatalf("subpath join = %q", got)
	}
}
