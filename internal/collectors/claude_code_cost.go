package collectors

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/mostlybirds/chickadee/internal/collect"
	"github.com/mostlybirds/chickadee/internal/github"
	"github.com/mostlybirds/chickadee/internal/metrics"
)

const (
	cost = "cost"

	// See docs/claude-code-cost.md
	rerunDays = 30
)

var costInLog = regexp.MustCompile(`"total_cost_usd":\s*(\d+(?:\.\d+)?(?:[eE][+-]?\d+)?)`)

var claudeCodeCost = collect.Collector{
	ID:          "claude-code-cost",
	Title:       "Claude Code cost",
	Description: "What Claude Code says each run of the workflow cost.",
	Metrics: []metrics.Metric{
		{ID: cost, Title: "Cost per run", Unit: "dollars", Summary: metrics.Median, AlsoShow: []metrics.Summary{metrics.Sum}},
	},
	Settings: []string{"workflow"},
	Collect:  collectClaudeCodeCost,
}

type workflowJob struct {
	ID         int64     `json:"id"`
	Attempt    int       `json:"run_attempt"`
	Name       string    `json:"name"`
	Conclusion string    `json:"conclusion"`
	Started    time.Time `json:"started_at"`
	Completed  time.Time `json:"completed_at"`
}

func collectClaudeCodeCost(ctx context.Context, request collect.Request) ([]metrics.Point, error) {
	workflow := request.Settings["workflow"]
	if workflow == "" {
		return nil, errors.New("it needs a workflow, such as workflow=claude-review.yml")
	}

	from := request.Now.AddDate(0, 0, -firstDays)
	if !request.Since.IsZero() {
		from = request.Since.AddDate(0, 0, -rerunDays)
	}
	address := "/repos/" + request.Repo + "/actions/workflows/" + url.PathEscape(workflow) + "/runs"
	runs, listErr := listRuns(ctx, request.GitHub, address, from, request.Now)
	if errors.Is(listErr, github.ErrNotFound) {
		return nil, fmt.Errorf("%s has no workflow %q", request.Repo, workflow)
	}

	var points []metrics.Point
	for _, run := range runs {
		found, err := run.costs(ctx, request)
		points = append(points, found...)
		if err != nil {
			return points, errors.Join(listErr, err)
		}
	}
	return points, listErr
}

func (r workflowRun) costs(ctx context.Context, request collect.Request) ([]metrics.Point, error) {
	if r.Status != "completed" || r.Attempt == 1 && (r.Conclusion == "skipped" || r.Conclusion == "action_required") {
		return nil, nil
	}
	var unread []int
	for attempt := 1; attempt <= r.Attempt; attempt++ {
		if !request.Saved[r.costID(attempt)] {
			unread = append(unread, attempt)
		}
	}
	if len(unread) == 0 {
		return nil, nil
	}

	jobs, err := listJobs(ctx, request.GitHub, request.Repo, r.ID)
	if err != nil {
		return nil, err
	}
	var points []metrics.Point
	for _, attempt := range unread {
		point, ok, err := r.attemptCost(ctx, request, attempt, jobs)
		if err != nil {
			return points, err
		}
		if ok {
			points = append(points, point)
		}
	}
	return points, nil
}

func (r workflowRun) costID(attempt int) string {
	return fmt.Sprintf("%s:%d:%d", cost, r.ID, attempt)
}

func (r workflowRun) attemptCost(ctx context.Context, request collect.Request, attempt int, jobs []workflowJob) (metrics.Point, bool, error) {
	point := metrics.Point{
		ID:     r.costID(attempt),
		Metric: cost,
		Series: path.Base(r.Path),
		Time:   r.Created,
		Label:  fmt.Sprintf("#%d", r.Number),
		Title:  r.title(),
		Link:   fmt.Sprintf("%s/attempts/%d", r.Link, attempt),
	}
	if attempt > 1 {
		point.Label += fmt.Sprintf(", attempt %d", attempt)
	}

	hasJobs, hasLogs := false, false
	for _, job := range jobs {
		if job.Attempt != attempt {
			continue
		}
		hasJobs = true
		if job.Conclusion == "skipped" || job.isCarriedOver(jobs) {
			continue
		}

		found, err := readCost(ctx, request.GitHub, request.Repo, job.ID)
		if errors.Is(err, github.ErrNotFound) {
			continue
		}
		if err != nil {
			return point, false, fmt.Errorf("reading the log of %s: %w", point.Link, err)
		}
		if !hasLogs || job.Started.Before(point.Time) {
			point.Time = job.Started
		}
		hasLogs = true
		if found != nil {
			if point.Value != nil {
				*found += *point.Value
			}
			point.Value = found
		}
	}
	if hasJobs {
		return point, hasLogs, nil
	}
	counts, err := r.attemptCounts(ctx, request, attempt)
	return point, counts, err
}

// See docs/claude-code-cost.md
func (r workflowRun) attemptCounts(ctx context.Context, request collect.Request, attempt int) (bool, error) {
	if attempt < r.Attempt {
		address := fmt.Sprintf("/repos/%s/actions/runs/%d/attempts/%d", request.Repo, r.ID, attempt)
		if err := request.GitHub.Get(ctx, address, &r); err != nil {
			return false, fmt.Errorf("looking up attempt %d of run %d: %w", attempt, r.ID, err)
		}
	}
	_, counts := r.outcome()
	return counts, nil
}

// See docs/claude-code-cost.md
func (j workflowJob) isCarriedOver(jobs []workflowJob) bool {
	return slices.ContainsFunc(jobs, func(other workflowJob) bool {
		return other.Attempt < j.Attempt && other.Name == j.Name && other.Started.Equal(j.Started) && other.Completed.Equal(j.Completed)
	})
}

func listJobs(ctx context.Context, client github.Client, repo string, run int64) ([]workflowJob, error) {
	var jobs []workflowJob
	for number := 1; ; number++ {
		var page struct {
			Total int           `json:"total_count"`
			Jobs  []workflowJob `json:"jobs"`
		}
		address := fmt.Sprintf("/repos/%s/actions/runs/%d/jobs?filter=all&per_page=%d&page=%d", repo, run, pageSize, number)
		if err := client.Get(ctx, address, &page); err != nil {
			return nil, fmt.Errorf("listing the jobs of run %d: %w", run, err)
		}
		jobs = append(jobs, page.Jobs...)
		if len(jobs) >= page.Total {
			return jobs, nil
		}
		if len(page.Jobs) == 0 {
			return nil, fmt.Errorf("GitHub listed %d of %d jobs of run %d", len(jobs), page.Total, run)
		}
	}
}

func readCost(ctx context.Context, client github.Client, repo string, job int64) (*float64, error) {
	log, err := client.Open(ctx, fmt.Sprintf("/repos/%s/actions/jobs/%d/logs", repo, job))
	if err != nil {
		return nil, err
	}
	defer log.Close() //nolint:errcheck

	var total *float64
	reader := bufio.NewReader(log)
	for {
		line, err := reader.ReadString('\n')
		for _, match := range costInLog.FindAllStringSubmatch(line, -1) {
			value, parseErr := strconv.ParseFloat(match[1], 64)
			if parseErr != nil {
				return nil, parseErr
			}
			if total == nil {
				total = new(float64)
			}
			*total += value
		}
		if errors.Is(err, io.EOF) {
			return total, nil
		}
		if err != nil {
			return nil, err
		}
	}
}
