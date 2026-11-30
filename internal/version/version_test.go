package version

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	t.Parallel()
	built := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	for _, tc := range []struct {
		name    string
		release string
		info    *debug.BuildInfo
		ok      bool
		want    string
	}{
		{"release build", "v0.1.0", built("v0.0.0-20261130000000-abcdef123456"), true, "v0.1.0"},
		{"go install of a tag", "", built("v0.1.0"), true, "v0.1.0"},
		{"go build in a checkout", "", built("v0.1.1-0.20261130000000-abcdef123456+dirty"), true, "v0.1.1-0.20261130000000-abcdef123456+dirty"},
		{"no version recorded", "", built("(devel)"), true, "dev"},
		{"empty version", "", built(""), true, "dev"},
		{"no build info", "", nil, false, "dev"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := resolve(tc.release, tc.info, tc.ok); got != tc.want {
				t.Errorf("resolve(%q, ...) = %q, want %q", tc.release, got, tc.want)
			}
		})
	}
}

// releaseFlag is the linker flag that sets release, without its value.
const releaseFlag = "-X github.com/die-net/trmnl-byos-go/internal/version.release="

// TestReleaseFlag checks that the linker flag release builds pass sets
// the version, so a rename of release cannot leave every release saying
// "dev", and that each release build passes it.
func TestReleaseFlag(t *testing.T) {
	t.Parallel()
	out, err := exec.CommandContext(t.Context(), "go", "run", "-ldflags", releaseFlag+"v9.9.9", "./testdata/printversion").Output()
	if err != nil {
		t.Fatalf("go run: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != "v9.9.9" {
		t.Errorf("built with %sv9.9.9, the version is %q", releaseFlag, got)
	}

	repo, err := os.OpenRoot(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	for _, name := range []string{".goreleaser.yaml", "deploy/server/Dockerfile", "deploy/renderer/Dockerfile"} {
		b, err := repo.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), releaseFlag) {
			t.Errorf("%s does not set the version with %s", name, releaseFlag)
		}
	}
}
