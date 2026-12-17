// Package webui holds the parent and viewer pages for the computer app.
// scripts/build-desktop.sh copies web/dist here before building; the
// Docker image serves the same pages from MONTESSORI_WEB_DIR instead.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var files embed.FS

// Files returns the built pages, or nil when this build has none.
func Files() fs.FS {
	sub, err := fs.Sub(files, "dist")
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil
	}
	return sub
}
