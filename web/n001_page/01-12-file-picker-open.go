//go:build js && wasm

package page

import "syscall/js"

// FilePickerOpen shows the browser's file picker. It must run while the
// page still has the click or key that asked for it. The files arrive on
// the returned channel, none when the person cancels.
func FilePickerOpen(folder bool) <-chan FilePick {
	picked := make(chan FilePick, 1)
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
			var pick FilePick
			for i := 0; i < list.Get("length").Int(); i++ {
				file := list.Index(i)
				name := file.Get("name").String()
				if relative := file.Get("webkitRelativePath"); relative.Type() == js.TypeString && relative.String() != "" {
					name = relative.String()
				}
				buffer, err := promiseAwait(file.Call("arrayBuffer"))
				if err != nil {
					pick.UnreadFiles = append(pick.UnreadFiles, name+": "+err.Error())
					continue
				}
				bytesView := js.Global().Get("Uint8Array").New(buffer)
				content := make([]byte, bytesView.Get("length").Int())
				js.CopyBytesToGo(content, bytesView)
				pick.PickedFiles = append(pick.PickedFiles, PickedFile{Name: name, Content: content})
			}
			picked <- pick
		}()
		return nil
	})
	onCancel = js.FuncOf(func(js.Value, []js.Value) any {
		release()
		picked <- FilePick{}
		return nil
	})
	input.Set("onchange", onChange)
	input.Set("oncancel", onCancel)
	input.Call("click")
	return picked
}
