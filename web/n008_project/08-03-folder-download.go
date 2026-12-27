//go:build js && wasm

package project

import (
	"bytes"
	"path"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
)

// folderDownload zips directory, its own name as the top folder, and hands
// the browser the zip file to save. It returns the name of the zip file and
// the number of files in it. A failure names action.
func folderDownload(action string, fileSystem filesystem.FileSystem, directory string) (string, int, *page.Failure) {
	directory = path.Clean(directory)
	information, err := fileSystem.Stat(directory)
	if err != nil {
		return "", 0, page.FailureMake(action, err)
	}
	if !information.IsDir() {
		return "", 0, &page.Failure{FailureAction: action, FailureReason: directory + " is not a folder"}
	}
	name := path.Base(directory)
	if name == "/" || name == "." {
		name = "project"
	}
	var archive bytes.Buffer
	count, err := archiveWrite(fileSystem, path.Dir(directory), []string{directory}, &archive)
	if err != nil {
		return "", 0, page.FailureMake(action, err)
	}
	page.DownloadStart(name+".zip", archive.Bytes())
	return name + ".zip", count, nil
}
