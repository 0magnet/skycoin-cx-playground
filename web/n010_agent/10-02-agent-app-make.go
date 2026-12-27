//go:build js && wasm

package agent

import window "github.com/skycoin/skycoin-cx-playground/web/n004_window"

// AgentAppMake returns the app with the talk with the agent.
func AgentAppMake() window.App {
	return window.App{
		Name:   "agent",
		Title:  "agent",
		Help:   "an agent that controls this desktop, it asks before it changes a file",
		Width:  520,
		Height: 420,
		Open: func([]string) (window.Pane, error) {
			return agentPane{}, nil
		},
	}
}
