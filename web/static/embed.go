// Package static embeds the browser assets distributed with the server.
package static

import "embed"

// Files contains the stylesheets served under /static.
//
//go:embed bootstrap.min.css greddit.css
var Files embed.FS
