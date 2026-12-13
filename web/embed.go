package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed dist/*
var DistFS embed.FS

// Sub returns the filesystem rooted at dist.
func Sub() (fs.FS, error) {
	return fs.Sub(DistFS, "dist")
}

// HTTPFS returns an http.FileSystem rooted at dist, ready to serve the SPA.
func HTTPFS() (http.FileSystem, error) {
	fsub, err := Sub()
	if err != nil {
		return nil, err
	}
	return http.FS(fsub), nil
}
