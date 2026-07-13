---
name: webclip-upload
description: Publish HTML, Markdown, reports, plans, and multi-file static sites to a WebClip instance and return stable share links. Use when an agent needs to upload a rich document, create or revise a WebClip artifact, inspect artifact history, restore an earlier revision, or configure a project for WebClip uploads.
---

# WebClip Upload

Publish the finished artifact with `scripts/webclip-upload.mjs`, then return its `viewer` URL to the user.

## Workflow

1. Build and locally inspect the HTML, Markdown, or static-site directory.
2. Add `webclip.artifact.json` only when a ZIP/directory has an ambiguous entry point. Copy `assets/example.webclip.artifact.json` as a starting point.
3. Run `create` for a new stable link or `revise` when the user supplied an existing artifact ID.
4. Report the stable viewer URL, not the API or immutable content URL.

```bash
node scripts/webclip-upload.mjs create ./report.html --title "Report"
node scripts/webclip-upload.mjs create ./dist --description "Interactive report"
node scripts/webclip-upload.mjs revise ARTIFACT_ID ./dist
node scripts/webclip-upload.mjs history ARTIFACT_ID --json
node scripts/webclip-upload.mjs restore ARTIFACT_ID 0
```

Pass `--base-url` when the user explicitly supplies an instance. Otherwise the script follows the configured lookup chain and prompts only when no configuration exists. Read `references/configuration.md` for configuration, packaging, command, and error details.

Use external assets when helpful. Keep relative dependencies inside a directory/ZIP. WebClip revisions start at `0` and are immutable; restoring creates a new revision.
