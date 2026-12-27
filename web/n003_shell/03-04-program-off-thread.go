//go:build js && wasm

package shell

import (
	"path"
	"strings"
)

// programOffThread says which programs run in a Worker: cx and its cores,
// so an endless loop cannot hold the page and Ctrl+C stops it. A run that
// enables the net library stays on the page thread, where bottle's vnet is.
func programOffThread(args []string) bool {
	switch path.Base(args[0]) {
	case "cx", "cx-core", "cx-core-image", "cxcorefile":
	default:
		return false
	}
	for i, argument := range args {
		if !strings.HasPrefix(argument, "--enable") && !strings.HasPrefix(argument, "-enable") {
			continue
		}
		value := argument
		if !strings.Contains(argument, "=") && i+1 < len(args) {
			value = args[i+1]
		}
		if strings.Contains(value, "net") {
			return false
		}
	}
	return true
}
