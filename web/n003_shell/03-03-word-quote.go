//go:build js && wasm

package shell

import "strings"

// WordQuote quotes text as one word for the shell.
func WordQuote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
