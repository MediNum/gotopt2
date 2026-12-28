// Package main is the program gotopt2, for parsing command line arguments.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/filmil/gotopt2/pkg/opts"
	"github.com/filmil/gotopt2/pkg/version"
)

// wantsVersion reports whether the arguments ask for the program version.
//
// Unlike every other flag, --version is not defined by the configuration: it
// must work without one, and must not wait for one on stdin. Scanning stops at
// the first positional argument or at "--", just like the flag package does.
func wantsVersion(args []string) bool {
	for _, arg := range args {
		if arg == "--" || !strings.HasPrefix(arg, "-") {
			return false
		}
		if arg == "-version" || arg == "--version" {
			return true
		}
	}
	return false
}

func main() {
	if wantsVersion(os.Args[1:]) {
		fmt.Println(version.String("gotopt2"))
		return
	}
	go func() {
		// This goroutine will not run if the program exits before the
		// pause expires.
		const pause = 10
		<-time.After(pause * time.Second)
		fmt.Fprintf(os.Stderr, "gotopt2: %v seconds passed, did you forget to pass config as stdin?\n", pause)
		os.Exit(12)
	}()
	if err := opts.Run(os.Stdin, os.Args[1:], os.Stdout); err != nil {
		if err == flag.ErrHelp {
			// flag.ErrHelp means that the flag parser has written out the
			// usage. We exit with code 11 to signal help (fixes issue #11).
			os.Exit(11)
		}
		os.Exit(142)
	}
}
