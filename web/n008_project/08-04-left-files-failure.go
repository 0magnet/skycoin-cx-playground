//go:build js && wasm

package project

import (
	"fmt"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
)

// leftFilesFailure returns the failure of action that names leftFiles, or
// nil when no file was left out.
func leftFilesFailure(action string, leftFiles []string) *page.Failure {
	if len(leftFiles) == 0 {
		return nil
	}
	reason := fmt.Sprintf("%d files were not loaded", len(leftFiles))
	if len(leftFiles) == 1 {
		reason = "1 file was not loaded"
	}
	return &page.Failure{FailureAction: action, FailureReason: reason, FailureFiles: leftFiles}
}
