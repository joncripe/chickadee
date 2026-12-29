// Package oneoff reads the files that a project's own scripts write.
package oneoff

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Folder starts the path of every file.
const Folder = ".metrics/"

const (
	maxBytes = 10_000

	example = `{"title": "Bundle size", "description": "What the site loads.", "unit": "bytes", "date": "2026-12-29", "value": 142000}`
)

var (
	filePath = regexp.MustCompile(`^\.metrics/[a-z0-9]+(-[a-z0-9]+)*\.json$`)

	// Longest allowed text
	texts = map[string]int{"title": 60, "description": 200, "unit": 20, "date": 10}
)

// File is one number and what it means.
type File struct {
	Title       string
	Description string
	Unit        string
	Date        time.Time
	Value       *float64
}

// Name returns the file's name without its folder and extension.
func Name(path string) string {
	return strings.TrimSuffix(strings.TrimPrefix(path, Folder), ".json")
}

// CheckPath reports a path that Chickadee can't use.
func CheckPath(path string) error {
	if !filePath.MatchString(path) {
		return fmt.Errorf("%q must look like .metrics/bundle-size.json, with only lowercase letters, numbers and dashes in the name", path)
	}
	return nil
}

// Read reads and checks a file, relative to the current folder.
func Read(path string) (File, error) {
	if err := CheckPath(path); err != nil {
		return File{}, err
	}
	content, err := readFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return File{}, fmt.Errorf("there is no %s here. Run the script that writes it from the repo's top folder. In a workflow, check that the script's job passed and uploaded .metrics/ as chickadee-metrics", path)
	}
	if err != nil {
		return File{}, err
	}
	file, err := parse(content)
	if err != nil {
		return File{}, fmt.Errorf("%s has a problem:\n%w", path, err)
	}
	return file, nil
}

func readFile(path string) ([]byte, error) {
	file, err := os.OpenInRoot(".", path)
	if err != nil {
		return nil, err
	}
	defer file.Close() //nolint:errcheck
	content, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(content) > maxBytes {
		return nil, fmt.Errorf("%s is over %d bytes. Write only today's number to it, like this: %s", path, maxBytes, example)
	}
	return content, nil
}

func parse(content []byte) (File, error) {
	if bytes.HasPrefix(content, []byte("\xff\xfe")) || bytes.HasPrefix(content, []byte("\xfe\xff")) {
		return File{}, errors.New("it's saved as UTF-16. Save it as UTF-8")
	}
	content = bytes.TrimPrefix(content, []byte("\uFEFF"))
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(content, &fields); err != nil || fields == nil {
		return File{}, fmt.Errorf("it isn't a JSON object. Look for an empty value, a missing comma or a missing quote. It should look like this: %s", example)
	}

	var errs []error
	text := func(name string) string {
		raw, ok := fields[name]
		delete(fields, name)
		if !ok {
			errs = append(errs, fmt.Errorf("%q is missing. Add it", name))
			return ""
		}
		var value *string
		if err := json.Unmarshal(raw, &value); err != nil || value == nil || strings.TrimSpace(*value) == "" {
			errs = append(errs, fmt.Errorf("%q must be text in double quotes, and not empty", name))
			return ""
		}
		if length := utf8.RuneCountInString(*value); length > texts[name] {
			errs = append(errs, fmt.Errorf("%q has %d characters. Shorten it to %d or fewer", name, length, texts[name]))
		}
		return strings.TrimSpace(*value)
	}
	file := File{Title: text("title"), Description: text("description"), Unit: text("unit")}
	if date := text("date"); date != "" {
		var err error
		if file.Date, err = time.Parse(time.DateOnly, date); err != nil {
			errs = append(errs, fmt.Errorf(`"date" is %q, but must look like "2026-12-29"`, date))
		} else if file.Date.After(time.Now()) {
			errs = append(errs, fmt.Errorf(`"date" is %q, which hasn't started yet in UTC. Use the UTC date, such as from "date -u +%%F"`, date))
		}
	}

	raw, ok := fields["value"]
	delete(fields, "value")
	if !ok {
		errs = append(errs, errors.New(`"value" is missing. Add today's number, or null if it isn't known`))
	} else if err := json.Unmarshal(raw, &file.Value); err != nil {
		errs = append(errs, errors.New(`"value" must be a number without quotes, such as 142000, or null if it isn't known`))
	}

	for _, name := range slices.Sorted(maps.Keys(fields)) {
		errs = append(errs, fmt.Errorf(`%q isn't a field. Remove it, or rename it to "title", "description", "unit", "date" or "value"`, name))
	}
	if len(errs) > 0 {
		errs = append(errs, fmt.Errorf("a good file looks like this: %s", example))
	}
	return file, errors.Join(errs...)
}
