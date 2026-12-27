//go:build js && wasm

package project

import (
	"archive/zip"
	"bytes"
	"io"
	"path"

	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
)

// archiveExtract writes the files of a zip archive under directory and
// returns their number.
func archiveExtract(fileSystem filesystem.FileSystem, content []byte, directory string) (int, error) {
	archive, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return 0, err
	}
	count := 0
	for _, member := range archive.File {
		name := path.Clean("/" + member.Name)
		if name == "/" {
			continue
		}
		target := path.Join(directory, name)
		if member.FileInfo().IsDir() {
			if err := fileSystem.MkdirAll(target, 0o755); err != nil {
				return count, err
			}
			continue
		}
		reader, err := member.Open()
		if err != nil {
			return count, err
		}
		body, err := io.ReadAll(reader)
		reader.Close() //nolint:errcheck // read only
		if err != nil {
			return count, err
		}
		mode := member.Mode().Perm()
		if mode == 0 {
			mode = 0o644
		}
		if err := filesystem.FileWrite(fileSystem, target, body, mode); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
