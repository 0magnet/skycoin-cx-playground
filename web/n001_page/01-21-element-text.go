//go:build js && wasm

package page

// ElementText returns the text of element as the page shows it.
func ElementText(element Element) string {
	return element.Get("innerText").String()
}
