//go:build js && wasm

package filesystem

import "github.com/0magnet/afero"

// FileSystemOpen returns the filesystem of the page, bottle's jsfs.
func FileSystemOpen() FileSystem {
	return afero.NewOsFs()
}
