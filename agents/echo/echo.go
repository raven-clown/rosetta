// Package echo is an agent that repeats its input, for demos and tests.
package echo

import (
	"context"
	"errors"
	"unicode"

	"github.com/raven-clown/rosetta"
)

var errNoText = errors.New("echo: no text in input")

// Option changes how an echo agent replies.
type Option func(*options)

type options struct {
	words bool
}

// Words makes the agent send each word, with its trailing space, as its own
// TextDelta, so a client sees the reply stream in.
func Words() Option {
	return func(o *options) { o.words = true }
}

// New returns an echo agent with the given name. By default the reply is one
// TextDelta.
func New(name string, opts ...Option) rosetta.Agent {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	card := rosetta.Card{Name: name, Description: "Repeats what you send."}
	return rosetta.Func(card, func(_ context.Context, req *rosetta.Request, out rosetta.Stream) error {
		text := req.Text()
		if text == "" {
			return errNoText
		}
		if err := out.Send(rosetta.Step{Name: "echo"}); err != nil {
			return err
		}
		chunks := []string{text}
		if o.words {
			chunks = words(text)
		}
		for _, c := range chunks {
			if err := out.Text(c); err != nil {
				return err
			}
		}
		return out.Send(rosetta.Step{Name: "echo", Finished: true})
	})
}

// words cuts s after each run of spaces that follows a word, so every chunk
// is a word with its trailing space and the chunks join back to s.
func words(s string) []string {
	var chunks []string
	start := 0
	word, space := false, false
	for i, r := range s {
		if unicode.IsSpace(r) {
			space = word
			continue
		}
		if space {
			chunks = append(chunks, s[start:i])
			start = i
			space = false
		}
		word = true
	}
	return append(chunks, s[start:])
}
