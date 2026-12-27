//go:build js && wasm

package page

import "syscall/js"

// FilePickerOpen shows the browser's file picker. It must run while the
// page still has the click or key that asked for it. The files arrive on
// the returned channel, nil when the person cancels.
func FilePickerOpen(folder bool) <-chan []PickedFile {
	picked := make(chan []PickedFile, 1)
	input := js.Global().Get("document").Call("createElement", "input")
	input.Set("type", "file")
	if folder {
		input.Set("webkitdirectory", true)
	} else {
		input.Set("multiple", true)
	}
	var onChange, onCancel js.Func
	release := func() {
		onChange.Release()
		onCancel.Release()
	}
	onChange = js.FuncOf(func(js.Value, []js.Value) any {
		list := input.Get("files")
		go func() {
			defer release()
			var result []PickedFile
			for i := 0; i < list.Get("length").Int(); i++ {
				file := list.Index(i)
				buffer, err := promiseAwait(file.Call("arrayBuffer"))
				if err != nil {
					continue
				}
				bytesView := js.Global().Get("Uint8Array").New(buffer)
				content := make([]byte, bytesView.Get("length").Int())
				js.CopyBytesToGo(content, bytesView)
				name := file.Get("name").String()
				if relative := file.Get("webkitRelativePath"); relative.Type() == js.TypeString && relative.String() != "" {
					name = relative.String()
				}
				result = append(result, PickedFile{Name: name, Content: content})
			}
			picked <- result
		}()
		return nil
	})
	onCancel = js.FuncOf(func(js.Value, []js.Value) any {
		release()
		picked <- nil
		return nil
	})
	input.Set("onchange", onChange)
	input.Set("oncancel", onCancel)
	input.Call("click")
	return picked
}
