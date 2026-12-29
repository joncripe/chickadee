package collect

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mostlybirds/chickadee/internal/metrics"
)

const seedsFile = ".metrics/seeds.json"

func writeSeeds(t *testing.T, date time.Time, title, unit, value string) {
	t.Helper()
	if err := os.MkdirAll(".metrics", 0o755); err != nil {
		t.Fatal(err)
	}
	content := fmt.Sprintf(`{"title": %q, "description": "Seeds hidden so far.", "unit": %q, "date": %q, "value": %s}`, title, unit, date.Format(time.DateOnly), value)
	if err := os.WriteFile(seedsFile, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runSeeds(t *testing.T, old metrics.Data, now time.Time) (metrics.Section, metrics.Data, error) {
	t.Helper()
	choices, err := ParseSections(seedsFile, nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := Run(t.Context(), client, old, choices, now)
	return data.Sections[0], data, err
}

func seeds(now time.Time, value *float64) metrics.Point {
	return metrics.Point{ID: "value:" + now.Format(time.DateOnly), Metric: "value", Series: "seeds", Time: now, Value: value}
}

func TestOneOffKeepsOneNumberPerDay(t *testing.T) {
	t.Chdir(t.TempDir())
	writeSeeds(t, yesterday, "Seeds", "seeds", "5")
	_, data, err := runSeeds(t, history(), yesterday)
	if err != nil {
		t.Fatal(err)
	}
	writeSeeds(t, today, "Seeds", "seeds", "null")
	_, data, err = runSeeds(t, data, today)
	if err != nil {
		t.Fatal(err)
	}
	writeSeeds(t, today, "Hidden seeds", "seeds", "0")
	later := today.Add(time.Hour)
	_, data, err = runSeeds(t, data, later)
	if err != nil {
		t.Fatal(err)
	}
	section, _, err := runSeeds(t, data, later)
	if err != nil {
		t.Fatal(err)
	}

	want := metrics.Section{
		ID: seedsFile, Title: "Hidden seeds", Description: "Seeds hidden so far.", Settings: map[string]string{},
		Metrics:     []metrics.Metric{{ID: "value", Title: "Daily value", Unit: "seeds", Summary: metrics.Median}},
		LastSuccess: &later,
		Points:      []metrics.Point{seeds(yesterday, new(5.0)), seeds(later, new(0.0))},
	}
	if !reflect.DeepEqual(section, want) {
		t.Errorf("section = %+v, want %+v", section, want)
	}
}

func TestOneOffSavesAnUnknownNumber(t *testing.T) {
	t.Chdir(t.TempDir())
	writeSeeds(t, today, "Seeds", "seeds", "null")
	section, _, err := runSeeds(t, history(), today)
	if err != nil {
		t.Fatal(err)
	}
	if want := []metrics.Point{seeds(today, nil)}; !reflect.DeepEqual(section.Points, want) {
		t.Errorf("points = %+v, want %+v", section.Points, want)
	}
}

func TestOneOffKeepsTheDateOfAnOldFile(t *testing.T) {
	t.Chdir(t.TempDir())
	writeSeeds(t, yesterday, "Seeds", "seeds", "5")
	section, _, err := runSeeds(t, history(), today)
	if err != nil {
		t.Fatal(err)
	}
	noon := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	if want := []metrics.Point{seeds(noon, new(5.0))}; !reflect.DeepEqual(section.Points, want) {
		t.Errorf("points = %+v, want %+v", section.Points, want)
	}
}

func TestOneOffKeepsItsHistoryWithoutAFile(t *testing.T) {
	t.Chdir(t.TempDir())
	first, data, err := runSeeds(t, history(), yesterday)
	if err == nil || first.Title != seedsFile || first.Metrics == nil || !first.OutOfDate {
		t.Errorf("section = %+v, error = %v, want its path as the title, out of date", first, err)
	}
	writeSeeds(t, yesterday, "Seeds", "seeds", "5")
	saved, data, err := runSeeds(t, data, yesterday)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(seedsFile); err != nil {
		t.Fatal(err)
	}
	got, _, err := runSeeds(t, data, today)

	if err == nil || !strings.Contains(err.Error(), "there is no "+seedsFile) {
		t.Errorf("error = %v, want one about the missing file", err)
	}
	saved.OutOfDate = true
	if !reflect.DeepEqual(got, saved) {
		t.Errorf("section = %+v, want %+v", got, saved)
	}
}

func TestOneOffRefusesANewUnit(t *testing.T) {
	t.Chdir(t.TempDir())
	writeSeeds(t, yesterday, "Seeds", "seeds", "5000")
	saved, data, err := runSeeds(t, history(), yesterday)
	if err != nil {
		t.Fatal(err)
	}

	writeSeeds(t, today, "Seeds", "sacks", "5")
	got, _, err := runSeeds(t, data, today)

	if err == nil || !strings.Contains(err.Error(), "new file name") {
		t.Errorf("error = %v, want one that says to use a new file name", err)
	}
	saved.OutOfDate = true
	if !reflect.DeepEqual(got, saved) {
		t.Errorf("section = %+v, want %+v", got, saved)
	}
}

func TestParseSectionsRejectsBadOneOffs(t *testing.T) {
	for _, input := range []string{".metrics/../seeds.json", ".metrics/seeds.txt", seedsFile + "\n" + seedsFile, seedsFile + " color=red"} {
		if _, err := ParseSections(input, nil); err == nil {
			t.Errorf("ParseSections(%q) got no error", input)
		}
	}
}
