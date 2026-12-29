// Package github reads the GitHub API.
package github

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// ErrNotFound means there is nothing at the address.
var ErrNotFound = errors.New("not found")

// Client reads the GitHub API.
type Client struct {
	API   string
	Token string
	HTTP  *http.Client
}

// Get decodes the answer to a request into result.
func (c Client) Get(ctx context.Context, path string, result any) error {
	body, err := c.Open(ctx, path)
	if err != nil {
		return err
	}
	defer body.Close() //nolint:errcheck
	return json.NewDecoder(body).Decode(result)
}

// Open returns the raw answer to a request, for the caller to close.
func (c Client) Open(ctx context.Context, path string) (io.ReadCloser, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.API+path, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	if c.Token != "" {
		request.Header.Set("Authorization", "Bearer "+c.Token)
	}

	response, err := c.HTTP.Do(request)
	var failed *url.Error
	if errors.As(err, &failed) {
		return nil, fmt.Errorf("%s: %w", request.URL.Redacted(), failed.Err)
	}
	if err != nil {
		return nil, err
	}
	if response.StatusCode == http.StatusOK {
		return response.Body, nil
	}
	defer response.Body.Close() //nolint:errcheck
	if response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone {
		return nil, ErrNotFound
	}

	var problem struct {
		Message string `json:"message"`
	}
	_ = json.NewDecoder(response.Body).Decode(&problem)
	return nil, fmt.Errorf("%s returned %s: %s", request.URL.Redacted(), response.Status, cmp.Or(problem.Message, "no reason given"))
}
