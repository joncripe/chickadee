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
	"time"

	"github.com/joncripe/chickadee/internal/collect"
	"github.com/joncripe/chickadee/internal/collectors"
	"github.com/joncripe/chickadee/internal/pages"
	"github.com/joncripe/chickadee/internal/site"
)

const usage = "usage: chickadee build --repo owner/name [--out dir] [--sections list] [--start-new-history]"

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
	if len(args) == 0 || args[0] != "build" {
		return errors.New(usage)
	}

	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	flags.SetOutput(stderr)
	repo := flags.String("repo", "", "repo the page is about, as owner/name")
	out := flags.String("out", "_site", "folder to write the page to")
	sections := flags.String("sections", "", "sections to show, one per line, each with its settings as name=value")
	startNew := flags.Bool("start-new-history", false, "start with an empty history instead of the one on the live page")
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

	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), collectTimeout)
	defer cancel()

	client := pages.Client{
		API:   cmp.Or(os.Getenv("GITHUB_API_URL"), "https://api.github.com"),
		Token: os.Getenv("GITHUB_TOKEN"),
		HTTP:  &http.Client{Timeout: time.Minute},
	}
	history, err := client.History(ctx, *repo, *startNew)
	if err != nil {
		return err
	}

	data, collectErr := collect.Run(ctx, history, choices, started)
	if err := site.Write(*out, data); err != nil {
		return errors.Join(collectErr, err)
	}
	_, err = fmt.Fprintf(stdout, "Wrote the page for %s to %s\n", data.Repo, *out)
	return errors.Join(collectErr, err)
}
