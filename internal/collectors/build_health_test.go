package collectors

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mostlybirds/chickadee/internal/collect"
	"github.com/mostlybirds/chickadee/internal/github"
	"github.com/mostlybirds/chickadee/internal/metrics"
)

const rerun = "47032791893"

func savedRuns(t *testing.T, name string) []workflowRun {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	var response struct {
		Runs []workflowRun `json:"workflow_runs"`
	}
	if err := json.Unmarshal(content, &response); err != nil {
		t.Fatal(err)
	}
	return response.Runs
}

type fakeGitHub struct {
	runs    []workflowRun
	missing int
	broken  int
	windows []string
}

func (f *fakeGitHub) client(t *testing.T) github.Client {
	t.Helper()
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	mux.HandleFunc("GET /repos/octocat/hello", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"default_branch": "main"}`)
	})
	mux.HandleFunc("GET /repos/octocat/hello/actions/runs", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		page, _ := strconv.Atoi(query.Get("page"))
		if page == f.broken {
			w.WriteHeader(http.StatusForbidden)
			_, _ = fmt.Fprint(w, `{"message": "API rate limit exceeded"}`)
			return
		}
		if page == 1 {
			f.windows = append(f.windows, query.Get("created"))
		}

		first, last, _ := strings.Cut(query.Get("created"), "..")
		from, err := time.Parse(time.RFC3339, first)
		if err != nil {
			t.Error(err)
		}
		to, err := time.Parse(time.RFC3339, last)
		if err != nil {
			t.Error(err)
		}
		found := []workflowRun{}
		for _, run := range f.runs {
			if !run.Created.Before(from) && !run.Created.After(to) {
				found = append(found, run)
			}
		}
		listed := found[:min(len(found), 1000)]
		start := min((page-1)*100, len(listed))
		answer := map[string]any{
			"total_count":   len(found) + f.missing,
			"workflow_runs": listed[start:min(start+100, len(listed))],
		}
		if err := json.NewEncoder(w).Encode(answer); err != nil {
			t.Error(err)
		}
	})
	return github.Client{API: server.URL, HTTP: server.Client()}
}

func (f *fakeGitHub) update(t *testing.T, history metrics.Data, now time.Time) (metrics.Section, error) {
	t.Helper()
	history.Repo = "octocat/hello"
	data, err := collect.Run(t.Context(), f.client(t), history, []collect.Choice{{Collector: buildHealth}}, now)
	return data.Sections[0], err
}

func values(points []metrics.Point) map[string]string {
	found := map[string]string{}
	for _, point := range points {
		value := "unknown"
		if point.Value != nil {
			value = strconv.FormatFloat(*point.Value, 'f', -1, 64)
		}
		found[point.ID] = point.Series + " " + value
	}
	return found
}

func TestBuildHealthReplacesAFailedRunThatPassesLater(t *testing.T) {
	now := time.Date(2026, 12, 3, 4, 10, 0, 0, time.UTC)
	before, err := (&fakeGitHub{runs: savedRuns(t, "runs-failed.json")}).update(t, metrics.Data{}, now)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"run-time:47032791884":  "pr-tests.yml 1242",
		"pass-rate:47032791884": "pr-tests.yml 1",
		"run-time:47032585249":  "pr-documentation.yml 39",
	}
	want["pass-rate:"+rerun] = "deploy-documentation.yml 0"
	if got := values(before.Points); !reflect.DeepEqual(got, want) {
		t.Errorf("first update = %v, want %v", got, want)
	}

	history := metrics.Data{Sections: []metrics.Section{before}}
	after, err := (&fakeGitHub{runs: savedRuns(t, "runs-rerun-passed.json")}).update(t, history, now.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	want["pass-rate:"+rerun] = "deploy-documentation.yml 1"
	if got := values(after.Points); !reflect.DeepEqual(got, want) {
		t.Errorf("second update = %v, want %v", got, want)
	}
}

func TestBuildHealthPoints(t *testing.T) {
	created := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	passing := workflowRun{
		ID: 1, Path: ".github/workflows/ci.yml", Number: 34, Attempt: 1, Event: "push", Branch: "main",
		Status: "completed", Conclusion: "success", Created: created, Started: created, Updated: created.Add(time.Minute),
	}
	bothSaved := map[string]bool{"run-time:1": true, "pass-rate:1": true}
	unknown := map[string]string{"run-time:1": "ci.yml unknown", "pass-rate:1": "ci.yml unknown"}

	tests := map[string]struct {
		change func(*workflowRun)
		saved  map[string]bool
		want   map[string]string
	}{
		"passed":              {func(*workflowRun) {}, nil, map[string]string{"run-time:1": "ci.yml 60", "pass-rate:1": "ci.yml 1"}},
		"failed":              {func(r *workflowRun) { r.Conclusion = "failure" }, nil, map[string]string{"pass-rate:1": "ci.yml 0"}},
		"timed out":           {func(r *workflowRun) { r.Conclusion = "timed_out" }, nil, map[string]string{"pass-rate:1": "ci.yml 0"}},
		"couldn't start":      {func(r *workflowRun) { r.Conclusion = "startup_failure" }, nil, map[string]string{"pass-rate:1": "ci.yml 0"}},
		"unknown workflow":    {func(r *workflowRun) { r.Path, r.Conclusion = "BuildFailed", "startup_failure" }, nil, map[string]string{}},
		"cancelled":           {func(r *workflowRun) { r.Conclusion = "cancelled" }, nil, map[string]string{}},
		"skipped":             {func(r *workflowRun) { r.Conclusion = "skipped" }, nil, map[string]string{}},
		"still running":       {func(r *workflowRun) { r.Status, r.Conclusion = "in_progress", "" }, bothSaved, map[string]string{}},
		"other branch":        {func(r *workflowRun) { r.Branch = "DEE-3" }, nil, map[string]string{"run-time:1": "ci.yml 60"}},
		"fork's main branch":  {func(r *workflowRun) { r.Event = "pull_request" }, nil, map[string]string{"run-time:1": "ci.yml 60"}},
		"logs deleted":        {func(r *workflowRun) { r.Updated = created.AddDate(0, 0, 90) }, bothSaved, map[string]string{"pass-rate:1": "ci.yml 1"}},
		"passed on a re-run":  {func(r *workflowRun) { r.Attempt = 2 }, bothSaved, map[string]string{"pass-rate:1": "ci.yml 1"}},
		"failed on a re-run":  {func(r *workflowRun) { r.Attempt, r.Conclusion = 2, "failure" }, bothSaved, map[string]string{"run-time:1": "ci.yml unknown", "pass-rate:1": "ci.yml 0"}},
		"cancelled on re-run": {func(r *workflowRun) { r.Attempt, r.Conclusion = 2, "cancelled" }, bothSaved, unknown},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			run := passing
			test.change(&run)
			if got := values(run.points("main", test.saved)); !reflect.DeepEqual(got, test.want) {
				t.Errorf("points = %v, want %v", got, test.want)
			}
		})
	}
}

func TestRunTitle(t *testing.T) {
	tests := map[string]struct {
		event, title, message, want string
	}{
		"pull request":               {"pull_request", "Add a feeder", "Fix typo", "Add a feeder"},
		"merge":                      {"push", "Merge pull request #17 from octocat/feeder", "Merge pull request #17 from octocat/feeder\n\nAdd a feeder\n\nMore", "Add a feeder"},
		"merge, Windows lines":       {"push", "Merge pull request #17 from octocat/feeder", "Merge pull request #17 from octocat/feeder\r\n\r\nAdd a feeder\r\nMore", "Add a feeder"},
		"merge without title":        {"push", "Merge pull request #17 from octocat/feeder", "Merge pull request #17 from octocat/feeder", ""},
		"cut off":                    {"push", "Add a feeder that every bird in the gar…", "Add a feeder that every bird in the garden likes (#9)\n\nMore", "Add a feeder that every bird in the garden likes (#9)"},
		"ends in dots":               {"pull_request", "Add a feeder…", "Fix typo", "Add a feeder…"},
		"manual run":                 {"workflow_dispatch", "CI", "Add a feeder", ""},
		"run-name on a pull request": {"pull_request", "CI", "Fix typo", "CI"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			run := workflowRun{Name: "CI", Title: test.title, Event: test.event, Path: "ci.yml", Attempt: 1, Status: "completed", Conclusion: "success"}
			run.HeadCommit.Message = test.message
			points := run.points("main", nil)
			if len(points) == 0 || points[0].Title != test.want {
				t.Errorf("points = %+v, want the title %q", points, test.want)
			}
		})
	}
}

func TestBuildHealthLooksBackFarEnough(t *testing.T) {
	now := time.Date(2026, 12, 29, 9, 23, 0, 0, time.UTC)
	lastSuccess := now.AddDate(0, 0, -2)
	tests := map[string]struct {
		history metrics.Data
		want    string
	}{
		"first update": {metrics.Data{}, "2026-09-30T09:23:00Z..2026-12-29T09:23:00Z"},
		"later update": {metrics.Data{Sections: []metrics.Section{{ID: "build-health", LastSuccess: &lastSuccess}}}, "2026-12-20T09:23:00Z..2026-12-29T09:23:00Z"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			fake := &fakeGitHub{}
			if _, err := fake.update(t, test.history, now); err != nil {
				t.Fatal(err)
			}
			if want := []string{test.want}; !slices.Equal(fake.windows, want) {
				t.Errorf("searched %v, want %v", fake.windows, want)
			}
		})
	}
}

func manyRuns(count int, newest time.Time, apart time.Duration) []workflowRun {
	runs := make([]workflowRun, count)
	for i := range runs {
		created := newest.Add(-time.Duration(i) * apart)
		runs[i] = workflowRun{
			ID: int64(i + 1), Path: "ci.yml", Attempt: 1, Branch: "main", Status: "completed", Conclusion: "failure",
			Created: created, Started: created, Updated: created,
		}
	}
	return runs
}

func TestBuildHealthFindsRunsPastTheSearchLimit(t *testing.T) {
	now := time.Date(2026, 12, 29, 9, 23, 0, 0, time.UTC)
	for _, count := range []int{1000, 1001, 2345} {
		section, err := (&fakeGitHub{runs: manyRuns(count, now, time.Second)}).update(t, metrics.Data{}, now)
		if err != nil {
			t.Fatal(err)
		}
		if len(section.Points) != count {
			t.Errorf("found %d runs, want %d", len(section.Points), count)
		}
	}
}

func TestBuildHealthSaysWhenRunsAreMissing(t *testing.T) {
	now := time.Date(2026, 12, 29, 9, 23, 0, 0, time.UTC)
	tests := map[string]struct {
		fake fakeGitHub
		want int
		err  string
	}{
		"too many in one second": {fakeGitHub{runs: manyRuns(1001, now, 0)}, 0, "more than 1000 workflow runs"},
		"list ends early":        {fakeGitHub{runs: manyRuns(150, now, time.Second), missing: 1}, 150, "150 of 151"},
		"a page fails":           {fakeGitHub{runs: manyRuns(150, now, time.Second), broken: 2}, 100, "API rate limit exceeded"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			section, err := test.fake.update(t, metrics.Data{}, now)
			if err == nil || !strings.Contains(err.Error(), test.err) {
				t.Errorf("error = %v, want one with %q", err, test.err)
			}
			if len(section.Points) != test.want || !section.OutOfDate {
				t.Errorf("got %d points, out of date = %v, want %d and true", len(section.Points), section.OutOfDate, test.want)
			}
		})
	}
}
