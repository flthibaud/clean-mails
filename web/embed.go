// Package web exposes the built React app (web/dist) embedded in the Go binary.
package web

import (
	"embed"
	"io/fs"
)

// dist always contains at least .gitkeep, so the binary builds even when the
// front has not been built yet (the server then shows a hint instead).
//
//go:embed all:dist
var dist embed.FS

// Dist returns the content of web/dist.
func Dist() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // "dist" is a constant path that is always embedded
	}
	return sub
}
