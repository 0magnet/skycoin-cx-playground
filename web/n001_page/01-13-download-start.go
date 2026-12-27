//go:build js && wasm

package page

import "syscall/js"

// DownloadStart hands the browser the content of a zip file to save as name.
func DownloadStart(name string, content []byte) {
	payload := js.Global().Get("Uint8Array").New(len(content))
	js.CopyBytesToJS(payload, content)
	parts := js.Global().Get("Array").New()
	parts.Call("push", payload)
	blob := js.Global().Get("Blob").New(parts, map[string]any{"type": "application/zip"})
	address := js.Global().Get("URL").Call("createObjectURL", blob)
	anchor := js.Global().Get("document").Call("createElement", "a")
	anchor.Set("href", address)
	anchor.Set("download", name)
	anchor.Call("click")
	js.Global().Call("setTimeout", js.FuncOf(func(js.Value, []js.Value) any {
		js.Global().Get("URL").Call("revokeObjectURL", address)
		return nil
	}), 10000)
}
