// Package static embeds the browser assets distributed with the server.
package static

import "embed"

// Files contains the browser assets served under /static.
//
//go:embed bootstrap.min.css greddit.css htmx.min.js community-cover.webp request-feedback.js
var Files embed.FS
