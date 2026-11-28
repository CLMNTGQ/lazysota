package feeds

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const atomPapers = `<feed xmlns="http://www.w3.org/2005/Atom" xmlns:arxiv="http://arxiv.org/schemas/atom">
	<title>arXiv Query</title><entry>
	<id>http://arxiv.org/abs/2611.00001v2</id>
	<link rel="alternate" href="https://arxiv.org/abs/2611.00001v2"/>
	<title>World-models for Planning</title><summary>The official abstract.</summary>
	<author><name>Ada Example</name></author><category term="cs.AI"/>
	<arxiv:doi>10.1234/example</arxiv:doi>
	<published>2026-11-21T00:00:00Z</published><updated>2026-11-25T00:00:00Z</updated>
	</entry></feed>`

const rssPapers = `<rss version="2.0"><channel><title>arXiv</title>
	<item><title>World models: early version</title><description>The first abstract.</description>
	<link>https://arxiv.org/abs/2611.00001v1</link><pubDate>Sat, 21 Nov 2026 00:00:00 GMT</pubDate></item>
	<item><title>Learning with Evaluation</title><description>Read about world models here.</description>
	<link>https://arxiv.org/abs/2611.00002v1</link><pubDate>Thu, 26 Nov 2026 00:00:00 GMT</pubDate></item>
	<item><title>Training Dynamics</title><description>Fine-tuning models.</description>
	<link>https://arxiv.org/abs/2611.00003v1</link><pubDate>Thu, 26 Nov 2026 00:00:00 GMT</pubDate></item>
	</channel></rss>`

const hfPapers = `[
	{"paper":{"id":"2611.00001","title":"World models","summary":"An older abstract.",
	"publishedAt":"2026-11-21T00:00:00Z","submittedOnDailyAt":"2026-11-27T00:00:00Z","upvotes":42,
	"githubRepo":"https://github.com/example/world","projectPage":"https://example.org",
	"discussionId":"example"}},
	{"paper":{"id":"2611.00004","title":"AI evaluation for agents","summary":"An HF-only paper.",
	"publishedAt":"2026-11-24T00:00:00Z","submittedOnDailyAt":"2026-11-25T00:00:00Z","upvotes":11}},
	{"paper":{"id":"2611.00005","title":"Old spotlight","summary":"An older selection.",
	"publishedAt":"2026-11-01T00:00:00Z","submittedOnDailyAt":"2026-11-01T00:00:00Z","upvotes":900}}
]`

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestResearchRefreshMergesRevisionsAndWorksFromCache(t *testing.T) {
	profile := Profile{Name: "Research", Sources: []Source{arxivRSS}, Topics: ParseTopics("world models, AI"), research: true}
	path := filepath.Join(t.TempDir(), "snapshot.json")
	now := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	fixtures := map[string]string{arxivAPI.URL: atomPapers, arxivRSS.URL: rssPapers, dailyPapers.URL: hfPapers}
	var lock sync.Mutex
	var arxivRequests []time.Time
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if isArxivHost(req.URL.Hostname()) {
			lock.Lock()
			arxivRequests = append(arxivRequests, time.Now())
			lock.Unlock()
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(fixtures[req.URL.String()]))}, nil
	})}

	first := refresh(context.Background(), client, profile, Snapshot{}, path, now)
	if first.Total != 3 || first.Failed != 0 || first.CacheError != nil {
		t.Fatalf("unexpected refresh result: %+v", first)
	}
	if len(arxivRequests) != 2 || arxivRequests[1].Sub(arxivRequests[0]) < 2950*time.Millisecond {
		t.Fatalf("RSS and API should share a rate limit, got %v", arxivRequests)
	}
	cached, err := LoadCache(path)
	if err != nil {
		t.Fatal(err)
	}
	if needsArxivBackfill(cached, now.Add(time.Hour)) || !needsArxivBackfill(cached, now.Add(48*time.Hour)) {
		t.Fatal("arXiv backfill should run again only after a gap in RSS syncs")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	offline := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, context.Canceled
	})}
	outage := refresh(ctx, offline, profile, cached, path, now.Add(time.Hour))
	if outage.Total != 2 || outage.Failed != 2 || outage.Snapshot.LastSync != cached.LastSync {
		t.Fatalf("expected an offline refresh to keep the cache: %+v", outage)
	}
	recent := outage.Snapshot.Papers(profile, Recent)
	if len(recent) != 5 || recent[0].Paper.ID != "2611.00002" {
		t.Fatalf("unexpected recent papers %+v", recent)
	}
	trending := outage.Snapshot.Papers(profile, Trending)
	if len(trending) != 2 || trending[0].Paper.ID != "2611.00001" || trending[0].Paper.HuggingFace.Votes != 42 {
		t.Fatalf("unexpected trending papers %+v", trending)
	}
	paper := trending[0]
	if len(paper.Sources) != 3 || paper.Source != arxivAPI || paper.Paper.Version != 2 ||
		paper.Excerpt != "The official abstract." || paper.Paper.DOI != "10.1234/example" ||
		len(paper.Paper.Authors) != 1 || paper.Paper.Authors[0] != "Ada Example" ||
		paper.Paper.HuggingFace.Code == "" || paper.Paper.HuggingFace.Discussion == "" ||
		paper.URL != "https://arxiv.org/abs/2611.00001" || paper.Paper.PDF() != "https://arxiv.org/pdf/2611.00001v2" {
		t.Fatalf("incorrectly merged paper: %+v %+v", paper, paper.Paper)
	}
	matches := outage.Snapshot.Papers(profile, ForYou)
	if len(matches) != 3 || matches[0].Paper.ID != "2611.00004" ||
		matches[1].Paper.ID != "2611.00001" || matches[1].Matches[0] != "world models" ||
		matches[2].Paper.ID != "2611.00002" {
		t.Fatalf("unexpected topic ranking %+v", matches)
	}
}

func TestCachedRevisionCannotBeOverwrittenByAnOlderFeedEntry(t *testing.T) {
	previous := Item{Title: "Later revision", URL: "https://arxiv.org/abs/cs/9901001v3"}
	fresh := Item{Title: "Earlier revision", URL: "https://export.arxiv.org/pdf/cs/9901001v2.pdf"}
	merged := mergeItems([]Item{fresh}, []Item{previous}, arxivRSS)
	if len(merged) != 1 || merged[0].Title != "Later revision" || merged[0].Paper.Version != 3 {
		t.Fatalf("expected the newest cached revision to be preserved, got %+v", merged)
	}
}
