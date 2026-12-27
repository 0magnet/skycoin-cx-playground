//go:build js && wasm

package window

import page "github.com/skycoin/skycoin-cx-playground/web/n001_page"

// WindowTextRead returns the text that a window shows, for a terminal its
// visible lines.
func WindowTextRead(reference string) (string, *page.Failure) {
	open, failure := windowFind("read window", reference)
	if failure != nil {
		return "", failure
	}
	return page.ElementText(open.Body), nil
}
