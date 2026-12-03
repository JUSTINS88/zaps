package web

import "embed"

//go:embed index.html stats.html preview.html login.html register.html profile.html zaps-mark.svg
var Assets embed.FS

