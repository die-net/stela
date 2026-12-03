package testexec

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestWriteRunsAtOnce checks that an executable from Write runs at once
// while other goroutines fork, as parallel tests do. With os.WriteFile in
// its place, a child forked while the file is open keeps it open for
// writing, and Linux refuses to run it with "text file busy".
func TestWriteRunsAtOnce(t *testing.T) {
	t.Parallel()
	const workers, runs = 8, 50
	for w := range workers {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			failed := 0
			for i := range runs {
				path := filepath.Join(dir, fmt.Sprint(i))
				Write(t, path, strings.NewReader("#!/bin/sh\nexit 0\n"))
				if err := exec.CommandContext(t.Context(), path).Run(); err != nil { //nolint:gosec // G204: the script this test just wrote, with no arguments.
					if failed == 0 {
						t.Errorf("run: %v", err)
					}
					failed++
				}
			}
			if failed > 0 {
				t.Errorf("%d of %d runs failed", failed, runs)
			}
		})
	}
}

// TestWriteReplaces checks that Write replaces a longer file with exactly
// its content, and leaves the file executable by its owner.
func TestWriteReplaces(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "tool")
	Write(t, path, strings.NewReader("#!/bin/sh\necho a longer first version\n"))
	Write(t, path, strings.NewReader("#!/bin/sh\necho ok\n"))
	got, err := os.ReadFile(path) //nolint:gosec // G304: the test's own file.
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "#!/bin/sh\necho ok\n" {
		t.Errorf("content = %q", got)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o100 == 0 {
		t.Errorf("mode = %v, want it executable by its owner", info.Mode())
	}
}
