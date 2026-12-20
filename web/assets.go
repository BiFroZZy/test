package web

import "embed"

//go:embed index.html style.css invoice-demo.pdf
var Files embed.FS
