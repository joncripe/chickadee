// Package pages reads live pages.
package pages

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/joncripe/chickadee/internal/metrics"
)

const marker = `<meta name="generator" content="Chickadee"`

const startNewHint = `To start over with an empty history, run the workflow by hand with "Start new history" ticked`

var errNotFound = errors.New("not found")

// Client reads GitHub and Pages.
type Client struct {
	API   string
	Token string
	HTTP  *http.Client
}

// History loads the saved history.
func (c Client) History(ctx context.Context, repo string, startNew bool) (metrics.Data, error) {
	empty, err := metrics.New(repo)
	if err != nil {
		return metrics.Data{}, err
	}
	address, err := c.address(ctx, repo)
	if err != nil {
		return metrics.Data{}, err
	}

	content, err := c.read(ctx, address, "data.json")
	if err != nil && !errors.Is(err, errNotFound) {
		return metrics.Data{}, err
	}
	missing := err != nil
	data, parseErr := metrics.Parse(content)
	if missing || parseErr != nil {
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

func (c Client) renamed(ctx context.Context, from, to string) (bool, error) {
	if _, err := metrics.New(from); err != nil {
		return false, nil
	}
	content, err := c.api(ctx, "/repos/"+from)
	if errors.Is(err, errNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("looking up %s: %w", from, err)
	}
	var found struct {
		Name string `json:"full_name"`
	}
	if err := json.Unmarshal(content, &found); err != nil {
		return false, fmt.Errorf("looking up %s: %w", from, err)
	}
	return strings.EqualFold(found.Name, to), nil
}

func (c Client) address(ctx context.Context, repo string) (*url.URL, error) {
	content, err := c.api(ctx, "/repos/"+repo+"/pages")
	if errors.Is(err, errNotFound) {
		return nil, fmt.Errorf("GitHub shows no Pages site for %s. In Settings > Pages, set Source to GitHub Actions", repo)
	}
	if err != nil {
		return nil, fmt.Errorf("looking up the Pages site: %w", err)
	}

	var site struct {
		Address   string `json:"html_url"`
		BuildType string `json:"build_type"`
	}
	if err := json.Unmarshal(content, &site); err != nil {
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

func (c Client) api(ctx context.Context, path string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.API+path, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	if c.Token != "" {
		request.Header.Set("Authorization", "Bearer "+c.Token)
	}
	return c.do(request)
}

func (c Client) checkOwnSite(ctx context.Context, address *url.URL) error {
	content, err := c.read(ctx, address, "")
	if errors.Is(err, errNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if !bytes.Contains(content, []byte(marker)) {
		return fmt.Errorf("the site at %s wasn't made by Chickadee, which would replace it. Remove that site first if you don't need it", address)
	}
	return nil
}

// See docs/adr/0002-live-page-is-the-history.md
func (c Client) read(ctx context.Context, address *url.URL, name string) ([]byte, error) {
	file := address.JoinPath("/", name)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, file.String(), nil)
	if err != nil {
		return nil, err
	}
	return c.do(request)
}

func (c Client) do(request *http.Request) ([]byte, error) {
	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close() //nolint:errcheck
	if response.StatusCode == http.StatusNotFound {
		return nil, errNotFound
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned %s", request.URL.Redacted(), response.Status)
	}
	return io.ReadAll(response.Body)
}
