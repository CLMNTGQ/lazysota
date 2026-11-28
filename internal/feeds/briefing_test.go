package feeds

import (
	"strings"
	"testing"
	"time"
)

func TestBriefingGroupsLinkedCoverageAndBalancesCategories(t *testing.T) {
	news := Source{"News", News, "https://news.example/feed"}
	tech := Source{"Technology", Technology, "https://tech.example/feed"}
	journal := Source{"Journal", Papers, "https://journal.example/feed"}
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	items, err := parseFeed(strings.NewReader(`<rss version="2.0"><channel><title>News</title><item>
		<title>Zenith model release expands context</title>
		<link>https://news.example/zenith</link>
		<description><![CDATA[Coverage of the <a href="https://tech.example/zenith?utm_source=rss">release</a>.
		<a href="javascript:alert(1)">Unsafe</a>]]></description>
		<pubDate>Sat, 28 Nov 2026 12:00:00 GMT</pubDate>
	</item></channel></rss>`), news)
	if err != nil || len(items) != 1 || len(items[0].References) != 1 {
		t.Fatalf("could not parse the article reference: %+v, %v", items, err)
	}
	s := Snapshot{BySource: map[string][]Item{
		news.URL: items,
		tech.URL: {
			{Title: "The Zenith model release", URL: "https://tech.example/zenith", Date: now.Add(-time.Hour)},
			{Title: "Unrelated deployment tooling", URL: "https://tech.example/tools", Date: now.Add(-2 * time.Hour)},
		},
		journal.URL: {
			{Title: "A new evaluation protocol", URL: "https://journal.example/eval", Date: now.Add(-3 * time.Hour)},
		},
	}}
	brief := s.Briefing(Profile{Sources: []Source{news, tech, journal}})
	if len(brief) != 3 || len(brief[0].Coverage) != 1 || brief[0].Coverage[0].URL != "https://tech.example/zenith" {
		t.Fatalf("the announcement and its coverage should be grouped: %+v", brief)
	}
	if brief[1].Source.Category != Papers {
		t.Fatalf("the briefing should include research before a second technology topic: %+v", brief)
	}
}
