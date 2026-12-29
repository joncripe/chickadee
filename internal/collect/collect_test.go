package collect

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mostlybirds/chickadee/internal/github"
	"github.com/mostlybirds/chickadee/internal/metrics"
)

var (
	yesterday = time.Date(2026, 12, 28, 9, 23, 0, 0, time.UTC)
	today     = yesterday.AddDate(0, 0, 1)
	client    = github.Client{API: "https://api.example.com"}
)

func fake(id string, points []metrics.Point, err error) Collector {
	return Collector{
		ID:       id,
		Title:    id + " title",
		Metrics:  []metrics.Metric{{ID: "count", Summary: metrics.Sum}},
		Settings: []string{"workflow", "branch"},
		Collect: func(context.Context, Request) ([]metrics.Point, error) {
			return points, err
		},
	}
}

func point(id string, value float64) metrics.Point {
	return metrics.Point{ID: id, Metric: "count", Time: yesterday, Value: &value}
}

func history(sections ...metrics.Section) metrics.Data {
	return metrics.Data{Schema: 1, Repo: "octocat/hello", UpdatedAt: yesterday, Sections: sections}
}

func TestParseSections(t *testing.T) {
	available := []Collector{fake("seeds", nil, nil), fake("nests", nil, nil)}

	choices, err := ParseSections("\n  nests workflow=ci.yml branch=a=b\r\n\nseeds\n", available)
	if err != nil {
		t.Fatal(err)
	}

	if len(choices) != 2 || choices[0].Collector.ID != "nests" || choices[1].Collector.ID != "seeds" {
		t.Fatalf("choices = %+v, want nests then seeds", choices)
	}
	if want := map[string]string{"workflow": "ci.yml", "branch": "a=b"}; !reflect.DeepEqual(choices[0].Settings, want) {
		t.Errorf("settings = %v, want %v", choices[0].Settings, want)
	}
}

func TestParseSectionsRejectsMistakes(t *testing.T) {
	for name, input := range map[string]string{
		"unknown section":  "seeds\nworms",
		"repeated section": "seeds\nseeds",
		"unknown setting":  "seeds color=red",
		"repeated setting": "seeds branch=a branch=b",
		"no value":         "seeds branch=",
		"no equals sign":   "seeds branch",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseSections(input, []Collector{fake("seeds", nil, nil)}); err == nil {
				t.Error("got no error")
			}
		})
	}
}

