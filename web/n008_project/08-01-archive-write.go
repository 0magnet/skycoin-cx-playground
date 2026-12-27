//go:build js && wasm

// Package project moves folders between the workstation and the computer of
// the person, as zip files. A project is a folder.
package project

import (
	"archive/zip"
	"io"
	"io/fs"
	"strings"

	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
)

// archiveWrite writes every file under each of roots into a zip archive and
// returns their number. A file is named by its path relative to base.
func archiveWrite(fileSystem filesystem.FileSystem, base string, roots []string, output io.Writer) (int, error) {
	archive := zip.NewWriter(output)
	count := 0
	for _, root := range roots {
		err := filesystem.FileTreeWalk(fileSystem, root, func(filePath string, entry fs.FileInfo, err error) error {
			if err != nil {
				return err
			}
			name := strings.TrimPrefix(strings.TrimPrefix(filePath, base), "/")
			if name == "" {
				return nil
			}
			if entry.IsDir() {
				_, err := archive.Create(name + "/")
				return err
			}
			content, err := filesystem.FileRead(fileSystem, filePath)
			if err != nil {
				return err
			}
			header := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: entry.ModTime()}
			header.SetMode(entry.Mode())
			writer, err := archive.CreateHeader(header)
			if err != nil {
				return err
			}
			_, err = writer.Write(content)
			count++
			return err
		})
		if err != nil {
			return count, err
		}
	}
	return count, archive.Close()
}
