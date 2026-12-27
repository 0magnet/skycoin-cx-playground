//go:build js && wasm

package window

import (
	"github.com/0magnet/desk"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
)

// AppOpen opens a window of the app name, or runs the app if it has none.
func AppOpen(name string, placement Placement, arguments ...string) *page.Failure {
	_, err := desk.LaunchOpts(name, placement, arguments...)
	return page.FailureMake("open "+name, err)
}
