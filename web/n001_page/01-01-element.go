//go:build js && wasm

// Package page is the only package of the workstation that calls the
// JavaScript of the page.
package page

import "syscall/js"

// Element is an element of the page.
type Element = js.Value
