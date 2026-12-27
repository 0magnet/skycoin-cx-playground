//go:build js && wasm

// Package terminal holds the windows with a shell.
package terminal

// greetingText is written once in each new terminal.
const greetingText = "CX workstation. cx is on the PATH: try  cd examples && cx hello-world.cx\r\n" +
	"cat ~/README.txt for the commands, edit FILE to edit, browse URL to open the browser.\r\n\r\n"
