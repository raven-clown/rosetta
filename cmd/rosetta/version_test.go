package main

import (
	"io"
	"runtime"
	"strings"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	tail := " " + runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH + "\n"
	tests := []struct {
		name    string
		version func() string
		want    string
	}{
		{name: "default", want: "rosetta dev" + tail},
		{name: "release build", version: func() string { return "v0.1.0" }, want: "rosetta v0.1.0" + tail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.version != nil {
				old := buildVersion
				t.Cleanup(func() { buildVersion = old })
				buildVersion = tt.version
			}
			var stdout, stderr syncBuffer
			if code := run(t.Context(), []string{"version"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
				t.Fatalf("exit code %d, stderr %q", code, stderr.String())
			}
			if got := stdout.String(); got != tt.want {
				t.Errorf("stdout = %q, want %q", got, tt.want)
			}
			if stderr.String() != "" {
				t.Errorf("stderr = %q, want nothing", stderr.String())
			}
		})
	}
}

func TestVersionCommandTakesNoArguments(t *testing.T) {
	var stderr syncBuffer
	if code := run(t.Context(), []string{"version", "--json"}, strings.NewReader(""), io.Discard, &stderr); code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage") {
		t.Errorf("stderr = %q", stderr.String())
	}
}
