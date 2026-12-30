// Package site writes the metrics page and its data.
package site

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/mostlybirds/chickadee/internal/metrics"
)

//go:embed assets
var assets embed.FS

// AppFolder is the page's folder when it shares the site with an app.
const AppFolder = "metrics"

// CheckApp makes sure the app in dir can share its site.
func CheckApp(dir string) error {
	home, err := os.Stat(filepath.Join(dir, "index.html"))
	if errors.Is(err, fs.ErrNotExist) || err == nil && !home.Mode().IsRegular() {
		return errors.New("the app has no index.html at its top level. Upload the folder that index.html is in")
	}
	if err != nil {
		return err
	}
	for _, name := range []string{AppFolder, AppFolder + ".html"} {
		_, err := os.Lstat(filepath.Join(dir, name))
		if err == nil {
			return fmt.Errorf("the app already has %q, which is where the metrics page goes. Rename it in the app", name)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

// Write puts the page and its data.json in dir, replacing older copies.
func Write(dir string, data metrics.Data) error {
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
	unfinished := filepath.Join(dir, "data.json.tmp")
	if err := os.WriteFile(unfinished, append(content, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(unfinished, filepath.Join(dir, "data.json"))
}
