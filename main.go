// Command chickadee builds a metrics page for a GitHub repo.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/joncripe/chickadee/internal/site"
)

const usage = "usage: chickadee build --repo owner/name [--out dir]"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "chickadee:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] != "build" {
		return errors.New(usage)
	}

	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	flags.SetOutput(stderr)
	repo := flags.String("repo", "", "repo the page is about, as owner/name")
	out := flags.String("out", "_site", "folder to write the page to")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q\n%s", flags.Arg(0), usage)
	}

	data, err := site.NewData(*repo, time.Now())
	if err != nil {
		return err
	}
	if err := site.Write(*out, data); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "Wrote the page for %s to %s\n", data.Repo, *out)
	return err
}
