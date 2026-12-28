// Package version reports the version of the gotopt2 binaries.
package version

import (
	"fmt"
	"runtime/debug"
)

// Version is the version reported by the --version flag. It is empty in a
// build from a source tree, and can be set at build time with
//
//	-ldflags "-X github.com/filmil/gotopt2/pkg/version.Version=v2.9.0"
//
// When it is empty, the module version recorded in the Go build info is used
// instead. This is what `go install github.com/filmil/gotopt2/...@v2.9.0`
// records. If neither is available, the version is "dev".
var Version = ""

// resolve returns the version to report, preferring an explicitly set
// version, then the version recorded in the build info, and finally "dev".
func resolve(explicit, buildVersion string) string {
	if explicit != "" {
		return explicit
	}
	// "(devel)" is what the go command records for a build from a source
	// tree, and it is not a version anyone can use.
	if buildVersion != "" && buildVersion != "(devel)" {
		return buildVersion
	}
	return "dev"
}

// Read returns the version of the running binary.
func Read() string {
	var buildVersion string
	if bi, ok := debug.ReadBuildInfo(); ok {
		buildVersion = bi.Main.Version
	}
	return resolve(Version, buildVersion)
}

// String returns the line printed by the --version flag of the named binary.
func String(binary string) string {
	return fmt.Sprintf("%s version %s", binary, Read())
}
