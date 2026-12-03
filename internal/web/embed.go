package web

import "embed"

//go:embed index.html stats.html preview.html login.html register.html dashboard.html zaps-mark.svg
var Assets embed.FS

