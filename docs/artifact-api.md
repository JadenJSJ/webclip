# WebClip Artifact API

WebClip artifacts publish HTML, Markdown, or static-site ZIPs at a stable share URL. The first upload is revision `0`; each replacement appends an immutable revision.

## Create an artifact

Send `multipart/form-data` to `POST {WEBCLIP_BASE_URL}/api/artifacts` with one `file` field. Optional fields are `title`, `description`, and an RFC 3339 `expiresAt` value.

```bash
curl --fail-with-body --silent --show-error \
  -F 'file=@report.html' \
  -F 'title=Quarterly report' \
  https://clips.example/api/artifacts
```

The response is an artifact clip. `links.viewer` is the stable link to return to the user; `links.content` identifies the current immutable revision.

## Upload formats

- A single `.html`, `.htm`, `.md`, or `.markdown` file needs no manifest.
- A ZIP with exactly one root `index.html`, `index.htm`, `index.md`, or `index.markdown` needs no manifest.
- A ZIP containing exactly one HTML or Markdown file needs no manifest, even when supporting assets are present.
- Other ZIP layouts require `webclip.artifact.json` at the archive root.

Minimal manifest:

```json
{
  "version": 1,
  "entry": "site/home.html",
  "title": "Optional title",
  "description": "Optional description"
}
```

Upload fields override manifest title and description. Paths are case-sensitive and use `/` separators. Scripts, styles, fonts, images, media, downloads, relative links, and external URLs are served without an artifact-specific content restriction.

## Revisions

```text
POST /api/artifacts/{id}/revisions
GET  /api/artifacts/{id}/revisions
POST /api/artifacts/{id}/revisions/{revision}/restore
```

The revision upload is multipart with one `file`. Restoring copies the selected snapshot forward as a new revision; it never changes the old revision.

Viewer and content URLs:

```text
/view/{id}                    latest revision
/view/{id}/{revision}         fixed revision
/content/{id}/{revision}/     immutable static content root
```

Downloads are available at `/api/artifacts/{id}/download` and `/api/artifacts/{id}/revisions/{revision}/download`.

## Metadata and lifecycle

Patch `title`, `description`, or a future `expiresAt` with `PATCH /api/artifacts/{id}`. Use the existing clip endpoints for pinning, ranking, deletion, and restoration. User-deleted artifacts remain restorable for 24 hours. Expiration is permanent: expired metadata and every stored revision are removed by the cleanup worker and cannot be restored.

## Agent setup

Install the companion skill:

```bash
npx skills add JadenJSJ/webclip
```

The uploader resolves the instance URL from an explicit `--base-url`, `WEBCLIP_BASE_URL`, the nearest `webclip.json` while walking upward, or `~/.config/webclip/config.json`. If none is available, it asks the user.
