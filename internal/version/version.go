// Package version reports which build of trmnl-byos a binary is.
package version

import "runtime/debug"

// release is the version a release build sets with the linker, such as
// v0.1.0:
//
//	go build -ldflags "-X github.com/die-net/trmnl-byos-go/internal/version.release=v0.1.0"
//
// It is empty in every other build.
var release string

// String returns the binary's version: the one a release build set, else
// the module version Go recorded in the build, else "dev". Go records the
// tag for go install of a tagged version, and a pseudo-version with the
// commit for go build in a git checkout.
func String() string {
	info, ok := debug.ReadBuildInfo()
	return resolve(release, info, ok)
}

// resolve is String with its inputs given.
func resolve(release string, info *debug.BuildInfo, ok bool) string {
	if release != "" {
		return release
	}
	if ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
