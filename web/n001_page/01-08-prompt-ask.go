//go:build js && wasm

package page

import "syscall/js"

// PromptAsk asks question with suggestion as the answer to start from. The
// answer is empty when the person cancels.
func PromptAsk(question, suggestion string) string {
	answer := js.Global().Call("prompt", question, suggestion)
	if !answer.Truthy() {
		return ""
	}
	return answer.String()
}
