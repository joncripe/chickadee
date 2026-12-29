// Package site writes the metrics page and its data.
package site

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

const schema = 1

//go:embed assets
var assets embed.FS

var repoName = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)

// Data is the content of data.json, which the page reads.
type Data struct {
	Schema    int       `json:"schema"`
	Repo      string    `json:"repo"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// NewData returns the data for a repo, given as owner/name.
func NewData(repo string, now time.Time) (Data, error) {
	if !repoName.MatchString(repo) {
		return Data{}, fmt.Errorf("repo %q must look like owner/name", repo)
	}
	return Data{Schema: schema, Repo: repo, UpdatedAt: now.UTC().Truncate(time.Second)}, nil
}

// Write puts the page and its data.json in dir, replacing older copies.
func Write(dir string, data Data) error {
	page, err := fs.Sub(assets, "assets")
	if err != nil {
		return err
	}
	files, err := fs.ReadDir(page, ".")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, file := range files {
		content, err := fs.ReadFile(page, file.Name())
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, file.Name()), content, 0o644); err != nil {
			return err
		}
	}

	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "data.json"), append(content, '\n'), 0o644)
}
