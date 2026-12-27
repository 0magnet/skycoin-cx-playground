//go:build js && wasm

package browser

import window "github.com/skycoin/skycoin-cx-playground/web/n004_window"

// BrowserAppMake returns the app that opens the browser at an address.
func BrowserAppMake(browserState *BrowserState) window.App {
	return window.App{
		Name:   "browser",
		Title:  "netscrape",
		Help:   "a web browser, it opens servers on 127.0.0.1 in this tab",
		Width:  760,
		Height: 520,
		Open: func(arguments []string) (window.Pane, error) {
			pane := &browserPane{browserState: browserState}
			if len(arguments) > 0 {
				pane.startAddress = arguments[0]
			}
			return pane, nil
		},
	}
}
