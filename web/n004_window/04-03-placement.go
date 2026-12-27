//go:build js && wasm

package window

import "github.com/0magnet/desk"

// Placement is the title, place and size of a new window. An empty field
// takes the value of the app.
type Placement = desk.Options
