package site

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", "site")
	now := time.Date(2026, 12, 28, 18, 30, 0, 5, time.FixedZone("CST", -6*60*60))
	data, err := NewData("octocat/hello.world", now)
	if err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := Write(dir, data); err != nil {
			t.Fatal(err)
		}
	}

	got, err := os.ReadFile(filepath.Join(dir, "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "schema": 1,
  "repo": "octocat/hello.world",
  "updatedAt": "2026-12-29T00:30:00Z"
}
`
	if string(got) != want {
		t.Errorf("data.json = %s, want %s", got, want)
	}
	for _, name := range []string{"index.html", "page.css", "page.js", "chickadee.svg"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Error(err)
		}
	}
}

func TestNewDataRejectsBadRepo(t *testing.T) {
	for _, repo := range []string{"", "hello", "octocat/", "/hello", "octocat/hello/world", "octocat/hel lo", "https://github.com/octocat/hello"} {
		if _, err := NewData(repo, time.Now()); err == nil {
			t.Errorf("NewData(%q) got no error", repo)
		}
	}
}
