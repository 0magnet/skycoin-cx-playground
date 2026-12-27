//go:build js && wasm

package browser

import (
	"strconv"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
	shell "github.com/skycoin/skycoin-cx-playground/web/n003_shell"
)

// browserPane is a netscrape window. netscrape.wasm is a program of its own,
// fetched the first time a browser window opens.
type browserPane struct {
	browserState *BrowserState
	startAddress string
	program      page.Program
}

// Mount starts netscrape in element.
func (pane *browserPane) Mount(element page.Element) error {
	pane.browserState.browserMountCount++
	mountID := "cxdesk-browser-" + strconv.Itoa(pane.browserState.browserMountCount)
	page.ElementChildAdd(element, mountID)
	// netscrape reads its first address only from this name of the page.
	page.GlobalTextSet("__netscrapeStart", pane.startAddress)
	pane.program = page.ProgramStart("/opt/netscrape/browser.wasm", shell.HomeDirectory, map[string]any{"NETSCRAPE_MOUNT": mountID})
	return nil
}

// Close stops netscrape.
func (pane *browserPane) Close() {
	page.ProgramStop(pane.program)
	pane.program = page.Program{}
}
