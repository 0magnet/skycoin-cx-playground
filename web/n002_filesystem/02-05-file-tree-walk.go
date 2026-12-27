//go:build js && wasm

package filesystem

import (
	"path/filepath"

	"github.com/0magnet/afero"
)

// FileTreeWalk calls visit for root and every file and folder below it.
func FileTreeWalk(fileSystem FileSystem, root string, visit filepath.WalkFunc) error {
	return afero.Walk(fileSystem, root, visit)
}
