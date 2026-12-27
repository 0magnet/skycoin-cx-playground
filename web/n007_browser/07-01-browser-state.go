//go:build js && wasm

// Package browser holds the windows with the netscrape browser.
package browser

// BrowserState is the state of all browser windows.
type BrowserState struct {
	// browserMountCount numbers the elements the browsers draw in.
	browserMountCount int
}
