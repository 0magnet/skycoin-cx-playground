//go:build js && wasm

package filesystem

import "github.com/0magnet/afero"

// FileRead returns the content of the file at filePath.
func FileRead(fileSystem FileSystem, filePath string) ([]byte, error) {
	return afero.ReadFile(fileSystem, filePath)
}
