//go:build js && wasm

package page

// PickedFile is one file the person picked, with the folder path the
// browser gives for a picked folder.
type PickedFile struct {
	Name    string
	Content []byte
}
