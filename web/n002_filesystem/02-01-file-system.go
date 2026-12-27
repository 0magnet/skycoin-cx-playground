//go:build js && wasm

// Package filesystem is the only package of the workstation that calls afero.
package filesystem

import "github.com/0magnet/afero"

// FileSystem is a tree of files, as the shell and the file manager take it.
type FileSystem = afero.Fs
