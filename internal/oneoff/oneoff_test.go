package oneoff

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const path = ".metrics/bundle-size.json"

func write(t *testing.T, content string) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.Mkdir(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRead(t *testing.T) {
	want := File{Title: "Bundle size", Description: "What the site loads.", Unit: "bytes", Date: time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC), Value: new(142000.0)}
	unknown := want
	unknown.Value = nil

	for name, test := range map[string]struct {
		content string
		want    File
	}{
		"number":          {example, want},
		"unknown":         {strings.Replace(example, "142000", "null", 1), unknown},
		"byte order mark": {"\uFEFF" + example, want},
	} {
		t.Run(name, func(t *testing.T) {
			write(t, test.content)
			got, err := Read(path)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestReadSaysHowToFixAFile(t *testing.T) {
	change := func(from, to string) string { return strings.Replace(example, from, to, 1) }
	for name, test := range map[string]struct{ content, want string }{
		"empty":            {"", "isn't a JSON object"},
		"empty value":      {change("142000", ""), "Look for an empty value"},
		"list":             {"[" + example + "]", "isn't a JSON object"},
		"null":             {"null", "isn't a JSON object"},
		"two objects":      {example + example, "isn't a JSON object"},
		"no value":         {change(`, "value": 142000`, ""), `"value" is missing`},
		"value in quotes":  {change("142000", `"142000"`), "without quotes"},
		"value too big":    {change("142000", "1e999"), "must be a number"},
		"no unit":          {change(`"unit": "bytes", `, ""), `"unit" is missing`},
		"blank title":      {change("Bundle size", " "), `"title" must be text`},
		"null title":       {change(`"Bundle size"`, "null"), `"title" must be text`},
		"title is a list":  {change(`"Bundle size"`, "[]"), `"title" must be text`},
		"long unit":        {change("bytes", strings.Repeat("é", 21)), "21 characters. Shorten it to 20"},
		"no date":          {change(`"date": "2026-12-29", `, ""), `"date" is missing`},
		"other date":       {change("2026-12-29", "12/29/2026"), "must look like"},
		"future date":      {change("2026-12-29", "9999-01-01"), "date -u +%F"},
		"UTF-16":           {"\xff\xfe{\x00}\x00", "Save it as UTF-8"},
		"wrong field":      {change(`"value"`, `"vlaue"`), `"vlaue" isn't a field`},
		"field in capital": {change(`"unit"`, `"Unit"`), `"Unit" isn't a field`},
		"huge":             {example + strings.Repeat(" ", maxBytes), "over 10000 bytes"},
	} {
		t.Run(name, func(t *testing.T) {
			write(t, test.content)
			if _, err := Read(path); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("error = %v, want one with %q", err, test.want)
			}
		})
	}
}

func TestReadListsEveryProblem(t *testing.T) {
	write(t, `{"titel": "Bundle size", "value": "a"}`)
	_, err := Read(path)
	for _, want := range []string{`"title"`, `"description"`, `"unit"`, `"date"`, `"value"`, `"titel"`} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want one with %s", err, want)
		}
	}
}

func TestReadExplainsAMissingFile(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := Read(path); err == nil || !strings.Contains(err.Error(), "Run the script") {
		t.Errorf("error = %v, want one that says to run the script", err)
	}
}

func TestReadRejectsOtherPaths(t *testing.T) {
	for _, path := range []string{"", ".metrics/", "bundle-size.json", ".metrics/../secret.json", ".metrics/a/b.json", ".metrics/Size.json", ".metrics/size.txt", "/.metrics/size.json"} {
		if _, err := Read(path); err == nil || !strings.Contains(err.Error(), "must look like") {
			t.Errorf("Read(%q) error = %v, want one that shows a good path", path, err)
		}
	}
}
