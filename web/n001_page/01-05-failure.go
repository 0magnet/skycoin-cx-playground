//go:build js && wasm

package page

import "strings"

// Failure is the error of every operation of the workstation. FailureShow
// shows it on the desktop, and a command prints it in its terminal.
type Failure struct {
	// FailureAction is what the person asked for, such as load project.
	FailureAction string
	FailureReason string
	// FailureFiles names each file that was left out, with the reason.
	FailureFiles []string
}

// FailureMake returns the Failure of action for err. An err that is a
// Failure already is returned as it is, and no err gives nil.
func FailureMake(action string, err error) *Failure {
	if err == nil {
		return nil
	}
	if failure, found := err.(*Failure); found {
		return failure
	}
	return &Failure{FailureAction: action, FailureReason: err.Error()}
}

// Error returns the text of the failure, with one line for each file.
func (failure *Failure) Error() string {
	return strings.Join(append([]string{failure.FailureAction + ": " + failure.FailureReason}, failure.FailureFiles...), "\n")
}
