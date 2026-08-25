package httpapi

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed web/*
var consoleFiles embed.FS

func consoleHandler() http.Handler {
	assets, err := fs.Sub(consoleFiles, "web")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(assets))
}
