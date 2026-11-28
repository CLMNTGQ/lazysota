package feeds

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestDiscoverFromWebsiteAndDirectFeed(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><link type="application/rss+xml" rel="alternate" href="/posts/rss/"></head></html>`)
	})
	mux.HandleFunc("/posts/rss/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<rss version="2.0"><channel><title>Dev Notes</title>
		<item><title>A new release</title><link>https://example.com/release</link></item>
		</channel></rss>`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	for _, address := range []string{server.URL + "/?reading=1#posts", server.URL + "/posts/rss/"} {
		preview, err := Discover(context.Background(), address)
		if err != nil || preview.Source.Name != "Dev Notes" || preview.Source.URL != server.URL+"/posts/rss/" ||
			len(preview.Titles) != 1 || preview.Titles[0] != "A new release" {
			t.Fatalf("bad preview from %s: %+v, %v", address, preview, err)
		}
	}
}

func TestSourcePreferencesPreserveProfileCacheIdentity(t *testing.T) {
	builtIn := Source{"News", News, "https://example.com/news"}
	custom := Source{"Blog", Technology, "https://example.com/blog"}
	base := Profile{Name: "Test", Sources: []Source{builtIn}}
	updated := base.WithSourcePreferences(map[string]SourcePreference{
		builtIn.URL: {Source: builtIn, Paused: true},
		custom.URL:  {Source: custom},
	})
	a, err1 := CachePath(base)
	b, err2 := CachePath(updated)
	if err1 != nil || err2 != nil || a != b {
		t.Fatalf("source changes must preserve cache identity: %s %s %v %v", a, b, err1, err2)
	}
	if sources := updated.sources(); len(sources) != 1 || sources[0] != custom {
		t.Fatalf("paused feed should be excluded, got %+v", sources)
	}
}

func TestRefreshRecordsFailureWithoutDiscardingItems(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	source := Source{"News", News, server.URL}
	profile := Profile{Name: "Test", Sources: []Source{source}}
	old := Snapshot{BySource: map[string][]Item{source.URL: {{Title: "Cached article", URL: "https://example.com/a"}}}}
	path := filepath.Join(t.TempDir(), "snapshot.json")
	result := Refresh(context.Background(), profile, old, path)
	saved, err := LoadCache(path)
	if result.Failed != 1 || err != nil || result.CacheError != nil ||
		saved.Failures[source.URL] != "News: HTTP 503" || len(saved.BySource[source.URL]) != 1 {
		t.Fatalf("refresh should persist the error and keep cached items: %+v / %v", result, err)
	}
}
