//go:build js && wasm

package page

import (
	"errors"
	"syscall/js"
)

// promiseAwait waits for a JavaScript promise.
func promiseAwait(promise js.Value) (js.Value, error) {
	settled := make(chan struct{})
	var value js.Value
	var failure error
	var onResolve, onReject js.Func
	onResolve = js.FuncOf(func(_ js.Value, arguments []js.Value) any {
		value = arguments[0]
		close(settled)
		return nil
	})
	onReject = js.FuncOf(func(_ js.Value, arguments []js.Value) any {
		failure = errors.New(js.Global().Get("String").Invoke(arguments[0]).String())
		close(settled)
		return nil
	})
	promise.Call("then", onResolve, onReject)
	<-settled
	onResolve.Release()
	onReject.Release()
	return value, failure
}
