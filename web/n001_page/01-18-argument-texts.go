//go:build js && wasm

package page

import "syscall/js"

// argumentTexts returns the text of each argument, empty for one that is no
// string.
func argumentTexts(arguments []js.Value) []string {
	texts := make([]string, len(arguments))
	for i, argument := range arguments {
		if argument.Type() == js.TypeString {
			texts[i] = argument.String()
		}
	}
	return texts
}
