//go:build js && wasm

package shell

import (
	"context"
	"errors"
	"strings"

	webshshell "github.com/0magnet/websh/shell"
	"mvdan.cc/sh/v3/interp"

	filesystem "github.com/skycoin/skycoin-cx-playground/web/n002_filesystem"
)

// LineRun runs one command line in a new shell with no terminal, in
// directory, with stdin as its input. A job it starts with & keeps running,
// as it would in a terminal. The end of runContext stops the line.
func LineRun(runContext context.Context, directory, line, stdin string) *LineResult {
	result := &LineResult{}
	headless, err := webshshell.New(filesystem.FileSystemOpen(), strings.NewReader(stdin), &result.Stdout, &result.Stderr, environmentVariables()...)
	if err != nil {
		result.Stderr.WriteString(err.Error())
		result.ExitCode = 126
		return result
	}
	headless.OffThread = programOffThread
	if directory != "" {
		line = "cd " + WordQuote(directory) + " && " + line
	}
	_, err = headless.Run(runContext, line)
	var status interp.ExitStatus
	switch {
	case err == nil:
	case errors.As(err, &status):
		result.ExitCode = int(status)
	default:
		result.Stderr.WriteString(err.Error() + "\n")
		result.ExitCode = 2
	}
	return result
}
