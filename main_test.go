package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestRunBuildsPage(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")

	if err := run([]string{"build", "--repo", "octocat/hello", "--out", out}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"index.html", "data.json"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Error(err)
		}
	}
}

func TestRunRejectsBadArguments(t *testing.T) {
	tests := map[string][]string{
		"no command":      {},
		"unknown command": {"sing"},
		"no repo":         {"build"},
		"unknown flag":    {"build", "--seeds", "5"},
		"extra argument":  {"build", "--repo", "octocat/hello", "extra"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := run(args, io.Discard, io.Discard); err == nil {
				t.Error("got no error")
			}
		})
	}
}
