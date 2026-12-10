package echo

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/raven-clown/rosetta"
)

func run(t *testing.T, parts ...rosetta.Part) ([]rosetta.Event, error) {
	t.Helper()
	return runWith(t, nil, parts...)
}

func runWith(t *testing.T, opts []Option, parts ...rosetta.Part) ([]rosetta.Event, error) {
	t.Helper()
	var got []rosetta.Event
	err := New("echo", opts...).Run(context.Background(), &rosetta.Request{Input: parts}, rosetta.NewStream(func(e rosetta.Event) error {
		got = append(got, e)
		return nil
	}))
	return got, err
}

func TestEcho(t *testing.T) {
	tests := []struct {
		name  string
		parts []rosetta.Part
		text  string
	}{
		{"one part", []rosetta.Part{{Text: "hi"}}, "hi"},
		{"two parts", []rosetta.Part{{Text: "a"}, {Text: "b"}}, "a\nb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := run(t, tt.parts...)
			if err != nil {
				t.Fatal(err)
			}
			want := []rosetta.Event{rosetta.Step{Name: "echo"}, rosetta.TextDelta{Text: tt.text}, rosetta.Step{Name: "echo", Finished: true}}
			if fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestEchoEmptyInput(t *testing.T) {
	for name, parts := range map[string][]rosetta.Part{"no parts": nil, "data only": {{Data: json.RawMessage(`1`)}}} {
		if _, err := run(t, parts...); err == nil || err.Error() != "echo: no text in input" {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestEchoCard(t *testing.T) {
	c := New("parrot").Card()
	if c.Name != "parrot" || c.Description != "Repeats what you send." {
		t.Errorf("card = %#v", c)
	}
}

func TestEchoChunks(t *testing.T) {
	tests := []struct {
		name  string
		opts  []Option
		input string
		want  []string
	}{
		{"default is one chunk", nil, "hello big world", []string{"hello big world"}},
		{"one word", []Option{Words()}, "hello", []string{"hello"}},
		{"words", []Option{Words()}, "hello big world", []string{"hello ", "big ", "world"}},
		{"trailing space", []Option{Words()}, "hi there ", []string{"hi ", "there "}},
		{"runs of spaces and newlines", []Option{Words()}, "a  b\n\tc", []string{"a  ", "b\n\t", "c"}},
		{"leading space stays with the first word", []Option{Words()}, "  a b", []string{"  a ", "b"}},
		{"only spaces", []Option{Words()}, "   ", []string{"   "}},
		{"non-ASCII", []Option{Words()}, "héllo\u00a0wörld 日本", []string{"héllo\u00a0", "wörld ", "日本"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := runWith(t, tt.opts, rosetta.Part{Text: tt.input})
			if err != nil {
				t.Fatal(err)
			}
			if len(got) < 2 || fmt.Sprint(got[0]) != fmt.Sprint(rosetta.Step{Name: "echo"}) ||
				fmt.Sprint(got[len(got)-1]) != fmt.Sprint(rosetta.Step{Name: "echo", Finished: true}) {
				t.Fatalf("events = %v, want text between the two steps", got)
			}
			var deltas []string
			for _, e := range got[1 : len(got)-1] {
				d, ok := e.(rosetta.TextDelta)
				if !ok {
					t.Fatalf("event %#v, want a TextDelta", e)
				}
				deltas = append(deltas, d.Text)
			}
			if fmt.Sprintf("%q", deltas) != fmt.Sprintf("%q", tt.want) {
				t.Errorf("deltas = %q, want %q", deltas, tt.want)
			}
			if joined := strings.Join(deltas, ""); joined != tt.input {
				t.Errorf("joined deltas = %q, want the input %q", joined, tt.input)
			}
		})
	}
}
