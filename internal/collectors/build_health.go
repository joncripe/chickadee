package collectors

import (
	"context"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/mostlybirds/chickadee/internal/collect"
	"github.com/mostlybirds/chickadee/internal/metrics"
)

const (
	runTime  = "run-time"
	passRate = "pass-rate"

	overlapDays = 7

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
	runs, err := listRuns(ctx, request.GitHub, "/repos/"+request.Repo+"/actions/runs", from, request.Now)

	var points []metrics.Point
	for _, run := range runs {
		points = append(points, run.points(repo.DefaultBranch, request.Saved)...)
	}
	return points, err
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
			Title:  r.title(),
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
