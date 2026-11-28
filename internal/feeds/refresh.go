package feeds

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/mmcdole/gofeed"
	"golang.org/x/net/html"
)

const (
	maxFeedBytes = 4 << 20
	maxFeedItems = 60
)

type Item struct {
	Title      string
	Body       string `json:",omitempty"`
	Excerpt    string
	URL        string
	Date       time.Time
	Paper      *Paper   `json:",omitempty"`
	References []string `json:",omitempty"`
	Keywords   []string `json:",omitempty"`
}

type Snapshot struct {
	LastSync time.Time
	BySource map[string][]Item
	Fetched  map[string]time.Time `json:",omitempty"`
	Failures map[string]string    `json:",omitempty"`
}

type Entry struct {
	Item
	Source   Source
	Sources  []Source
	Matches  []string
	Coverage []Entry
	score    int
}

type Result struct {
	Snapshot   Snapshot
	Failed     int
	Total      int
	CacheError error
}

func CachePath(profile Profile) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	profile.Topics = nil
	key, err := json.Marshal(profile)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(key)
	return filepath.Join(dir, "lazysota", fmt.Sprintf("%x.json", hash[:12])), nil
}

func LoadCache(path string) (Snapshot, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) || path == "" {
		return Snapshot{}, nil
	}
	if err != nil {
		return Snapshot{}, err
	}
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

func Refresh(ctx context.Context, profile Profile, previous Snapshot, path string) Result {
	client := &http.Client{Timeout: 12 * time.Second}
	return refresh(ctx, client, profile, previous, path, time.Now())
}

func needsArxivBackfill(snapshot Snapshot, now time.Time) bool {
	lastRSS := snapshot.Fetched[arxivRSS.URL]
	lastAPI := snapshot.Fetched[arxivAPI.URL]
	return (lastAPI.IsZero() || now.Sub(lastRSS) >= 30*time.Hour) && now.Sub(lastAPI) >= 30*time.Minute
}

func refresh(ctx context.Context, client *http.Client, profile Profile, previous Snapshot, path string, now time.Time) Result {
	type response struct {
		source Source
		items  []Item
		err    error
	}
	sources := profile.sources()
	results := make(chan response, len(sources))
	total := 0
	for _, source := range sources {
		if source.URL == arxivAPI.URL && !needsArxivBackfill(previous, now) {
			continue
		}
		total++
		go func() {
			items, err := fetch(ctx, client, source)
			results <- response{source, items, err}
		}()
	}

	result := Result{Total: total, Snapshot: Snapshot{
		LastSync: previous.LastSync,
		BySource: maps.Clone(previous.BySource),
		Fetched:  maps.Clone(previous.Fetched),
		Failures: maps.Clone(previous.Failures),
	}}
	if result.Snapshot.BySource == nil {
		result.Snapshot.BySource = make(map[string][]Item)
	}
	if result.Snapshot.Fetched == nil {
		result.Snapshot.Fetched = make(map[string]time.Time)
	}
	if result.Snapshot.Failures == nil {
		result.Snapshot.Failures = make(map[string]string)
	}
	for range total {
		response := <-results
		url := response.source.URL
		if response.err != nil {
			result.Failed++
			result.Snapshot.Failures[url] = SafeText(response.err.Error())
			continue
		}
		delete(result.Snapshot.Failures, url)
		result.Snapshot.BySource[url] = mergeItems(response.items, previous.BySource[url], response.source)
		result.Snapshot.Fetched[url] = now
	}
	if result.Failed < total {
		result.Snapshot.LastSync = now
	}
	if total > 0 && path != "" {
		result.CacheError = saveCache(path, result.Snapshot)
	}
	return result
}

var arxivSlot = make(chan struct{}, 1)
var arxivNext time.Time // Access is serialized by arxivSlot.

func fetch(ctx context.Context, client *http.Client, source Source) ([]Item, error) {
	u, err := url.Parse(source.URL)
	if err != nil {
		return nil, err
	}
	release, err := acquireArxiv(ctx, u)
	if err != nil {
		return nil, err
	}
	defer release()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "LazySOTA (+https://github.com/CLMNTGQ/lazysota)")
	if source.URL == dailyPapers.URL {
		req.Header.Set("Accept", "application/json")
	} else {
		req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", source.Name, resp.StatusCode)
	}
	body := io.LimitReader(resp.Body, maxFeedBytes)
	if source.URL == dailyPapers.URL {
		return parseDailyPapers(body)
	}
	return parseFeed(body, source)
}

func parseFeed(body io.Reader, source Source) ([]Item, error) {
	feed, err := gofeed.NewParser().Parse(body)
	if err != nil {
		return nil, err
	}

	return feedItems(feed, source)
}

