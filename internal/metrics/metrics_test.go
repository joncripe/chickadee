package metrics

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"
)

var day = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

func point(id string, days int, value float64) Point {
	return Point{ID: id, Metric: "time", Time: day.AddDate(0, 0, days), Value: &value}
}

func TestNewRejectsBadRepo(t *testing.T) {
	for _, repo := range []string{"", "hello", "octocat/", "/hello", "octocat/hello/world", "octocat/hel lo", "https://github.com/octocat/hello"} {
		if _, err := New(repo); err == nil {
			t.Errorf("New(%q) got no error", repo)
		}
	}
}

func TestDataSurvivesSavingAndReading(t *testing.T) {
	data, err := New("octocat/hello")
	if err != nil {
		t.Fatal(err)
	}
	unknown := point("b", 1, 0)
	unknown.Value = nil
	data.UpdatedAt = day
	data.Sections = []Section{{
		ID: "build", Title: "Build", Description: "How builds go",
		Metrics:     []Metric{{ID: "time", Title: "Run time", Unit: "seconds", Summary: Median}},
		LastSuccess: &day,
		OutOfDate:   true,
		TurnedOff:   true,
		Points:      []Point{{ID: "a", Metric: "time", Series: "CI", Time: day, Value: new(1.5), Label: "Run 1", Title: "Add a feeder", Link: "https://example.com"}, unknown},
	}}

	content, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(content)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, data) {
		t.Errorf("got %+v, want %+v", got, data)
	}
}

func TestParseRejectsOtherContent(t *testing.T) {
	for name, content := range map[string]string{
		"empty":        ``,
		"cut off":      `{"schema": 1, "repo": "octocat/he`,
		"HTML":         `<!doctype html>`,
		"no schema":    `{"repo": "octocat/hello"}`,
		"newer schema": `{"schema": 2, "repo": "octocat/hello"}`,
		"no repo":      `{"schema": 1}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(content)); err == nil {
				t.Error("got no error")
			}
		})
	}
}

func TestAddReplacesPointsWithTheSameID(t *testing.T) {
	section := Section{
		Metrics: []Metric{{ID: "time"}},
		Points:  []Point{point("a", 0, 1), point("b", 1, 2)},
	}

	if err := section.Add([]Point{point("c", -1, 3), point("a", 0, 9)}); err != nil {
		t.Fatal(err)
	}

	want := []Point{point("c", -1, 3), point("a", 0, 9), point("b", 1, 2)}
	if !reflect.DeepEqual(section.Points, want) {
		t.Errorf("points = %+v, want %+v", section.Points, want)
	}
}

func TestAddLeavesOutInvalidPoints(t *testing.T) {
	noTime := point("bad", 0, 1)
	noTime.Time = time.Time{}
	otherMetric := point("bad", 0, 1)
	otherMetric.Metric = "seeds"

	for name, bad := range map[string]Point{
		"no ID":          point("", 0, 1),
		"no time":        noTime,
		"unknown metric": otherMetric,
		"not a number":   point("bad", 0, math.NaN()),
		"infinite":       point("bad", 0, math.Inf(1)),
	} {
		t.Run(name, func(t *testing.T) {
			section := Section{Metrics: []Metric{{ID: "time"}}}
			if err := section.Add([]Point{bad, point("good", 0, 1)}); err == nil {
				t.Error("got no error")
			}
			if want := []Point{point("good", 0, 1)}; !reflect.DeepEqual(section.Points, want) {
				t.Errorf("points = %+v, want %+v", section.Points, want)
			}
		})
	}
}
