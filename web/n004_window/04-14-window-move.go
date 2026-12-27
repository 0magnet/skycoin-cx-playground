//go:build js && wasm

package window

import (
	winbox "github.com/0magnet/winbox-go"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
)

// windowReachableSize is how much of a moved window stays on the page.
const windowReachableSize = 80

// WindowMove moves the top left corner of a window to x and y, or as near as
// its title bar stays in reach. It returns the window where it is then.
func WindowMove(reference string, x, y int) (WindowRow, *page.Failure) {
	open, failure := windowFind("move window", reference)
	if failure != nil {
		return WindowRow{}, failure
	}
	if open.Min || open.Max {
		open.Restore()
	}
	pageWidth, pageHeight := page.PageSizeRead()
	left := min(max(float64(x), windowReachableSize-open.Width), pageWidth-windowReachableSize)
	top := min(max(float64(y), 0), pageHeight-windowReachableSize)
	open.Move(winbox.Px(left), winbox.Px(top))
	return windowRowMake(open), nil
}
