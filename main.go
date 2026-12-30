// Command chickadee builds a metrics page for a GitHub repo.
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/mostlybirds/chickadee/internal/collect"
	"github.com/mostlybirds/chickadee/internal/collectors"
	"github.com/mostlybirds/chickadee/internal/github"
	"github.com/mostlybirds/chickadee/internal/metrics"
	"github.com/mostlybirds/chickadee/internal/oneoff"
	"github.com/mostlybirds/chickadee/internal/pages"
	"github.com/mostlybirds/chickadee/internal/site"
)

const usage = `usage:
  chickadee build --repo owner/name [--out dir] [--sections list] [--with-app] [--start-new-history]
  chickadee preview --repo owner/name [--out dir] [--sections list]
  chickadee check .metrics/name.json [more files]`

const previewSections = "build-health"

const collectTimeout = 10 * time.Minute

func main() {
	if err := run(os.Args[1:], collectors.All, os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "chickadee:", err)
		os.Exit(1)
	}
}

func run(args []string, available []collect.Collector, stdout, stderr io.Writer) error {
	if len(args) > 0 && args[0] == "check" {
		return check(args[1:], stdout)
	}
	if len(args) == 0 || args[0] != "build" && args[0] != "preview" {
		return errors.New(usage)
	}
	preview := args[0] == "preview"

	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(stderr)
	repo := flags.String("repo", "", "repo the page is about, as owner/name")
	out := flags.String("out", "_site", "folder to write the page to")
	defaultSections := ""
	if preview {
		defaultSections = previewSections
	}
	sections := flags.String("sections", defaultSections, "sections to show, one per line, each with its settings as name=value")
	startNew, withApp := false, false
	if !preview {
		flags.BoolVar(&startNew, "start-new-history", false, "start with an empty history instead of the one on the live page")
		flags.BoolVar(&withApp, "with-app", false, "put the page in /metrics, next to the app that is already in the out folder")
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q\n%s", flags.Arg(0), usage)
	}

	choices, err := collect.ParseSections(*sections, available)
	if err != nil {
		return err
	}

	dir, folder := *out, ""
	if withApp {
		if err := site.CheckApp(*out); err != nil {
			return err
		}
		folder = site.AppFolder
		dir = filepath.Join(*out, folder)
	}

	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), collectTimeout)
	defer cancel()

	client := github.Client{
		API:   cmp.Or(os.Getenv("GITHUB_API_URL"), "https://api.github.com"),
		Token: os.Getenv("GITHUB_TOKEN"),
		HTTP:  &http.Client{Timeout: time.Minute},
	}
	var history metrics.Data
	if preview {
		history, err = metrics.New(*repo)
	} else {
		history, err = pages.Client{GitHub: client}.History(ctx, *repo, folder, startNew)
	}
	if err != nil {
		return err
	}

	data, collectErr := collect.Run(ctx, client, history, choices, started)
	if err := site.Write(dir, data); err != nil {
		return errors.Join(collectErr, err)
	}
	_, err = fmt.Fprintf(stdout, "Wrote the page for %s to %s\n", data.Repo, dir)
	return errors.Join(collectErr, err)
}

func check(paths []string, stdout io.Writer) error {
	if len(paths) == 0 {
		return fmt.Errorf("name the file to check\n%s", usage)
	}
	var errs []error
	for _, path := range paths {
		path = filepath.ToSlash(filepath.Clean(path))
		file, err := oneoff.Read(path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		value := "unknown"
		if file.Value != nil {
			value = strconv.FormatFloat(*file.Value, 'f', -1, 64)
		}
		if _, err := fmt.Fprintf(stdout, "%s is ready. %q is %s, and its unit is %q.\n", path, file.Title, value, file.Unit); err != nil {
			return err
		}
	}
	return errors.Join(errs...)
}
