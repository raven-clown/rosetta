package main

import (
	"fmt"
	"io"
	"runtime"

	"github.com/raven-clown/rosetta"
)

// buildVersion is rosetta.Version, held in a variable so tests can set a release version.
var buildVersion = rosetta.Version

func version(args []string, stdout io.Writer) error {
	if len(args) > 0 {
		return fmt.Errorf("%w: version takes no arguments", errUsage)
	}
	_, err := fmt.Fprintf(stdout, "rosetta %s %s %s/%s\n", buildVersion(), runtime.Version(), runtime.GOOS, runtime.GOARCH)
	return err
}
