//go:build js && wasm

package project

import (
	"fmt"
	"path"
	"strings"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
)

// pickedFilesStore writes picked files under directory and returns their
// number. A zip file is extracted, every other file is copied by its name.
func pickedFilesStore(fileSystem filesystem.FileSystem, files []page.PickedFile, directory string) (int, error) {
	count := 0
	for _, file := range files {
		if strings.HasSuffix(strings.ToLower(file.Name), ".zip") && !strings.Contains(file.Name, "/") {
			extracted, err := archiveExtract(fileSystem, file.Content, directory)
			count += extracted
			if err != nil {
				return count, fmt.Errorf("%s: %w", file.Name, err)
			}
			continue
		}
		if err := filesystem.FileWrite(fileSystem, path.Join(directory, path.Clean("/"+file.Name)), file.Content, 0o644); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
