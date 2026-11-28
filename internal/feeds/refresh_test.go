package feeds

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestRefreshKeepsCachedItemsWhenAFeedFails(t *testing.T) {
	var newsDown, newsEmpty atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		switch r.URL.Path {
		case "/rss":
			if newsDown.Load() {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			if newsEmpty.Load() {
				fmt.Fprint(w, `<rss version="2.0"><channel><title>News</title></channel></rss>`)
				return
			}
			fmt.Fprint(w, `<rss version="2.0"><channel><title>News</title><item>
				<title>A new model</title>
				<link>https://example.com/model?utm_source=rss</link>
				<description><![CDATA[<p>Reported result.</p><script>Hidden script</script>]]></description>
				<pubDate>Sun, 01 Feb 2026 13:00:00 GMT</pubDate>
			</item></channel></rss>`)
		case "/atom":
			fmt.Fprint(w, `<feed xmlns="http://www.w3.org/2005/Atom"><title>Technology</title><entry>
				<title>A technical update</title><id>update-1</id>
				<link href="https://example.com/model"/>
				<summary>Engineering notes.</summary><updated>2026-02-01T12:00:00Z</updated>
			</entry></feed>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	profile := Profile{Name: "Test", Sources: []Source{
		{"News", News, server.URL + "/rss"},
		{"Technology", Technology, server.URL + "/atom"},
	}}
	cachePath := filepath.Join(t.TempDir(), "snapshot.json")
	initial := Refresh(context.Background(), profile, Snapshot{}, cachePath)
	if initial.Failed != 0 || initial.CacheError != nil {
		t.Fatalf("initial refresh failed: %+v", initial)
	}
	briefing := initial.Snapshot.Entries(profile, "")
	if len(briefing) != 1 || briefing[0].Excerpt != "Reported result." {
		t.Fatalf("expected one sanitized, deduplicated briefing entry, got %+v", briefing)
	}
	tech := initial.Snapshot.Entries(profile, Technology)
	if len(tech) != 1 || tech[0].Excerpt != "Engineering notes." {
		t.Fatalf("expected the Atom item in Technology, got %+v", tech)
	}

	cache, err := LoadCache(cachePath)
	if err != nil || cache.LastSync.IsZero() {
		t.Fatalf("initial cache load failed: %+v, %v", cache, err)
	}
	newsDown.Store(true)
	partial := Refresh(context.Background(), profile, cache, cachePath)
	if partial.Failed != 1 || partial.CacheError != nil {
		t.Fatalf("expected a partial refresh, got %+v", partial)
	}
	reloaded, err := LoadCache(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	news := reloaded.Entries(profile, News)
	if len(news) != 1 || news[0].Title != "A new model" {
		t.Fatalf("cached news were lost after a partial refresh: %+v", news)
	}

	newsDown.Store(false)
	newsEmpty.Store(true)
	empty := Refresh(context.Background(), profile, reloaded, cachePath)
	if empty.Failed != 0 || empty.CacheError != nil || len(empty.Snapshot.Entries(profile, News)) != 1 {
		t.Fatalf("expected a successful refresh that retains earlier items, got %+v", empty)
	}
}
