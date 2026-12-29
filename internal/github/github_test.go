package github

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, handler http.HandlerFunc) Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return Client{API: server.URL, HTTP: server.Client()}
}

func TestOpenReturnsTheRawAnswer(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/log" {
			http.Redirect(w, r, "/storage", http.StatusFound)
			return
		}
		_, _ = io.WriteString(w, "two\nlines")
	})

	body, err := client.Open(t.Context(), "/log")
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close() //nolint:errcheck
	content, err := io.ReadAll(body)
	if err != nil || string(content) != "two\nlines" {
		t.Errorf("got %q and error %v", content, err)
	}
}

func TestOpenSaysWhenNothingIsThere(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusGone} {
		client := serve(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) })
		if _, err := client.Open(t.Context(), "/log"); !errors.Is(err, ErrNotFound) {
			t.Errorf("status %d gave error %v, want %v", status, err, ErrNotFound)
		}
	}
}

func TestOpenErrorsHideTheSignedAddress(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://127.0.0.1:0/storage?sig=secret", http.StatusFound)
	})

	_, err := client.Open(t.Context(), "/log")
	if err == nil || strings.Contains(err.Error(), "secret") || !strings.Contains(err.Error(), client.API+"/log") {
		t.Errorf("error = %v, want one about /log without the signature", err)
	}
}
