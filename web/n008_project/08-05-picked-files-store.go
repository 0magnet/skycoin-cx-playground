//go:build js && wasm

package project

import (
	"path"
	"strings"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
)

// pickedFilesStore writes picked files under directory and returns their
// number. A zip file is extracted, every other file is copied by its name.
// The failure of action names the files that were not loaded.
func pickedFilesStore(action string, fileSystem filesystem.FileSystem, pick page.FilePick, directory string) (int, *page.Failure) {
	count := 0
	leftFiles := pick.UnreadFiles
	for _, file := range pick.PickedFiles {
		if strings.HasSuffix(strings.ToLower(file.Name), ".zip") && !strings.Contains(file.Name, "/") {
			extracted, leftMembers, err := archiveExtract(fileSystem, file.Content, directory)
			if err != nil {
				leftFiles = append(leftFiles, file.Name+": "+err.Error())
			}
			for _, leftMember := range leftMembers {
				leftFiles = append(leftFiles, file.Name+"/"+leftMember)
			}
			count += extracted
			continue
		}
		if err := filesystem.FileWrite(fileSystem, path.Join(directory, path.Clean("/"+file.Name)), file.Content, 0o644); err != nil {
			leftFiles = append(leftFiles, file.Name+": "+err.Error())
			continue
		}
		count++
	}
	return count, leftFilesFailure(action, leftFiles)
}
