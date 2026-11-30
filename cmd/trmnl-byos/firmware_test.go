package main

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

func TestOffered(t *testing.T) {
	t.Parallel()
	if got := offered(0); got != "-" {
		t.Errorf("offered(0) = %q, want -", got)
	}
	at := time.Date(2026, 3, 4, 5, 6, 7, 0, time.Local)
	if got, want := offered(at.Unix()), "2026-03-04 05:06:07"; got != want {
		t.Errorf("offered = %q, want %q", got, want)
	}
}

// TestFirmwareArgumentOrder checks that the ID or device a firmware command
// names can come before, between or after its flags. The database is empty,
// so a command that read its arguments gets as far as not finding what they
// name, and one that did not gets the usage.
func TestFirmwareArgumentOrder(t *testing.T) {
	t.Parallel()
	dir := dataDir(t)
	for _, tc := range []struct {
		name string
		cmd  func(...string) error
		args []string
	}{
		{"rollout, ID first", firmwareCmd(firmwareRollout), []string{"1", "-data", dir, "-canary", "ABC123"}},
		{"rollout, ID last", firmwareCmd(firmwareRollout), []string{"-data", dir, "-canary", "ABC123", "1"}},
		{"rollout, ID between", firmwareCmd(firmwareRollout), []string{"-data", dir, "1", "-canary", "ABC123"}},
		{"rollout, flag last", firmwareCmd(firmwareRollout), []string{"-canary", "ABC123", "1", "-data", dir}},
		{"cancel, ID first", firmwareCmd(firmwareCancel), []string{"1", "-data", dir}},
		{"cancel, ID last", firmwareCmd(firmwareCancel), []string{"-data", dir, "1"}},
		{"device, name first", firmwareCmd(firmwareDevice), []string{"ABC123", "-data", dir, "-updates", "on"}},
		{"device, name last", firmwareCmd(firmwareDevice), []string{"-data", dir, "-updates", "on", "ABC123"}},
		{"device, name between", firmwareCmd(firmwareDevice), []string{"-data", dir, "ABC123", "-updates", "on"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.cmd(tc.args...)
			if err == nil || strings.Contains(err.Error(), "usage:") {
				t.Errorf("error = %v, want one that is not the usage", err)
			}
		})
	}
}

// firmwareCmd returns cmd as a function of its arguments alone.
func firmwareCmd(cmd func(context.Context, []string, io.Writer) error) func(...string) error {
	return func(args ...string) error { return cmd(context.Background(), args, io.Discard) }
}
