package webui

import "embed"

//go:embed dashboard.html
//go:embed static/style.css
var Assets embed.FS
