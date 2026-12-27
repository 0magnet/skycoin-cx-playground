//go:build js && wasm

package window

import (
	"strconv"
	"strings"

	winbox "github.com/0magnet/winbox-go"

	page "github.com/skycoin/skycoin-cx-playground/web/n001_page"
)

// windowFind returns the window with the number in reference, or the top
// window whose title starts with reference.
func windowFind(action, reference string) (*winbox.WinBox, *page.Failure) {
	number, err := strconv.Atoi(reference)
	stack := winbox.Stack()
	for index := len(stack) - 1; index >= 0; index-- {
		open := stack[index]
		if err == nil && windowRowMake(open).WindowNumber == number || err != nil && reference != "" && strings.HasPrefix(open.Title, reference) {
			return open, nil
		}
	}
	return nil, &page.Failure{FailureAction: action, FailureReason: "no window " + strconv.Quote(reference) + " is open"}
}
