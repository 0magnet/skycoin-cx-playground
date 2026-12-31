package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/skycoin/skycoin-cx-playground/n001_webapi"
	"github.com/skycoin/skycoin-cx-playground/n002_playground"
	"github.com/skycoin/skycoin-cx/t7-cx-command-embedding"
)

func main() {
	if code, ok := playground.RunChild(os.Args); ok {
		os.Exit(code)
	}

	workingDir, _ := os.Getwd()
	if err := playground.InitPlayground(workingDir); err != nil {
		// error captured while initiating the playground examples, should be handled in the future
		fmt.Println("Fail to initiating playground examples")
	}

	http.HandleFunc("/playground/examples", playground.GetExampleFileList)
	http.HandleFunc("/playground/examples/code", playground.GetExampleFileContent)

	http.Handle("/", http.FileServer(http.Dir("./_site")))
	http.Handle("/program/", webapi.NewAPI("/program", embedding.ProgramNew()))
	http.HandleFunc("/eval", playground.RunProgram)
	http.HandleFunc("/mem", playground.GetMemStatus)
	http.HandleFunc("/showast", playground.ShowAst)

	fmt.Println("Starting web service for CX playground on http://127.0.0.1:5336/")

	// SharedArrayBuffer needs an isolated page. Without a cache a new build shows on the next load.
	isolated := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Cache-Control", "no-store")
		http.DefaultServeMux.ServeHTTP(w, r)
	})
	http.ListenAndServe(":5336", isolated)
}
