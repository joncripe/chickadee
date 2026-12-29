package site

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/mostlybirds/chickadee/internal/metrics"
)

func TestWrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", "site")
	data, err := metrics.New("octocat/hello.world")
	if err != nil {
		t.Fatal(err)
	}
	data.UpdatedAt = time.Date(2026, 12, 29, 0, 30, 0, 0, time.UTC)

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
  "updatedAt": "2026-12-29T00:30:00Z",
  "sections": []
}
`
	if string(got) != want {
		t.Errorf("data.json = %s, want %s", got, want)
	}

	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range files {
		names = append(names, file.Name())
	}
	if want := []string{"birds.css", "birds.js", "cards.js", "changes.js", "chart.js", "chickadee.svg", "clues.js", "data.json", "drag.js", "format.js", "index.html", "insights.js", "milestones.js", "page.css", "page.js", "planets.css", "planets.js", "season.js", "seasons.css", "stage.js", "summaries.js", "tilt.js", "visitors.js", "wanderer.css", "wanderer.js"}; !slices.Equal(names, want) {
		t.Errorf("files = %v, want %v", names, want)
	}
}
