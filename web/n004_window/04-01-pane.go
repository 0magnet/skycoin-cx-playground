//go:build js && wasm

// Package window is the only package of the workstation that calls desk, its
// panes and winbox.
package window

import "github.com/0magnet/desk"

// Pane is the content of a window. desk calls its Mount and Close.
type Pane = desk.Pane
