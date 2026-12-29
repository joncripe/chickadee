// Package collect runs the collectors.
package collect

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/mostlybirds/chickadee/internal/github"
	"github.com/mostlybirds/chickadee/internal/metrics"
)

// Collector gathers one section.
type Collector struct {
	ID          string
	Title       string
	Description string
	Metrics     []metrics.Metric
	Settings    []string
	Collect     func(context.Context, Request) ([]metrics.Point, error)
}

// Request is a collector's input.
type Request struct {
	GitHub   github.Client
	Repo     string
	Settings map[string]string
	Now      time.Time
	Since    time.Time
	Saved    map[string]bool
}

// Choice is a turned-on collector.
type Choice struct {
	Collector Collector
	Settings  map[string]string
}

// ParseSections reads the sections input.
func ParseSections(input string, available []Collector) ([]Choice, error) {
	var choices []Choice
	for line := range strings.Lines(input) {
		words := strings.Fields(line)
		if len(words) == 0 {
			continue
		}

		id := words[0]
		index := slices.IndexFunc(available, func(c Collector) bool { return c.ID == id })
		if index < 0 {
			return nil, fmt.Errorf("unknown section %q", id)
		}
		if slices.ContainsFunc(choices, func(c Choice) bool { return c.Collector.ID == id }) {
			return nil, fmt.Errorf("section %q is listed twice", id)
		}

		choice := Choice{Collector: available[index], Settings: map[string]string{}}
		for _, word := range words[1:] {
			name, value, _ := strings.Cut(word, "=")
			if value == "" {
				return nil, fmt.Errorf("section %q: setting %q must look like name=value", id, word)
			}
			if !slices.Contains(choice.Collector.Settings, name) {
				return nil, fmt.Errorf("section %q: unknown setting %q", id, name)
			}
			if _, ok := choice.Settings[name]; ok {
				return nil, fmt.Errorf("section %q: setting %q is listed twice", id, name)
			}
			choice.Settings[name] = value
		}
		choices = append(choices, choice)
	}
	return choices, nil
}

// Run updates the chosen sections.
func Run(ctx context.Context, client github.Client, history metrics.Data, choices []Choice, now time.Time) (metrics.Data, error) {
	now = now.UTC().Truncate(time.Second)
	data := history
	data.UpdatedAt = now
	data.Sections = make([]metrics.Section, 0, len(choices))

	var errs []error
	for i, choice := range choices {
		section, err := update(ctx, client, history, choice, now, len(choices)-i)
		if err != nil {
			errs = append(errs, fmt.Errorf("section %q: %w", section.ID, err))
		}
		data.Sections = append(data.Sections, section)
	}

	for _, old := range history.Sections {
		if !slices.ContainsFunc(choices, func(c Choice) bool { return c.Collector.ID == old.ID }) {
			old.TurnedOff = true
			data.Sections = append(data.Sections, old)
		}
	}
	return data, errors.Join(errs...)
}

func update(ctx context.Context, client github.Client, history metrics.Data, choice Choice, now time.Time, left int) (metrics.Section, error) {
	if deadline, ok := ctx.Deadline(); ok {
		share, cancel := context.WithTimeout(ctx, time.Until(deadline)/time.Duration(left))
		defer cancel()
		ctx = share
	}

	collector := choice.Collector
	section := metrics.Section{
		ID:          collector.ID,
		Title:       collector.Title,
		Description: collector.Description,
		Settings:    choice.Settings,
		Metrics:     collector.Metrics,
	}
	request := Request{GitHub: client, Repo: history.Repo, Settings: choice.Settings, Now: now, Saved: map[string]bool{}}

	if i := slices.IndexFunc(history.Sections, func(s metrics.Section) bool { return s.ID == collector.ID }); i >= 0 {
		old := history.Sections[i]
		section.Points = old.Points
		if maps.Equal(old.Settings, choice.Settings) {
			section.LastSuccess = old.LastSuccess
		}
	}
	if section.LastSuccess != nil {
		request.Since = *section.LastSuccess
	}
	for _, point := range section.Points {
		request.Saved[point.ID] = true
	}

	points, err := collector.Collect(ctx, request)
	err = errors.Join(err, section.Add(points))
	section.OutOfDate = err != nil
	if err == nil {
		section.LastSuccess = &now
	}
	return section, err
}
