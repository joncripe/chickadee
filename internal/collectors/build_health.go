package collectors

import (
	"context"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/joncripe/chickadee/internal/collect"
	"github.com/joncripe/chickadee/internal/github"
	"github.com/joncripe/chickadee/internal/metrics"
)

const (
	runTime  = "run-time"
	passRate = "pass-rate"

	firstDays   = 90
	overlapDays = 7

	pageSize    = 100
	searchLimit = 1000

	// See docs/build-health.md
	longestRunTime = 24 * time.Hour
	unknownPath    = "BuildFailed"
)

var buildHealth = collect.Collector{
	ID:          "build-health",
	Title:       "Build health",
	Description: "How long each GitHub Actions workflow takes when it passes, and how often it passes on the default branch.",
	Metrics: []metrics.Metric{
		{ID: runTime, Title: "Run time", Unit: "seconds", Summary: metrics.Median},
		{ID: passRate, Title: "Pass rate", Unit: "passed", Summary: metrics.Share},
	},
	Collect: collectBuildHealth,
}

type workflowRun struct {
	ID         int64     `json:"id"`
	Path       string    `json:"path"`
	Number     int       `json:"run_number"`
	Attempt    int       `json:"run_attempt"`
	Event      string    `json:"event"`
	Branch     string    `json:"head_branch"`
	Status     string    `json:"status"`
	Conclusion string    `json:"conclusion"`
	Link       string    `json:"html_url"`
	Created    time.Time `json:"created_at"`
	Started    time.Time `json:"run_started_at"`
	Updated    time.Time `json:"updated_at"`
}

func collectBuildHealth(ctx context.Context, request collect.Request) ([]metrics.Point, error) {
	var repo struct {
		DefaultBranch string `json:"default_branch"`
	}
	if err := request.GitHub.Get(ctx, "/repos/"+request.Repo, &repo); err != nil {
		return nil, fmt.Errorf("looking up %s: %w", request.Repo, err)
	}

	from := request.Now.AddDate(0, 0, -firstDays)
	if !request.Since.IsZero() {
		from = request.Since.AddDate(0, 0, -overlapDays)
	}
	runs, err := listRuns(ctx, request.GitHub, request.Repo, from, request.Now)

	var points []metrics.Point
	for _, run := range runs {
		points = append(points, run.points(repo.DefaultBranch, request.Saved)...)
	}
	return points, err
}

// See docs/build-health.md
func listRuns(ctx context.Context, client github.Client, repo string, from, to time.Time) ([]workflowRun, error) {
	from, to = from.UTC().Truncate(time.Second), to.UTC().Truncate(time.Second)
	query := url.Values{
		"created":  {from.Format(time.RFC3339) + ".." + to.Format(time.RFC3339)},
		"per_page": {strconv.Itoa(pageSize)},
	}

	var runs []workflowRun
	for number := 1; ; number++ {
		query.Set("page", strconv.Itoa(number))
		var page struct {
			Total int           `json:"total_count"`
			Runs  []workflowRun `json:"workflow_runs"`
		}
		if err := client.Get(ctx, "/repos/"+repo+"/actions/runs?"+query.Encode(), &page); err != nil {
			return runs, fmt.Errorf("listing workflow runs: %w", err)
		}

		if page.Total > searchLimit {
			if !from.Before(to) {
				return runs, fmt.Errorf("more than %d workflow runs started at %s, and GitHub doesn't list them all", searchLimit, from)
			}
			middle := from.Add(to.Sub(from) / 2).Truncate(time.Second)
			newer, err := listRuns(ctx, client, repo, middle.Add(time.Second), to)
			if err != nil {
				return append(runs, newer...), err
			}
			older, err := listRuns(ctx, client, repo, from, middle)
			return slices.Concat(runs, newer, older), err
		}

		runs = append(runs, page.Runs...)
		if len(runs) >= page.Total {
			return runs, nil
		}
		if len(page.Runs) == 0 {
			return runs, fmt.Errorf("GitHub listed %d of %d workflow runs", len(runs), page.Total)
		}
	}
}

func (r workflowRun) points(defaultBranch string, saved map[string]bool) []metrics.Point {
	if r.Status != "completed" || r.Path == unknownPath {
		return nil
	}

	var points []metrics.Point
	add := func(metric string, value *float64) {
		id := fmt.Sprintf("%s:%d", metric, r.ID)
		if value == nil && !saved[id] {
			return
		}
		points = append(points, metrics.Point{
			ID:     id,
			Metric: metric,
			Series: path.Base(r.Path),
			Time:   r.Created,
			Value:  value,
			Label:  fmt.Sprintf("#%d", r.Number),
			Link:   r.Link,
		})
	}

	passed, counts := r.outcome()
	if !passed {
		add(runTime, nil)
	} else if seconds, ok := r.seconds(); ok {
		add(runTime, &seconds)
	}

	if !counts {
		add(passRate, nil)
	} else if r.Branch == defaultBranch && !strings.HasPrefix(r.Event, "pull_request") {
		value := 0.0
		if passed {
			value = 1
		}
		add(passRate, &value)
	}
	return points
}

func (r workflowRun) outcome() (passed, counts bool) {
	switch r.Conclusion {
	case "success":
		return true, true
	case "failure", "timed_out", "startup_failure":
		return false, true
	}
	return false, false
}

// See docs/build-health.md
func (r workflowRun) seconds() (float64, bool) {
	took := r.Updated.Sub(r.Started)
	return took.Seconds(), r.Attempt == 1 && took >= 0 && took < longestRunTime
}
