<h1><img src="web/public/icon.svg" alt="WebClip logo" width="42" align="absmiddle"> WebClip</h1>

WebClip is a fast, self-hosted web clipboard for sharing text, files, and HTML
plans and reports from AI agents.

It uses Go for a lightweight backend and Svelte for a snappy interface, all in
one executable.

![WebClip clipboard interface](docs/images/homepage.png)

Paste text or drop media and files onto the page, then access them from any
device with a web browser.

## Highlights

WebClip is a frictionless team and cross-device clipboard for links, large
files, and media. It is also an easy way to share files with AI agents running
over SSH or in other environments where attachments are inconvenient.

### Live cross-device uploads

Uploads and their progress appear instantly across connected browsers. A link
can be copied while the upload is still running, and recipients will see its
live progress until the file becomes available.

![The same upload progressing simultaneously in two WebClip browser sessions](docs/images/live-upload-progress.png)

### Fast and offline-ready

- Installable PWA with a cached interface and recent clipboard context.
- Offline text is queued automatically; interrupted file uploads retry after
  reconnection while the page remains open, restarting from byte zero.
<!-- - Files stream directly to disk, while lazy previews, compressed thumbnails,
  pagination, and HTTP range requests keep transfers efficient.
- One Go process serves the embedded frontend, local files, and SQLite database. -->

Rich previews support images, audio, video, Markdown, and rendered math.
Per-clip expiry and undoable deletion keep a shared clipboard manageable.

### Built for AI-assisted work

Publish HTML or Markdown plans, reports, and static sites at a stable URL with
an immutable revision history.

Give a compatible AI coding agent the WebClip upload workflow with:

```sh
npx skills add JadenJSJ/webclip
```

Then give the agent your instance URL. It can save the project-specific setting
in `webclip.json`:

```json
{
  "baseUrl": "https://your-webclip.example/"
}
```

The skill also checks `WEBCLIP_BASE_URL` and
`~/.config/webclip/config.json`, so a single global configuration can be shared
across projects. You can then ask the agent, for example:

```text
Create an HTML report of my Codex token usage for the past month. Use
$webclip-upload to publish it to https://your-webclip.example/ and return the
stable share link.
```

The skill can publish new revisions to the same URL, list revision history, and
restore earlier revisions. Each instance also exposes an agent-readable guide
at `https://your-webclip.example/llms.txt`.

<!--
Agent context: WebClip is a cross-device clipboard and versioned artifact
publisher. Share an artifact's stable `links.viewer` URL; `links.content` points
to an immutable revision. Upload ordinary files as multipart field `files` to
`/api/clips/files`. See `docs/artifact-api.md` for versioned artifact uploads.
-->

## Run with Docker

The supplied Compose file stores data in a named volume and serves WebClip at `http://localhost:8080/`:

```sh
docker compose up -d
```

To update the image and recreate the container in one command:

```sh
./scripts/update-docker.sh
```

Or run the equivalent commands directly:

```sh
docker compose pull webclip
docker compose up -d --remove-orphans webclip
```

The image is published for `linux/amd64` and `linux/arm64` as `ghcr.io/jadenjsj/webclip`. Binary self-update is intentionally disabled inside the container; update the immutable container image instead.

### Docker with Caddy

An alternative Compose file includes Caddy and keeps WebClip private on the Compose network. For a local HTTP deployment:

```sh
docker compose -f compose.caddy.yaml up -d
```

Open `http://localhost/`. For a public domain, set the site address and Caddy will obtain and renew its TLS certificate automatically:

```sh
WEBCLIP_SITE_ADDRESS=clips.example.com \
  docker compose -f compose.caddy.yaml up -d
```

Ports 80 and 443 must reach the host for public certificate issuance. This does not add authentication; put an authentication layer in front of WebClip before exposing it publicly. To update this deployment with the supplied helper:

```sh
COMPOSE_FILE=compose.caddy.yaml ./scripts/update-docker.sh
```

## Run a release binary

Download the archive for your operating system and architecture from GitHub Releases, extract `webclip`, then run:

```sh
./webclip serve
```

WebClip listens on port 8080 and stores its database and uploaded files under `./data` by default. To check or install a binary release later:

```sh
./webclip update --check
./webclip update
```

Release archives are verified against the release's `checksums.txt` before installation. An installed release can also update itself automatically when `WEBCLIP_AUTO_UPDATE=true`; this is off by default. After installing an automatic update, WebClip gracefully closes its database and restarts the current process.

The web app's Settings dialog has a separate, disabled-by-default option to reload browser tabs automatically after a newly installed frontend becomes active.

## Configuration

Deployment configuration is read at runtime, not embedded in release binaries. WebClip has no implicit config-file location and does not generate a config file. With neither `--config` nor `WEBCLIP_CONFIG`, it uses the defaults below in memory; relative paths such as `./data` are resolved from the process working directory.

To keep a JSON configuration, copy the example somewhere appropriate and explicitly select it:

```sh
mkdir -p ~/.config/webclip
cp config.example.json ~/.config/webclip/config.json
./webclip serve --config ~/.config/webclip/config.json
```

Alternatively, set `WEBCLIP_CONFIG` to that path. Environment variables override values loaded from JSON.

| JSON key | Environment variable | Default |
| --- | --- | --- |
| `addr` | `WEBCLIP_ADDR` | `:8080` |
| `basePath` | `WEBCLIP_BASE_PATH` | `/` |
| `dataDir` | `WEBCLIP_DATA_DIR` | `./data` |
| `maxTextBytes` | `WEBCLIP_MAX_TEXT_BYTES` | `1048576` |
| `maxFileBytes` | `WEBCLIP_MAX_FILE_BYTES` | `134217728` |
| `defaultPageLimit` | `WEBCLIP_DEFAULT_PAGE_LIMIT` | `40` |
| `maxPageLimit` | `WEBCLIP_MAX_PAGE_LIMIT` | `100` |
| `defaultTTL` | `WEBCLIP_DEFAULT_TTL` | `0s` (never) |
| `thumbMaxSize` | `WEBCLIP_THUMB_MAX_SIZE` | `480` |
| `autoUpdate` | `WEBCLIP_AUTO_UPDATE` | `false` |
| `updateInterval` | `WEBCLIP_UPDATE_INTERVAL` | `24h` |
| `updateRepository` | `WEBCLIP_UPDATE_REPOSITORY` | `JadenJSJ/webclip` |

See [`config.example.json`](config.example.json) for a complete file. Machine-specific `config.json`, `.env` files, runtime data, and `AGENTS.local.md` are ignored by Git.

## Reverse proxy and paths

Serving WebClip at the domain root is the simplest and recommended layout:

```caddyfile
clips.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

If a subpath is required, set a descriptive base such as `WEBCLIP_BASE_PATH=/webclip/` and preserve that prefix when proxying:

```caddyfile
example.com {
    redir /webclip /webclip/ 308
    handle /webclip/* {
        reverse_proxy 127.0.0.1:8080
    }
}
```

Do not use Caddy's `handle_path` for this example because it strips the prefix before the request reaches WebClip. Changing the base path does not migrate or alter clipboard data.

<!-- The container health check and external monitors can use `/healthz`, which remains outside any configured application base path. -->

## Build from source

Requirements are Go 1.25.12 or newer, Node.js, pnpm, a C compiler, and platform support for CGO.

```sh
make check
make build
./dist/webclip serve
```

`make build` builds the frontend before compiling it into the server. The committed `web/dist` directory lets plain `go build ./cmd/webclip` work as well.
