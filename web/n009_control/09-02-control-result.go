//go:build js && wasm

package control

// ControlResult is what a ControlCommand gave. ControlText is written for a
// reader, and for a failed command it is the reason.
type ControlResult struct {
	ControlFailed bool   `json:"failed"`
	ControlText   string `json:"text"`
	// Only program_run sets these.
	ControlExitCode int    `json:"exitCode"`
	ControlStdout   string `json:"stdout"`
	ControlStderr   string `json:"stderr"`
}
