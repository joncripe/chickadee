// Package collect runs the collectors.
package collect

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/mostlybirds/chickadee/internal/github"
	"github.com/mostlybirds/chickadee/internal/metrics"
	"github.com/mostlybirds/chickadee/internal/oneoff"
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
		collector, err := find(id, available)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(choices, func(c Choice) bool { return c.Collector.ID == id }) {
			return nil, fmt.Errorf("section %q is listed twice", id)
		}

		choice := Choice{Collector: collector, Settings: map[string]string{}}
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

func find(id string, available []Collector) (Collector, error) {
	if strings.HasPrefix(id, oneoff.Folder) {
		if err := oneoff.CheckPath(id); err != nil {
			return Collector{}, fmt.Errorf("section %w", err)
		}
		return oneOff(id), nil
	}
	index := slices.IndexFunc(available, func(c Collector) bool { return c.ID == id })
	if index < 0 {
		return Collector{}, fmt.Errorf("unknown section %q", id)
	}
	return available[index], nil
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
		Title:       cmp.Or(collector.Title, collector.ID),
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
		if collector.Title == "" {
			section.Title, section.Description, section.Metrics = old.Title, old.Description, old.Metrics
		} else if err := checkUnits(old, collector.Metrics); err != nil {
			section.Metrics = old.Metrics
			section.OutOfDate = true
			return section, err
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

func checkUnits(old metrics.Section, current []metrics.Metric) error {
	if len(old.Points) == 0 {
		return nil
	}
	for _, metric := range current {
		i := slices.IndexFunc(old.Metrics, func(m metrics.Metric) bool { return m.ID == metric.ID })
		if i >= 0 && old.Metrics[i].Unit != metric.Unit {
			return fmt.Errorf("the unit is now %q, but the saved numbers are in %q. Change it back, or start a new section with a new file name", metric.Unit, old.Metrics[i].Unit)
		}
	}
	return nil
}
