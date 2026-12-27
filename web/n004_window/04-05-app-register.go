//go:build js && wasm

package window

import "github.com/0magnet/desk"

// AppRegister adds app to the desk.
func AppRegister(app App) {
	desk.Register(app)
}
