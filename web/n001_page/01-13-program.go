//go:build js && wasm

package page

import "syscall/js"

// Program is a wasm program that bottle's proc runs in the page.
type Program struct {
	programValue js.Value
}
