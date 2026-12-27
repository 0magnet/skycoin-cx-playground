//go:build js && wasm

package page

// ElementContains says whether inner is outer or an element below it.
func ElementContains(outer, inner Element) bool {
	return outer.Truthy() && outer.Call("contains", inner).Bool()
}
