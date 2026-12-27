//go:build js && wasm

package project

import (
	"archive/zip"
	"bytes"
	"io"
	"path"

	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
)

// archiveExtract writes the files of a zip archive under directory. It
// returns their number and the name of each file it could not write, with
// the reason. The error says that content is no zip archive.
func archiveExtract(fileSystem filesystem.FileSystem, content []byte, directory string) (int, []string, error) {
	archive, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return 0, nil, err
	}
	count := 0
	var leftFiles []string
	for _, member := range archive.File {
		name := path.Clean("/" + member.Name)
		if name == "/" {
			continue
		}
		target := path.Join(directory, name)
		if member.FileInfo().IsDir() {
			if err := fileSystem.MkdirAll(target, 0o755); err != nil {
				leftFiles = append(leftFiles, member.Name+": "+err.Error())
			}
			continue
		}
		mode := member.Mode().Perm()
		if mode == 0 {
			mode = 0o644
		}
		var body []byte
		reader, err := member.Open()
		if err == nil {
			body, err = io.ReadAll(reader)
			reader.Close() //nolint:errcheck // read only
		}
		if err == nil {
			err = filesystem.FileWrite(fileSystem, target, body, mode)
		}
		if err != nil {
			leftFiles = append(leftFiles, member.Name+": "+err.Error())
			continue
		}
		count++
	}
	return count, leftFiles, nil
}
