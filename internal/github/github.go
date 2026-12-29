// Package github reads the GitHub API.
package github

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.API+path, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	if c.Token != "" {
		request.Header.Set("Authorization", "Bearer "+c.Token)
	}

	response, err := c.HTTP.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close() //nolint:errcheck
	switch response.StatusCode {
	case http.StatusOK:
		return json.NewDecoder(response.Body).Decode(result)
	case http.StatusNotFound:
		return ErrNotFound
	}

	var problem struct {
		Message string `json:"message"`
	}
	_ = json.NewDecoder(response.Body).Decode(&problem)
	return fmt.Errorf("%s returned %s: %s", request.URL.Redacted(), response.Status, cmp.Or(problem.Message, "no reason given"))
}
