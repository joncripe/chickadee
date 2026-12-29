// Package metrics defines the history.
package metrics

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"time"
)

const schema = 1

var repoName = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)

// Data is data.json's content.
type Data struct {
	Schema    int       `json:"schema"`
	Repo      string    `json:"repo"`
	UpdatedAt time.Time `json:"updatedAt"`
	Sections  []Section `json:"sections"`
}

// Section holds one collector's points.
type Section struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Settings    map[string]string `json:"settings,omitempty"`
	Metrics     []Metric          `json:"metrics"`
	LastSuccess *time.Time        `json:"lastSuccess"`
	OutOfDate   bool              `json:"outOfDate"`
	TurnedOff   bool              `json:"turnedOff"`
	Points      []Point           `json:"points"`
}

// Metric is one tracked number.
type Metric struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Unit     string    `json:"unit"`
	Summary  Summary   `json:"summary"`
	AlsoShow []Summary `json:"alsoShow,omitempty"`
}

// Summary combines points.
type Summary string

// Ways to summarize a metric.
const (
	Median Summary = "median"
	Mean   Summary = "mean"
	Sum    Summary = "sum"
	Share  Summary = "share"
)

// Point is one measurement.
type Point struct {
	ID     string    `json:"id"`
	Metric string    `json:"metric"`
	Series string    `json:"series"`
	Time   time.Time `json:"time"`
	Value  *float64  `json:"value"`
	Label  string    `json:"label"`
	Title  string    `json:"title,omitempty"`
	Link   string    `json:"link"`
}

// New returns an empty history.
func New(repo string) (Data, error) {
	if !repoName.MatchString(repo) {
		return Data{}, fmt.Errorf("repo %q must look like owner/name", repo)
	}
	return Data{Schema: schema, Repo: repo, Sections: []Section{}}, nil
}

// Parse reads a data.json.
func Parse(content []byte) (Data, error) {
	var version struct {
		Schema int `json:"schema"`
	}
	if err := json.Unmarshal(content, &version); err != nil {
		return Data{}, err
	}
	if version.Schema != schema {
		return Data{}, fmt.Errorf("it has schema %d, but this version of Chickadee reads schema %d", version.Schema, schema)
	}

	var data Data
	if err := json.Unmarshal(content, &data); err != nil {
		return Data{}, err
	}
	if data.Repo == "" {
		return Data{}, errors.New("it doesn't name a repo")
	}
	return data, nil
}

// Add saves points by ID.
func (s *Section) Add(points []Point) error {
	byID := make(map[string]Point, len(s.Points)+len(points))
	for _, point := range s.Points {
		byID[point.ID] = point
	}
	var errs []error
	for _, point := range points {
		if err := s.check(point); err != nil {
			errs = append(errs, fmt.Errorf("point %q: %w", point.ID, err))
			continue
		}
		byID[point.ID] = point
	}

	s.Points = make([]Point, 0, len(byID))
	for _, point := range byID {
		s.Points = append(s.Points, point)
	}
	slices.SortFunc(s.Points, func(a, b Point) int {
		return cmp.Or(a.Time.Compare(b.Time), cmp.Compare(a.ID, b.ID))
	})
	return errors.Join(errs...)
}

func (s *Section) check(point Point) error {
	if point.ID == "" {
		return errors.New("it has no ID")
	}
	if !slices.ContainsFunc(s.Metrics, func(m Metric) bool { return m.ID == point.Metric }) {
		return fmt.Errorf("the section has no metric %q", point.Metric)
	}
	if year := point.Time.Year(); point.Time.IsZero() || year < 0 || year > 9999 {
		return errors.New("its time is missing or out of range")
	}
	if point.Value != nil && (math.IsNaN(*point.Value) || math.IsInf(*point.Value, 0)) {
		return errors.New("its value isn't a number")
	}
	return nil
}
