//go:build js && wasm

package shell

// environmentVariables is the environment of every shell.
func environmentVariables() []string {
	return []string{
		"PATH=/bin",
		"HOME=" + HomeDirectory,
		"USER=user",
		"HOSTNAME=cx",
		"CXPATH=" + HomeDirectory + "/.cx",
		"EDITOR=edit",
	}
}
