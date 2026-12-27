//go:build js && wasm

package window

import "github.com/0magnet/desk"

// AppOpen opens a window of the app name, or runs the app if it has none.
func AppOpen(name string, placement Placement, arguments ...string) error {
	_, err := desk.LaunchOpts(name, placement, arguments...)
	return err
}