func feedItems(feed *gofeed.Feed, source Source) ([]Item, error) {
	items := make([]Item, 0, len(feed.Items))
	for _, raw := range feed.Items {
		title := plainText(raw.Title)
		link := strings.TrimSpace(raw.Link)
		if title == "" || !ValidURL(link) {
			continue
		}
		item := Item{Title: title, URL: link, Excerpt: plainText(raw.Description)}
		if item.Excerpt == "" {
			item.Excerpt = plainText(raw.Content)
		}
		if raw.Content != "" {
			item.Body = feedBody(raw.Content)
		}
		if raw.PublishedParsed != nil {
			item.Date = *raw.PublishedParsed
		} else if raw.UpdatedParsed != nil {
			item.Date = *raw.UpdatedParsed
		}
		if source.Category != Papers {
			item.References = articleLinks(link, raw.Description+"\n"+raw.Content)
		}
		if source.Category == Papers {
			item.Paper = arxivMetadata(item, raw, source)
			if item.Paper != nil {
				item.URL = item.Paper.arxivURL()
			} else if source.URL == arxivAPI.URL {
				return nil, fmt.Errorf("arXiv returned an invalid paper entry")
			}
		}
		if item.Paper == nil {
			item.Keywords = cleanKeywords(raw.Categories)
		}
		items = append(items, item)
	}
	return items, nil
}

func mergeItems(fresh, cached []Item, source Source) []Item {
	items := make([]Item, 0, len(fresh)+len(cached))
	positions := make(map[string]int, cap(items))
	for _, batch := range [][]Item{fresh, cached} {
		for _, item := range batch {
			entry := Entry{Item: item, Source: source}
			key := entry.Key()
			if index, ok := positions[key]; ok {
				if source.Category == Papers && paperKey(item) != "" {
					if preferPaper(entry, Entry{Item: items[index], Source: source}) {
						items[index] = combinePaper(item, items[index])
					} else {
						items[index] = combinePaper(items[index], item)
					}
				}
				continue
			}
			positions[key] = len(items)
			items = append(items, item)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if source.URL == dailyPapers.URL {
			return items[i].Paper.HuggingFace.FeaturedAt.After(items[j].Paper.HuggingFace.FeaturedAt)
		}
		return items[i].Date.After(items[j].Date)
	})
	return items[:min(len(items), maxFeedItems)]
}

func (snapshot Snapshot) Entries(profile Profile, category Category) []Entry {
	var entries []Entry
	for _, source := range profile.sources() {
		if category != "" && source.Category != category {
			continue
		}
		for _, item := range snapshot.BySource[source.URL] {
			if source.Category == Papers && item.Paper == nil {
				if id, version := arxivFromURL(item.URL); id != "" {
					item.Paper = &Paper{ID: id, Version: version, AbstractSource: source.Name}
					item.URL = item.Paper.arxivURL()
				}
			}
			entries = append(entries, Entry{Item: item, Source: source, Sources: []Source{source}})
		}
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Date.After(entries[j].Date) })
	positions := make(map[string]int, len(entries))
	unique := entries[:0]
	for _, entry := range entries {
		key := entry.Key()
		if i, exists := positions[key]; exists {
			if entry.Source.Category == Papers && paperKey(entry.Item) != "" {
				best, other := unique[i], entry
				if preferPaper(other, best) {
					best, other = other, best
				}
				best.Item = combinePaper(best.Item, other.Item)
				for _, source := range other.Sources {
					if !slices.Contains(best.Sources, source) {
						best.Sources = append(best.Sources, source)
					}
				}
				unique[i] = best
			}
			continue
		}
		positions[key] = len(unique)
		unique = append(unique, entry)
	}
	// Merging may replace a feed announcement date with the paper's original date.
	sort.SliceStable(unique, func(i, j int) bool { return unique[i].Date.After(unique[j].Date) })
	return unique
}

func linkKey(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Fragment = ""
	query := parsed.Query()
	for key := range query {
		if strings.HasPrefix(strings.ToLower(key), "utm_") {
			query.Del(key)
		}
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func plainText(raw string) string {
	tokenizer := html.NewTokenizer(strings.NewReader(raw))
	var out strings.Builder
	var skipped string
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return SafeText(out.String())
		case html.StartTagToken:
			name, _ := tokenizer.TagName()
			switch string(name) {
			case "script", "style":
				skipped = string(name)
			case "br", "p", "div", "li":
				out.WriteByte(' ')
			}
		case html.EndTagToken:
			name, _ := tokenizer.TagName()
			if string(name) == skipped {
				skipped = ""
			}
			switch string(name) {
			case "p", "div", "li":
				out.WriteByte(' ')
			}
		case html.TextToken:
			if skipped == "" {
				out.Write(tokenizer.Text())
			}
		}
	}
}

func SafeText(value string) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
	return strings.Join(strings.Fields(value), " ")
}

func saveCache(path string, value any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".snapshot-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	writeErr := json.NewEncoder(temp).Encode(value)
	closeErr := temp.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temp.Name(), path)
}
