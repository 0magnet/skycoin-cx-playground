//go:build js && wasm

// Package shell is the only package of the workstation that calls websh and
// its shell interpreter.
package shell

// HomeDirectory is where the shell starts and the file manager opens.
const HomeDirectory = "/home/user"
