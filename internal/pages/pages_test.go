package pages

import (
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/mostlybirds/chickadee/internal/github"
)

const (
	saved     = `{"schema": 1, "repo": "octocat/hello", "sections": [{"id": "seeds"}]}`
	ownPage   = `<html><head><meta name="generator" content="Chickadee" /></head></html>`
	otherPage = `<html><head><title>My blog</title></head></html>`
)

func serve(t *testing.T, buildType string, files map[string]string) Client {
	t.Helper()
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	mux.HandleFunc("GET /api/repos/octocat/hello/pages", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("the API request has no token")
		}
		if buildType == "" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprintf(w, `{"html_url": "%s/elsewhere/", "build_type": %q}`, server.URL, buildType)
	})
	mux.HandleFunc("GET /api/repos/octocat/old-name", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api/repositories/1", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /api/repositories/1", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"full_name": "octocat/hello"}`)
	})
	mux.HandleFunc("GET /api/repos/octocat/other", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"full_name": "octocat/other"}`)
	})
	mux.HandleFunc("GET /elsewhere/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("the token was sent to the Pages site")
		}
		content, ok := files[strings.TrimPrefix(r.URL.Path, "/elsewhere/")]
		switch {
		case !ok:
			http.NotFound(w, r)
		case content == "broken":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			_, _ = fmt.Fprint(w, content)
		}
	})
	return Client{GitHub: github.Client{API: server.URL + "/api", Token: "secret", HTTP: server.Client()}}
}

func TestHistory(t *testing.T) {
	tests := map[string]struct {
		buildType string
		folder    string
		files     map[string]string
		startNew  bool
		sections  int
		wantErr   string
	}{
		"saved history":                 {files: map[string]string{"": ownPage, "data.json": saved}, sections: 1},
		"first page, before the marker": {files: map[string]string{"": otherPage, "data.json": `{"schema": 1, "repo": "octocat/hello"}`}},
		"different case":                {files: map[string]string{"data.json": strings.Replace(saved, "octocat", "Octocat", 1)}, sections: 1},
		"nothing published":             {wantErr: "no history"},
		"history missing":               {files: map[string]string{"": ownPage}, wantErr: "no history"},
		"history unreadable":            {files: map[string]string{"": ownPage, "data.json": "{"}, wantErr: "can't be read"},
		"history from another repo":     {files: map[string]string{"": ownPage, "data.json": strings.Replace(saved, "octocat", "someone", 1)}, wantErr: "belongs to someone/hello"},
		"history from before a rename":  {files: map[string]string{"data.json": strings.Replace(saved, "hello", "old-name", 1)}, sections: 1},
		"history from a sibling repo":   {files: map[string]string{"data.json": strings.Replace(saved, "hello", "other", 1)}, wantErr: "belongs to octocat/other"},
		"history fails to load":         {files: map[string]string{"": ownPage, "data.json": "broken"}, wantErr: "503"},
		"site from another tool":        {files: map[string]string{"": otherPage}, wantErr: "wasn't made by Chickadee"},
		"another tool with a data.json": {files: map[string]string{"": otherPage, "data.json": `[1]`}, wantErr: "wasn't made by Chickadee"},
		"site from a branch":            {buildType: "legacy", files: map[string]string{"data.json": saved}, wantErr: "from a branch"},
		"Pages is off":                  {buildType: "off", wantErr: "no Pages site"},

		"new, nothing published":              {startNew: true},
		"new, saved history":                  {startNew: true, files: map[string]string{"": ownPage, "data.json": saved}},
		"new, history unreadable":             {startNew: true, files: map[string]string{"": ownPage, "data.json": "{"}},
		"new, history from another repo":      {startNew: true, files: map[string]string{"": ownPage, "data.json": strings.Replace(saved, "octocat", "someone", 1)}},
		"new, history fails to load":          {startNew: true, files: map[string]string{"": ownPage, "data.json": "broken"}, wantErr: "503"},
		"new, home page fails to load":        {startNew: true, files: map[string]string{"": "broken"}, wantErr: "503"},
		"new, site from another tool":         {startNew: true, files: map[string]string{"": otherPage}, wantErr: "wasn't made by Chickadee"},
		"with an app, saved history":          {folder: "metrics", files: map[string]string{"": otherPage, "metrics/": ownPage, "metrics/data.json": saved}, sections: 1},
		"with an app, before the move":        {folder: "metrics", files: map[string]string{"": ownPage, "data.json": saved}, sections: 1},
		"with an app, only the app":           {folder: "metrics", files: map[string]string{"": otherPage}, wantErr: "no history"},
		"with an app, its own data.json":      {folder: "metrics", files: map[string]string{"": otherPage, "data.json": `[1]`}, wantErr: "no history"},
		"with an app, unreadable":             {folder: "metrics", files: map[string]string{"metrics/": ownPage, "metrics/data.json": "{", "data.json": saved}, wantErr: "can't be read"},
		"with an app, unreadable before move": {folder: "metrics", files: map[string]string{"": ownPage, "data.json": "{"}, wantErr: "can't be read"},
		"with an app, fails to load":          {folder: "metrics", files: map[string]string{"metrics/data.json": "broken", "data.json": saved}, wantErr: "503"},
		"with an app, its old metrics page":   {folder: "metrics", files: map[string]string{"": otherPage, "metrics/": otherPage}, wantErr: "no history"},
		"with an app, new over its old page":  {folder: "metrics", startNew: true, files: map[string]string{"": otherPage, "metrics/": otherPage}},
		"with an app, new":                    {folder: "metrics", startNew: true, files: map[string]string{"": otherPage}},
		"with an app, setting turned off":     {files: map[string]string{"": otherPage, "metrics/": ownPage, "metrics/data.json": saved}, wantErr: "wasn't made by Chickadee"},

		"new, site from a branch": {startNew: true, buildType: "legacy", wantErr: "from a branch"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			switch test.buildType {
			case "":
				test.buildType = "workflow"
			case "off":
				test.buildType = ""
			}

			data, err := serve(t, test.buildType, test.files).History(t.Context(), "octocat/hello", test.folder, test.startNew)

			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("error = %v, want one with %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if data.Repo != "octocat/hello" || len(data.Sections) != test.sections {
				t.Errorf("got %+v, want %d sections for octocat/hello", data, test.sections)
			}
		})
	}
}

func TestPublishedPageHasTheMarker(t *testing.T) {
	page, err := fs.ReadFile(os.DirFS("../site/assets"), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), marker) {
		t.Errorf("index.html doesn't contain %s", marker)
	}
}
