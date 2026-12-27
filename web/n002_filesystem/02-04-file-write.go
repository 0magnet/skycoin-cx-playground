//go:build js && wasm

package filesystem

import (
	"io/fs"
	"path"

	"github.com/0magnet/afero"
)

// FileWrite writes the file at filePath and makes the folders it needs.
func FileWrite(fileSystem FileSystem, filePath string, content []byte, mode fs.FileMode) error {
	if err := fileSystem.MkdirAll(path.Dir(filePath), 0o755); err != nil {
		return err
	}
	return afero.WriteFile(fileSystem, filePath, content, mode)
}
