package assets

import (
	"embed"
	"io/fs"
)

//go:embed static
var staticFiles embed.FS

// FS returns the static files subtree, stripping the "static/" prefix.
func FS() fs.FS {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic("assets: failed to sub static FS: " + err.Error())
	}
	return sub
}
