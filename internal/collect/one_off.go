package collect

import (
	"context"
	"time"

	"github.com/mostlybirds/chickadee/internal/metrics"
	"github.com/mostlybirds/chickadee/internal/oneoff"
)

const dailyValue = "value"

// See docs/adr/0005-one-off-metrics.md
func oneOff(path string) Collector {
	file, err := oneoff.Read(path)
	if err != nil {
		return Collector{
			ID:      path,
			Metrics: []metrics.Metric{},
			Collect: func(context.Context, Request) ([]metrics.Point, error) { return nil, err },
		}
	}
	return Collector{
		ID:          path,
		Title:       file.Title,
		Description: file.Description,
		Metrics:     []metrics.Metric{{ID: dailyValue, Title: "Daily value", Unit: file.Unit, Summary: metrics.Median}},
		Collect: func(_ context.Context, request Request) ([]metrics.Point, error) {
			// Middle of the UTC day
			when := file.Date.Add(12 * time.Hour)
			if when.After(request.Now) {
				when = request.Now
			}
			return []metrics.Point{{
				ID:     dailyValue + ":" + file.Date.Format(time.DateOnly),
				Metric: dailyValue,
				Series: oneoff.Name(path),
				Time:   when,
				Value:  file.Value,
			}}, nil
		},
	}
}
