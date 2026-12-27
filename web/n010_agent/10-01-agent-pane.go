//go:build js && wasm

// Package agent holds the window of the agent. The agent is a program of its
// own, which dist/js/agent-service.js runs, so no code of it is here.
package agent

import page "github.com/skycoin/skycoin-cx-playground/web/n001_page"

// agentPane is an agent window, drawn by dist/js/agent-window.js. All windows
// show the same talk.
type agentPane struct{}

// Mount draws the window in element.
func (agentPane) Mount(element page.Element) error {
	page.ElementFunctionCall("agentWindowMount", element)
	return nil
}

// Close leaves a running task alone, since the talk goes on in a new window.
func (agentPane) Close() {}
