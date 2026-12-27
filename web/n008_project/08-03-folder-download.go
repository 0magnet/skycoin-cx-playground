//go:build js && wasm

package project

import (
	"bytes"
	"fmt"
	"path"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
)

// folderDownload zips directory, its own name as the top folder, and hands
// the browser the zip file to save. It returns the name of the zip file and
// the number of files in it.
func folderDownload(fileSystem filesystem.FileSystem, directory string) (string, int, error) {
	directory = path.Clean(directory)
	information, err := fileSystem.Stat(directory)
	if err != nil {
		return "", 0, err
	}
	if !information.IsDir() {
		return "", 0, fmt.Errorf("%s is not a folder", directory)
	}
	name := path.Base(directory)
	if name == "/" || name == "." {
		name = "project"
	}
	var archive bytes.Buffer
	count, err := archiveWrite(fileSystem, path.Dir(directory), []string{directory}, &archive)
	if err != nil {
		return "", 0, err
	}
	page.DownloadStart(name+".zip", archive.Bytes())
	return name + ".zip", count, nil
}
