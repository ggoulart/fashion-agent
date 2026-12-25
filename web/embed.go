// Package web is the site, in React. "npm run build" writes it to dist.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var built embed.FS

func Files() fs.FS {
	files, err := fs.Sub(built, "dist")
	if err != nil {
		panic(err)
	}
	return files
}
