package webclip

import "embed"

// Resources contains the human and agent documentation shipped with WebClip.
//
//go:embed docs skills
var Resources embed.FS
