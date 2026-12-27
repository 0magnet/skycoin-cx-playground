//go:build js && wasm

package shell

import (
	"context"

	webshshell "github.com/0magnet/websh/shell"
	"mvdan.cc/sh/v3/interp"

	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
)

// AppletCall is one run of a command that the workstation adds to the shell.
type AppletCall struct {
	AppletArguments []string
	appletContext   context.Context
	appletShell     *webshshell.Shell
	appletHandler   *interp.HandlerContext
}

// AppletFileSystem returns the files of the shell.
func (call *AppletCall) AppletFileSystem() filesystem.FileSystem {
	return call.appletShell.FS
}

// AppletDirectory returns the folder the command runs in.
func (call *AppletCall) AppletDirectory() string {
	return call.appletHandler.Dir
}

// AppletPathResolve returns the full path of filePath.
func (call *AppletCall) AppletPathResolve(filePath string) string {
	return webshshell.Resolve(call.appletHandler, filePath)
}

// AppletCancelled returns a channel that closes when Ctrl+C stops the command.
func (call *AppletCall) AppletCancelled() <-chan struct{} {
	return call.appletContext.Done()
}

// AppletOutputPrint prints to the output of the command.
func (call *AppletCall) AppletOutputPrint(format string, values ...any) {
	webshshell.Printf(call.appletHandler.Stdout, format, values...)
}

// AppletErrorPrint prints to the error output of the command.
func (call *AppletCall) AppletErrorPrint(format string, values ...any) {
	webshshell.Printf(call.appletHandler.Stderr, format, values...)
}

// AppletFileRead returns the content of the file at filePath.
func (call *AppletCall) AppletFileRead(filePath string) ([]byte, error) {
	return webshshell.ReadFile(call.appletShell, call.appletHandler, filePath)
}

// AppletFileWrite writes the file at filePath.
func (call *AppletCall) AppletFileWrite(filePath string, content []byte) error {
	_, err := webshshell.WriteFile(call.appletShell, call.appletHandler, filePath, content)
	return err
}
