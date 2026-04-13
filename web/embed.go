package webui

import (
	"embed"
	"net/http"
)

//go:embed *.html css/* js/* vendor/xterm/*
var assets embed.FS

func FileSystem() http.FileSystem {
	return http.FS(assets)
}
