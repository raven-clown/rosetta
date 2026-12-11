// Command hello serves one agent over MCP, A2A and AG-UI on :8080.
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/raven-clown/rosetta"
	"github.com/raven-clown/rosetta/server"
)

func handler() http.Handler {
	hello := rosetta.Func(rosetta.Card{Name: "hello", Description: "Greets you by what you send."},
		func(_ context.Context, req *rosetta.Request, out rosetta.Stream) error {
			return out.Text("Hello, " + req.Text() + "!")
		})
	return server.New(server.Options{}, hello).Handler()
}

func main() {
	srv := &http.Server{Addr: ":8080", Handler: handler(), ReadHeaderTimeout: 10 * time.Second}
	log.Println("serving hello on http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
