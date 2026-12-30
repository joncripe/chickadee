// Package pages reads live pages.
package pages

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/mostlybirds/chickadee/internal/github"
	"github.com/mostlybirds/chickadee/internal/metrics"
)

const marker = `<meta name="generator" content="Chickadee"`

const startNewHint = `To start over with an empty history, run the workflow by hand with "Start new history" ticked`

const shareGuide = "https://github.com/mostlybirds/chickadee/blob/main/docs/share-with-an-app.md"

// Client reads live pages.
type Client struct {
	GitHub github.Client
}

// History loads the history saved in a folder of the site.
func (c Client) History(ctx context.Context, repo, folder string, startNew bool) (metrics.Data, error) {
	empty, err := metrics.New(repo)
	if err != nil {
		return metrics.Data{}, err
	}
	root, err := c.address(ctx, repo)
	if err != nil {
		return metrics.Data{}, err
	}

	address := root.JoinPath("/", folder, "/")
	content, err := c.read(ctx, address, "data.json")
	if errors.Is(err, github.ErrNotFound) && folder != "" {
		content, err = c.beforeMove(ctx, root)
		if err == nil {
			address = root
		}
	}
	if err != nil && !errors.Is(err, github.ErrNotFound) {
		return metrics.Data{}, err
	}
	missing := err != nil
	data, parseErr := metrics.Parse(content)
	if folder == "" && (missing || parseErr != nil) {
		if err := c.checkOwnSite(ctx, address); err != nil {
			return metrics.Data{}, err
		}
	}

	switch {
	case startNew:
		return empty, nil
	case missing:
		return metrics.Data{}, fmt.Errorf("there is no history at %s. %s", address, startNewHint)
	case parseErr != nil:
		return metrics.Data{}, fmt.Errorf("the history at %s can't be read: %w. %s", address, parseErr, startNewHint)
	}

	if !strings.EqualFold(data.Repo, repo) {
		renamed, err := c.renamed(ctx, data.Repo, repo)
		if err != nil {
			return metrics.Data{}, err
		}
		if !renamed {
			return metrics.Data{}, fmt.Errorf("the history at %s belongs to %s, not %s. %s", address, data.Repo, repo, startNewHint)
		}
	}
	data.Repo = repo
	return data, nil
}

// See docs/adr/0006-share-the-site-with-an-app.md
func (c Client) beforeMove(ctx context.Context, root *url.URL) ([]byte, error) {
	content, err := c.read(ctx, root, "data.json")
	if err != nil {
		return nil, err
	}
	if _, err := metrics.Parse(content); err == nil {
		return content, nil
	}
	home, err := c.read(ctx, root, "")
	if err != nil {
		return nil, err
	}
	if !bytes.Contains(home, []byte(marker)) {
		return nil, github.ErrNotFound
	}
	return content, nil
}

func (c Client) renamed(ctx context.Context, from, to string) (bool, error) {
	if _, err := metrics.New(from); err != nil {
		return false, nil
	}
	var found struct {
		Name string `json:"full_name"`
	}
	err := c.GitHub.Get(ctx, "/repos/"+from, &found)
	if errors.Is(err, github.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("looking up %s: %w", from, err)
	}
	return strings.EqualFold(found.Name, to), nil
}

func (c Client) address(ctx context.Context, repo string) (*url.URL, error) {
	var site struct {
		Address   string `json:"html_url"`
		BuildType string `json:"build_type"`
	}
	err := c.GitHub.Get(ctx, "/repos/"+repo+"/pages", &site)
	if errors.Is(err, github.ErrNotFound) {
		return nil, fmt.Errorf("GitHub shows no Pages site for %s. In Settings > Pages, set Source to GitHub Actions", repo)
	}
	if err != nil {
		return nil, fmt.Errorf("looking up the Pages site: %w", err)
	}
	if site.BuildType != "workflow" {
		return nil, fmt.Errorf("%s publishes its Pages site from a branch, and Chickadee would replace it. If you don't need that site, set Source to GitHub Actions in Settings > Pages", repo)
	}
	address, err := url.Parse(site.Address)
	if err != nil || address.Host == "" {
		return nil, fmt.Errorf("GitHub gave %q as the Pages address", site.Address)
	}
	return address, nil
}

func (c Client) checkOwnSite(ctx context.Context, address *url.URL) error {
	content, err := c.read(ctx, address, "")
	if errors.Is(err, github.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if !bytes.Contains(content, []byte(marker)) {
		return fmt.Errorf("the site at %s wasn't made by Chickadee, which would replace it. To keep both, see %s. If you don't need that site, remove it first", address, shareGuide)
	}
	return nil
}

// See docs/adr/0002-live-page-is-the-history.md
func (c Client) read(ctx context.Context, address *url.URL, name string) ([]byte, error) {
	file := address.JoinPath("/")
	if name != "" {
		file = file.JoinPath(name)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, file.String(), nil)
	if err != nil {
		return nil, err
	}
	return c.do(request)
}

func (c Client) do(request *http.Request) ([]byte, error) {
	response, err := c.GitHub.HTTP.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close() //nolint:errcheck
	if response.StatusCode == http.StatusNotFound {
		return nil, github.ErrNotFound
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned %s", request.URL.Redacted(), response.Status)
	}
	return io.ReadAll(response.Body)
}