func TestRunTellsTheCollectorWhereItLeftOff(t *testing.T) {
	var got []Request
	collector := fake("seeds", nil, nil)
	collector.Collect = func(_ context.Context, request Request) ([]metrics.Point, error) {
		got = append(got, request)
		return []metrics.Point{point("a", 1)}, nil
	}
	settings := map[string]string{"branch": "main"}
	choices := []Choice{{Collector: collector, Settings: settings}}

	first, err := Run(t.Context(), client, history(), choices, yesterday)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Run(t.Context(), client, first, choices, today); err != nil {
		t.Fatal(err)
	}

	want := []Request{
		{GitHub: client, Repo: "octocat/hello", Settings: settings, Now: yesterday, Saved: map[string]bool{}},
		{GitHub: client, Repo: "octocat/hello", Settings: settings, Now: today, Since: yesterday, Saved: map[string]bool{"a": true}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("requests = %+v, want %+v", got, want)
	}
}

func TestRunStartsOverWhenSettingsChange(t *testing.T) {
	var since time.Time
	var collectErr error
	collector := fake("seeds", nil, nil)
	collector.Collect = func(_ context.Context, request Request) ([]metrics.Point, error) {
		since = request.Since
		return nil, collectErr
	}
	old := history(metrics.Section{
		ID: "seeds", Settings: map[string]string{"workflow": "old.yml"}, LastSuccess: &yesterday, Points: []metrics.Point{point("a", 1)},
	})
	changed := []Choice{{Collector: collector, Settings: map[string]string{"workflow": "new.yml"}}}

	collectErr = errors.New("the branch snapped")
	failed, _ := Run(t.Context(), client, old, changed, today)
	if !since.IsZero() || failed.Sections[0].LastSuccess != nil || len(failed.Sections[0].Points) != 1 {
		t.Errorf("since = %v, section = %+v, want a fresh start that keeps the point", since, failed.Sections[0])
	}

	since, collectErr = today, nil
	worked, err := Run(t.Context(), client, failed, changed, today)
	if err != nil {
		t.Fatal(err)
	}
	if !since.IsZero() {
		t.Errorf("since = %v after a failure, want a fresh start", since)
	}

	if _, err := Run(t.Context(), client, worked, changed, today.AddDate(0, 0, 1)); err != nil {
		t.Fatal(err)
	}
	if !since.Equal(today) {
		t.Errorf("since = %v with the same settings, want %v", since, today)
	}
}

func TestRunReplacesAPointFromARerun(t *testing.T) {
	old := history(metrics.Section{ID: "seeds", Points: []metrics.Point{point("a", 0), point("b", 1)}})

	data, err := Run(t.Context(), client, old, []Choice{{Collector: fake("seeds", []metrics.Point{point("a", 1)}, nil)}}, today)
	if err != nil {
		t.Fatal(err)
	}

	if want := []metrics.Point{point("a", 1), point("b", 1)}; !reflect.DeepEqual(data.Sections[0].Points, want) {
		t.Errorf("points = %+v, want %+v", data.Sections[0].Points, want)
	}
}

func TestRunKeepsWhatAFailedCollectorFound(t *testing.T) {
	old := history(
		metrics.Section{ID: "seeds", LastSuccess: &yesterday, Points: []metrics.Point{point("a", 1)}},
		metrics.Section{ID: "nests", LastSuccess: &yesterday, OutOfDate: true},
	)
	broken := errors.New("the branch snapped")

	data, err := Run(t.Context(), client, old, []Choice{
		{Collector: fake("seeds", []metrics.Point{point("b", 2)}, broken)},
		{Collector: fake("nests", []metrics.Point{point("c", 3)}, nil)},
	}, today)

	if !errors.Is(err, broken) {
		t.Errorf("error = %v, want %v", err, broken)
	}
	seeds, nests := data.Sections[0], data.Sections[1]
	if want := []metrics.Point{point("a", 1), point("b", 2)}; !reflect.DeepEqual(seeds.Points, want) {
		t.Errorf("failed section has points %+v, want %+v", seeds.Points, want)
	}
	if !seeds.OutOfDate || !seeds.LastSuccess.Equal(yesterday) {
		t.Errorf("failed section: out of date = %v, last success = %v", seeds.OutOfDate, seeds.LastSuccess)
	}
	if want := []metrics.Point{point("c", 3)}; !reflect.DeepEqual(nests.Points, want) {
		t.Errorf("other section has points %+v, want %+v", nests.Points, want)
	}
	if nests.OutOfDate || !nests.LastSuccess.Equal(today) {
		t.Errorf("other section: out of date = %v, last success = %v", nests.OutOfDate, nests.LastSuccess)
	}
	if !data.UpdatedAt.Equal(today) {
		t.Errorf("updated at %v, want %v", data.UpdatedAt, today)
	}
}

func TestRunMarksASectionWithAnInvalidPoint(t *testing.T) {
	bad := point("bad", 1)
	bad.Metric = "worms"

	data, err := Run(t.Context(), client, history(), []Choice{{Collector: fake("seeds", []metrics.Point{bad, point("a", 1)}, nil)}}, today)

	if err == nil {
		t.Error("got no error")
	}
	if section := data.Sections[0]; !section.OutOfDate || section.LastSuccess != nil || len(section.Points) != 1 {
		t.Errorf("section = %+v, want one point, out of date and never successful", section)
	}
}

func TestRunKeepsTheHistoryOfATurnedOffSection(t *testing.T) {
	seeds := Choice{Collector: fake("seeds", []metrics.Point{point("a", 1)}, nil)}
	nests := Choice{Collector: fake("nests", nil, nil)}
	first, err := Run(t.Context(), client, history(), []Choice{seeds, nests}, yesterday)
	if err != nil {
		t.Fatal(err)
	}

	off, err := Run(t.Context(), client, first, []Choice{nests}, today)
	if err != nil {
		t.Fatal(err)
	}
	want := first.Sections[0]
	want.TurnedOff = true
	if len(off.Sections) != 2 || !reflect.DeepEqual(off.Sections[1], want) {
		t.Errorf("sections = %+v, want nests, then seeds turned off", off.Sections)
	}

	on, err := Run(t.Context(), client, off, []Choice{seeds, nests}, today)
	if err != nil {
		t.Fatal(err)
	}
	if len(on.Sections) != 2 || on.Sections[0].TurnedOff || len(on.Sections[0].Points) != 1 {
		t.Errorf("sections = %+v, want seeds back on with its point", on.Sections)
	}
}

func TestRunLeavesTimeForTheSectionsAfterASlowOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		slow := fake("seeds", nil, nil)
		slow.Collect = func(ctx context.Context, _ Request) ([]metrics.Point, error) {
			<-ctx.Done()
			return []metrics.Point{point("a", 1)}, ctx.Err()
		}
		next := fake("nests", nil, nil)
		next.Collect = func(ctx context.Context, _ Request) ([]metrics.Point, error) {
			return []metrics.Point{point("b", 1)}, ctx.Err()
		}
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Minute)
		defer cancel()

		data, err := Run(ctx, client, history(), []Choice{{Collector: slow}, {Collector: next}}, today)

		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want a timeout", err)
		}
		if seeds := data.Sections[0]; !seeds.OutOfDate || len(seeds.Points) != 1 {
			t.Errorf("slow section = %+v, want one point and out of date", seeds)
		}
		if nests := data.Sections[1]; nests.OutOfDate || len(nests.Points) != 1 {
			t.Errorf("next section = %+v, want one point and up to date", nests)
		}
	})
}
