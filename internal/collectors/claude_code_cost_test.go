package collectors

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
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

var reviewed = time.Date(2026, 12, 29, 8, 38, 36, 0, time.UTC)

type fakeActions struct {
	runs    []workflowRun
	jobs    map[int64][]workflowJob
	logs    map[int64]string
	broken  map[int64]bool
	first   string
	created []string
	read    []int64
}

func (f *fakeActions) client(t *testing.T) github.Client {
	t.Helper()
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	id := func(r *http.Request) int64 {
		number, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		return number
	}

	mux.HandleFunc("GET /repos/octocat/hello/actions/workflows/review.yml/runs", func(w http.ResponseWriter, r *http.Request) {
		f.created = append(f.created, r.URL.Query().Get("created"))
		_ = json.NewEncoder(w).Encode(map[string]any{"total_count": len(f.runs), "workflow_runs": f.runs})
	})
	mux.HandleFunc("GET /repos/octocat/hello/actions/runs/{id}/jobs", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("filter") != "all" {
			t.Error("jobs of earlier attempts weren't asked for")
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		jobs := f.jobs[id(r)]
		start := min((page-1)*100, len(jobs))
		_ = json.NewEncoder(w).Encode(map[string]any{"total_count": len(jobs), "jobs": jobs[start:min(start+100, len(jobs))]})
	})
	mux.HandleFunc("GET /repos/octocat/hello/actions/runs/{id}/attempts/1", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"conclusion": %q}`, f.first)
	})
	mux.HandleFunc("GET /repos/octocat/hello/actions/jobs/{id}/logs", func(w http.ResponseWriter, r *http.Request) {
		job := id(r)
		f.read = append(f.read, job)
		if f.broken[job] {
			w.WriteHeader(http.StatusForbidden)
			_, _ = fmt.Fprint(w, `{"message": "Resource not accessible by integration"}`)
			return
		}
		log, ok := f.logs[job]
		if !ok {
			w.WriteHeader(http.StatusGone)
			return
		}
		_, _ = fmt.Fprint(w, log)
	})
	return github.Client{API: server.URL, HTTP: server.Client()}
}

func (f *fakeActions) update(t *testing.T, workflow string, old metrics.Section) (metrics.Section, error) {
	t.Helper()
	settings := map[string]string{}
	if workflow != "" {
		settings["workflow"] = workflow
	}
	history := metrics.Data{Repo: "octocat/hello", Sections: []metrics.Section{old}}
	choices := []collect.Choice{{Collector: claudeCodeCost, Settings: settings}}
	data, err := collect.Run(t.Context(), f.client(t), history, choices, reviewed.Add(time.Hour))
	return data.Sections[0], err
}

func reviewRun(id int64, attempts int) workflowRun {
	return workflowRun{
		ID: id, Path: ".github/workflows/review.yml", Number: int(id), Attempt: attempts,
		Title: "Add a feeder", Status: "completed", Conclusion: "success", Created: reviewed, Link: fmt.Sprintf("https://example.com/runs/%d", id),
	}
}

func reviewJob(id int64, attempt int, name string) workflowJob {
	started := reviewed.Add(time.Duration(id) * time.Minute)
	return workflowJob{ID: id, Attempt: attempt, Name: name, Conclusion: "success", Started: started, Completed: started.Add(time.Minute)}
}

func costLog(costs ...string) string {
	log := "2026-12-29T08:38:59.62Z Running Claude Code\n"
	for _, cost := range costs {
		log += `2026-12-29T08:39:28.94Z   "total_cost_usd": ` + cost + ",\n"
	}
	return log
}

func TestClaudeCodeCostReadsASavedLog(t *testing.T) {
	log, err := os.ReadFile("testdata/claude-review-log.txt")
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeActions{
		runs: []workflowRun{reviewRun(5, 1)},
		jobs: map[int64][]workflowJob{5: {reviewJob(1, 1, "review")}},
		logs: map[int64]string{1: string(log)},
	}

	section, err := fake.update(t, "review.yml", metrics.Section{})
	if err != nil {
		t.Fatal(err)
	}

	dollars := 0.1583754
	want := []metrics.Point{{
		ID: "cost:5:1", Metric: "cost", Series: "review.yml", Time: reviewed.Add(time.Minute),
		Value: &dollars, Label: "#5", Title: "Add a feeder", Link: "https://example.com/runs/5/attempts/1",
	}}
	if !reflect.DeepEqual(section.Points, want) {
		t.Errorf("points = %+v, want %+v", section.Points, want)
	}
}

func TestClaudeCodeCostPoints(t *testing.T) {
	skipped := reviewJob(2, 1, "other")
	skipped.Conclusion = "skipped"
	carriedOver := reviewJob(1, 2, "review")
	carriedOver.ID = 2
	matrix := make([]workflowJob, 101)
	for i := range matrix {
		matrix[i] = reviewJob(int64(i+1), 1, "review")
	}
	running, skippedRun := reviewRun(5, 1), reviewRun(5, 1)
	running.Status = "in_progress"
	skippedRun.Conclusion = "skipped"
	failed, waiting := reviewRun(5, 1), reviewRun(5, 1)
	failed.Conclusion, waiting.Conclusion = "failure", "action_required"

	tests := map[string]struct {
		run  workflowRun
		jobs []workflowJob
		logs map[int64]string
		want map[string]string
	}{
		"several costs":      {reviewRun(5, 1), []workflowJob{reviewJob(1, 1, "review"), reviewJob(2, 1, "triage")}, map[int64]string{1: costLog("0.25", "0.5"), 2: costLog("1")}, map[string]string{"cost:5:1": "1.75"}},
		"compact and tiny":   {reviewRun(5, 1), []workflowJob{reviewJob(1, 1, "review")}, map[int64]string{1: `{"total_cost_usd":5e-7}`}, map[string]string{"cost:5:1": "0.0000005"}},
		"no cost":            {reviewRun(5, 1), []workflowJob{reviewJob(1, 1, "review")}, map[int64]string{1: costLog()}, map[string]string{"cost:5:1": "unknown"}},
		"one job's cost":     {reviewRun(5, 1), []workflowJob{reviewJob(1, 1, "lint"), reviewJob(2, 1, "review")}, map[int64]string{1: costLog(), 2: costLog("0.5")}, map[string]string{"cost:5:1": "0.5"}},
		"couldn't start":     {failed, nil, nil, map[string]string{"cost:5:1": "unknown"}},
		"needs approval":     {waiting, nil, nil, map[string]string{}},
		"log is gone":        {reviewRun(5, 1), []workflowJob{reviewJob(1, 1, "review")}, nil, map[string]string{}},
		"skipped job":        {reviewRun(5, 1), []workflowJob{reviewJob(1, 1, "review"), skipped}, map[int64]string{1: costLog("0.5")}, map[string]string{"cost:5:1": "0.5"}},
		"skipped run":        {skippedRun, []workflowJob{skipped}, nil, map[string]string{}},
		"still running":      {running, []workflowJob{reviewJob(1, 1, "review")}, map[int64]string{1: costLog("0.5")}, map[string]string{}},
		"re-run":             {reviewRun(5, 2), []workflowJob{reviewJob(1, 1, "review"), reviewJob(2, 2, "review")}, map[int64]string{1: costLog("0.5"), 2: costLog("0.25")}, map[string]string{"cost:5:1": "0.5", "cost:5:2": "0.25"}},
		"carried-over job":   {reviewRun(5, 2), []workflowJob{reviewJob(1, 1, "review"), carriedOver, reviewJob(3, 2, "post")}, map[int64]string{1: costLog("0.5"), 2: costLog("0.5"), 3: costLog()}, map[string]string{"cost:5:1": "0.5", "cost:5:2": "unknown"}},
		"more than 100 jobs": {reviewRun(5, 1), matrix, map[int64]string{101: costLog("0.5")}, map[string]string{"cost:5:1": "0.5"}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			fake := &fakeActions{runs: []workflowRun{test.run}, jobs: map[int64][]workflowJob{5: test.jobs}, logs: test.logs}
			section, err := fake.update(t, "review.yml", metrics.Section{})
			if err != nil {
				t.Fatal(err)
			}
			got := values(section.Points)
			for id, value := range got {
				got[id] = strings.TrimPrefix(value, "review.yml ")
			}
			if !maps.Equal(got, test.want) {
				t.Errorf("points = %v, want %v", got, test.want)
			}
		})
	}
}

func TestClaudeCodeCostChecksWhyAnEarlierAttemptHasNoJobs(t *testing.T) {
	for conclusion, want := range map[string]int{"action_required": 1, "failure": 2} {
		fake := &fakeActions{
			runs:  []workflowRun{reviewRun(5, 2)},
			jobs:  map[int64][]workflowJob{5: {reviewJob(1, 2, "review")}},
			logs:  map[int64]string{1: costLog("0.5")},
			first: conclusion,
		}
		section, err := fake.update(t, "review.yml", metrics.Section{})
		if err != nil {
			t.Fatal(err)
		}
		if len(section.Points) != want {
			t.Errorf("first attempt %q: points = %v, want %d", conclusion, values(section.Points), want)
		}
	}
}

func TestClaudeCodeCostReadsEachLogOnce(t *testing.T) {
	fake := &fakeActions{
		runs: []workflowRun{reviewRun(5, 1), reviewRun(6, 1)},
		jobs: map[int64][]workflowJob{5: {reviewJob(1, 1, "review")}, 6: {reviewJob(2, 1, "review")}},
		logs: map[int64]string{1: costLog("0.5"), 2: costLog()},
	}
	first, err := fake.update(t, "review.yml", metrics.Section{})
	if err != nil {
		t.Fatal(err)
	}
	fake.runs[0].Attempt = 2
	fake.jobs[5] = append(fake.jobs[5], reviewJob(3, 2, "review"))
	fake.logs[3] = costLog("0.25")

	second, err := fake.update(t, "review.yml", first)
	if err != nil {
		t.Fatal(err)
	}

	if want := []int64{1, 2, 3}; !slices.Equal(fake.read, want) {
		t.Errorf("read the logs of jobs %v, want %v", fake.read, want)
	}
	if len(second.Points) != 3 {
		t.Errorf("points = %v, want 3", values(second.Points))
	}
	if want := []string{"2026-09-30T09:38:36Z..2026-12-29T09:38:36Z", "2026-11-29T09:38:36Z..2026-12-29T09:38:36Z"}; !slices.Equal(fake.created, want) {
		t.Errorf("searched %v, want %v", fake.created, want)
	}
}

func TestClaudeCodeCostKeepsWhatItReadBeforeAnError(t *testing.T) {
	fake := &fakeActions{
		runs:   []workflowRun{reviewRun(5, 1), reviewRun(6, 1)},
		jobs:   map[int64][]workflowJob{5: {reviewJob(1, 1, "review")}, 6: {reviewJob(2, 1, "review")}},
		logs:   map[int64]string{1: costLog("0.5")},
		broken: map[int64]bool{2: true},
	}

	section, err := fake.update(t, "review.yml", metrics.Section{})

	if err == nil || !strings.Contains(err.Error(), "Resource not accessible") {
		t.Errorf("error = %v, want GitHub's reason", err)
	}
	if len(section.Points) != 1 || !section.OutOfDate {
		t.Errorf("section = %+v, want one point and out of date", section)
	}
}

func TestClaudeCodeCostNeedsAWorkflow(t *testing.T) {
	for workflow, want := range map[string]string{"": "needs a workflow", "typo.yml": `no workflow "typo.yml"`} {
		if _, err := (&fakeActions{}).update(t, workflow, metrics.Section{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("workflow %q gave error %v, want one with %q", workflow, err, want)
		}
	}
}
