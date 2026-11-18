// Package web embeds the static UI.
package web

import "embed"

//go:embed index.html app.js style.css
var Files embed.FS
