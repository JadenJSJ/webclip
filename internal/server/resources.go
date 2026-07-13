package server

import (
	"fmt"
	"net/http"
	"strings"

	webclipresources "github.com/JadenJSJ/webclip"
	"github.com/JadenJSJ/webclip/internal/config"
)

func (a *App) projectResources() http.Handler {
	server := http.FileServer(http.FS(webclipresources.Resources))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		server.ServeHTTP(w, r)
	})
}

func (a *App) handleLLMSText(w http.ResponseWriter, r *http.Request) {
	base := publicBaseURL(r, a.cfg.BasePath)
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Cache-Control", "public, no-cache")
	fmt.Fprintf(w, `# WebClip

> A self-hosted web clipboard and revisioned static-artifact publisher for people and AI agents.

WebClip accepts ordinary text/files and rich artifacts. Artifact revision numbers start at 0. A stable viewer URL always resolves to the latest revision, while revision content URLs remain immutable.

## Artifact API

- [Artifact API documentation](%sdocs/artifact-api.md): Upload formats, manifests, routes, revisions, and lifecycle.
- [Artifact manifest schema](%sdocs/webclip-artifact.schema.json): Repository-shipped JSON Schema for webclip.artifact.json.
- [Companion skill](%sskills/webclip-upload/SKILL.md): Agent workflow for publishing and revising artifacts.
- [WebClip configuration](%sapi/config): Instance limits and base-path information.

## Agent setup

- Install the skill with: npx skills add JadenJSJ/webclip
- This instance base URL is %s.
- Resolve upload configuration in this order: user-supplied URL, WEBCLIP_BASE_URL, nearest webclip.json while walking upward, ~/.config/webclip/config.json, then ask the user.
- Return the artifact links.viewer URL to the user after publishing.

## Optional

- [GitHub repository](https://github.com/JadenJSJ/webclip): Source, documentation, and installable skill.
`, base, base, base, base, base)
}

func publicBaseURL(r *http.Request, basePath string) string {
	scheme := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0])
	if scheme == "" {
		if r.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}
	host := r.Host
	if forwarded := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Host"), ",")[0]); forwarded != "" {
		host = forwarded
	}
	return scheme + "://" + host + config.NormalizeBasePath(basePath)
}
