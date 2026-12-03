// Package testexec writes executables that a test then runs.
//
// Only _test.go files may import it, which the depguard rule in
// .golangci.yml enforces.
package testexec

import (
	"io"
	"os"
	"syscall"
	"testing"
)

// Write writes content to path as an executable only its owner may run,
// replacing any file there, and fails the test if it cannot.
//
// A file written with os.WriteFile and run at once can fail on Linux with
// "text file busy" when parallel tests fork: a child forked while the file
// is open for writing holds that descriptor until the child execs, and
// Linux refuses to exec a file that is open for writing
// (https://go.dev/issue/22315). Write holds syscall.ForkLock for reading
// while the file is open, so no fork in this process can copy the
// descriptor.
func Write(t testing.TB, path string, content io.Reader) {
	t.Helper()
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o700) //nolint:gosec // G302,G304: a test's own executable, at a path the test chose.
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.Copy(f, content)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
