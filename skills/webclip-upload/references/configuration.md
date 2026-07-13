# WebClip uploader configuration

## Base URL lookup

The script uses the first valid source:

1. `--base-url` supplied for the current task.
2. `WEBCLIP_BASE_URL`.
3. `webclip.json` in the current directory.
4. The nearest `webclip.json` while walking parent directories.
5. `~/.config/webclip/config.json`.
6. An interactive prompt; non-interactive runs fail with instructions to ask the user.

Configuration files use:

```json
{
  "baseUrl": "https://clips.example/"
}
```

Files without `baseUrl` are ignored so WebClip's server configuration can share the global path. Invalid explicit values fail immediately. URLs must be absolute HTTP(S) URLs and retain their path prefix.

## Commands

```text
create <file-or-directory> [--title TEXT] [--description TEXT] [--expires-at RFC3339]
revise <artifact-id> <file-or-directory>
history <artifact-id>
restore <artifact-id> <revision>
```

All commands accept `--base-url URL` and `--json`. Without `--json`, create/revise/restore print the stable viewer URL and history prints a compact revision list.

Directory inputs are ZIP-compressed before upload. The script requires `curl` and either `zip` or Python 3. It excludes `.git` directories but otherwise preserves the directory tree.

## Package entry selection

Single HTML/Markdown files need no manifest. A ZIP needs no manifest when it has one conventional root index or exactly one HTML/Markdown page. Add root-level `webclip.artifact.json` for custom or ambiguous entry points. The manifest is artifact metadata; project uploader configuration is the separate `webclip.json` file.
