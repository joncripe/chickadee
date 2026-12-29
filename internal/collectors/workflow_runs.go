package collectors

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mostlybirds/chickadee/internal/github"
)

const (
	firstDays = 90

	pageSize    = 100
	searchLimit = 1000
)

type workflowRun struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Title      string    `json:"display_title"`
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
	HeadCommit struct {
		Message string `json:"message"`
	} `json:"head_commit"`
}

func (r workflowRun) title() string {
	if r.Title == r.Name && r.Event != "push" && !strings.HasPrefix(r.Event, "pull_request") {
		return ""
	}
	subject, rest, _ := strings.Cut(r.HeadCommit.Message, "\n")
	if strings.HasPrefix(r.Title, "Merge pull request #") {
		title, _, _ := strings.Cut(strings.TrimSpace(rest), "\n")
		return strings.TrimSpace(title)
	}
	if start, isCut := strings.CutSuffix(r.Title, "…"); isCut && strings.HasPrefix(subject, start) {
		return strings.TrimSpace(subject)
	}
	return r.Title
}

// See docs/build-health.md
func listRuns(ctx context.Context, client github.Client, address string, from, to time.Time) ([]workflowRun, error) {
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
		if err := client.Get(ctx, address+"?"+query.Encode(), &page); err != nil {
			return runs, fmt.Errorf("listing workflow runs: %w", err)
		}

		if page.Total > searchLimit {
			if !from.Before(to) {
				return runs, fmt.Errorf("more than %d workflow runs started at %s, and GitHub doesn't list them all", searchLimit, from)
			}
			middle := from.Add(to.Sub(from) / 2).Truncate(time.Second)
			newer, err := listRuns(ctx, client, address, middle.Add(time.Second), to)
			if err != nil {
				return append(runs, newer...), err
			}
			older, err := listRuns(ctx, client, address, from, middle)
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
