//go:build js && wasm

package page

// FilePick is what the person picked in the file picker, empty after a
// cancel.
type FilePick struct {
	PickedFiles []PickedFile
	// UnreadFiles names each file the browser could not read, with the reason.
	UnreadFiles []string
}
