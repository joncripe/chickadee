package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mostlybirds/chickadee/internal/collect"
	"github.com/mostlybirds/chickadee/internal/collectors"
	"github.com/mostlybirds/chickadee/internal/metrics"
)

func publish(t *testing.T, dir string) {
	t.Helper()
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	mux.HandleFunc("GET /repos/octocat/hello/pages", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"html_url": "%s/hello/", "build_type": "workflow"}`, server.URL)
	})
	mux.HandleFunc("GET /hello/{file...}", func(w http.ResponseWriter, r *http.Request) {
		content, err := os.ReadFile(filepath.Join(dir, cmp.Or(r.PathValue("file"), "index.html")))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(content)
	})
	t.Setenv("GITHUB_API_URL", server.URL)
}

func readData(t *testing.T, dir string) metrics.Data {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(dir, "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := metrics.Parse(content)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRunBuildsOnTheLivePage(t *testing.T) {
	dir := t.TempDir()
	publish(t, dir)
	broken := errors.New("the branch snapped")
	var id string
	var collectErr error
	available := []collect.Collector{{
		ID:      "seeds",
		Metrics: []metrics.Metric{{ID: "count"}},
		Collect: func(context.Context, collect.Request) ([]metrics.Point, error) {
			return []metrics.Point{{ID: id, Metric: "count", Time: time.Now()}}, collectErr
		},
	}}
	build := func(extra ...string) error {
		args := append([]string{"build", "--repo", "octocat/hello", "--out", dir, "--sections", "seeds"}, extra...)
		return run(args, available, io.Discard, io.Discard)
	}

	id = "a"
	if err := build(); err == nil {
		t.Fatal("got no error without a history")
	}
	if err := build("--start-new-history=true"); err != nil {
		t.Fatal(err)
	}
	id, collectErr = "b", broken
	if err := build("--start-new-history=false"); !errors.Is(err, broken) {
		t.Fatalf("error = %v, want %v", err, broken)
	}
	if section := readData(t, dir).Sections[0]; len(section.Points) != 2 || !section.OutOfDate {
		t.Errorf("section = %+v, want two points and out of date", section)
	}

	id, collectErr = "c", nil
	if err := build("--start-new-history"); err != nil {
		t.Fatal(err)
	}
	if section := readData(t, dir).Sections[0]; len(section.Points) != 1 || section.OutOfDate {
		t.Errorf("section = %+v, want one point and up to date", section)
	}
}

func TestPreviewNeedsNoLivePage(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	t.Setenv("GITHUB_API_URL", server.URL)
	dir := t.TempDir()
	available := []collect.Collector{{
		ID:      previewSections,
		Metrics: []metrics.Metric{{ID: "count"}},
		Collect: func(context.Context, collect.Request) ([]metrics.Point, error) {
			return []metrics.Point{{ID: "a", Metric: "count", Time: time.Now()}}, nil
		},
	}}

	if err := run([]string{"preview", "--repo", "octocat/hello", "--out", dir}, available, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}

	data := readData(t, dir)
	if data.Repo != "octocat/hello" || len(data.Sections) != 1 || len(data.Sections[0].Points) != 1 {
		t.Errorf("data = %+v, want one point for octocat/hello", data)
	}
}

// See docs/adr/0003-separate-workflow-for-logs.md
func TestPublishWorkflowsMatch(t *testing.T) {
	read := func(name string) string {
		content, err := os.ReadFile(filepath.Join(".github", "workflows", name))
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(content), "\r\n", "\n")
	}
	want := strings.Replace(read("publish.yml"), "name: Publish metrics page\n", "name: Publish metrics page with logs\n", 1)
	pages := "      pages: read # Looks up the page's address\n"
	want = strings.Replace(want, pages, pages+"      actions: read # Reads job logs\n", 1)
	if read("publish-with-logs.yml") != want {
		t.Error("publish-with-logs.yml must match publish.yml, except for its name and actions: read")
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.FromSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestOneOffGuideExampleWorks(t *testing.T) {
	guide := readFile(t, "docs/one-off-metric.md")
	workflow := readFile(t, ".github/workflows/publish.yml")
	for text, content := range map[string]string{
		"name: chickadee-metrics\n          path: .metrics/\n          include-hidden-files: true\n": guide,
		"pattern: chickadee-metrics\n          path: .metrics\n":                                     workflow,
		"        .metrics/bundle-size.json\n":                                                        guide,
		"sh scripts/bundle-size.sh\n":                                                                guide,
	} {
		if !strings.Contains(content, text) {
			t.Errorf("the guide and publish.yml don't match, missing %q", text)
		}
	}
	script := regexp.MustCompile("(?s)```sh\n(.*?)```").FindStringSubmatch(guide)
	if script == nil {
		t.Fatal("the guide has no script")
	}

	shell, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("the script needs sh")
	}
	t.Chdir(t.TempDir())
	if exec.Command(shell, "-c", script[1]).Run() == nil {
		t.Error("the script passed without a bundle")
	}
	if err := os.Mkdir("dist", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("dist/app.js", []byte("chickadee"), 0o644); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command(shell, "-c", script[1]).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}

	const file = ".metrics/bundle-size.json"
	if err := run([]string{"check", file}, nil, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"preview", "--repo", "octocat/hello", "--sections", file}, nil, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	section := readData(t, "_site").Sections[0]
	if section.Title != "Bundle size" || len(section.Points) != 1 || *section.Points[0].Value != 9 {
		t.Errorf("section = %+v, want Bundle size with one point of 9", section)
	}
}

func TestCheckReadsEveryFile(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir(".metrics", 0o755); err != nil {
		t.Fatal(err)
	}
	good := `{"title": "Seeds", "description": "Seeds hidden so far.", "unit": "seeds", "date": "2026-12-29", "value": 1500000}`
	if err := os.WriteFile(".metrics/seeds.json", []byte(good), 0o644); err != nil {
		t.Fatal(err)
	}

	var output strings.Builder
	err := run([]string{"check", ".metrics/nests.json", "./.metrics/seeds.json"}, nil, &output, io.Discard)

	if err == nil || !strings.Contains(err.Error(), ".metrics/nests.json") {
		t.Errorf("error = %v, want one about nests.json", err)
	}
	if !strings.Contains(output.String(), "1500000") {
		t.Errorf("output = %q, want the value of seeds.json", &output)
	}
}

func TestPreviewSectionsExist(t *testing.T) {
	if _, err := collect.ParseSections(previewSections, collectors.All); err != nil {
		t.Error(err)
	}
}

func TestRunRejectsBadArguments(t *testing.T) {
	tests := map[string][]string{
		"no command":       {},
		"unknown command":  {"sing"},
		"no repo":          {"build"},
		"unknown flag":     {"build", "--seeds", "5"},
		"unknown section":  {"build", "--repo", "octocat/hello", "--sections", "worms"},
		"preview, no repo": {"preview"},
		"preview, history": {"preview", "--repo", "octocat/hello", "--start-new-history"},
		"check, no file":   {"check"},
		"extra argument":   {"build", "--repo", "octocat/hello", "extra"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			publish(t, ".")
			if err := run(args, nil, io.Discard, io.Discard); err == nil {
				t.Error("got no error")
			}
		})
	}
}
