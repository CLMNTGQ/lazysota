package feeds

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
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
	Title   string
	Excerpt string
	URL     string
	Date    time.Time
}

type Snapshot struct {
	LastSync time.Time
	BySource map[string][]Item
}

type Entry struct {
	Item
	Source Source
}

type Result struct {
	Snapshot   Snapshot
	Failed     int
	CacheError error
}

func CachePath(profile Profile) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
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
	type response struct {
		items []Item
		err   error
	}
	responses := make([]response, len(profile.Sources))
	client := &http.Client{Timeout: 12 * time.Second}

	var workers sync.WaitGroup
	for i, source := range profile.Sources {
		workers.Add(1)
		go func() {
			defer workers.Done()
			responses[i].items, responses[i].err = fetch(ctx, client, source)
		}()
	}
	workers.Wait()

	result := Result{Snapshot: Snapshot{
		LastSync: previous.LastSync,
		BySource: make(map[string][]Item, len(profile.Sources)),
	}}
	for i, source := range profile.Sources {
		if responses[i].err != nil {
			result.Failed++
			result.Snapshot.BySource[source.URL] = previous.BySource[source.URL]
			continue
		}
		result.Snapshot.BySource[source.URL] = mergeItems(responses[i].items, previous.BySource[source.URL])
	}
	if result.Failed < len(profile.Sources) {
		result.Snapshot.LastSync = time.Now()
		if path != "" {
			result.CacheError = saveCache(path, result.Snapshot)
		}
	}
	return result
}

func fetch(ctx context.Context, client *http.Client, source Source) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "LazySOTA (+https://github.com/CLMNTGQ/lazysota)")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", source.Name, resp.StatusCode)
	}
	feed, err := gofeed.NewParser().Parse(io.LimitReader(resp.Body, maxFeedBytes))
	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(feed.Items))
	for _, raw := range feed.Items {
		title := plainText(raw.Title)
		if title == "" || !ValidURL(raw.Link) {
			continue
		}
		item := Item{Title: title, URL: raw.Link, Excerpt: plainText(raw.Description)}
		if item.Excerpt == "" {
			item.Excerpt = plainText(raw.Content)
		}
		if raw.PublishedParsed != nil {
			item.Date = *raw.PublishedParsed
		} else if raw.UpdatedParsed != nil {
			item.Date = *raw.UpdatedParsed
		}
		items = append(items, item)
	}
	return items, nil
}

func mergeItems(fresh, cached []Item) []Item {
	items := make([]Item, 0, len(fresh)+len(cached))
	seen := make(map[string]bool, cap(items))
	for _, batch := range [][]Item{fresh, cached} {
		for _, item := range batch {
			key := linkKey(item.URL)
			if !seen[key] {
				items = append(items, item)
				seen[key] = true
			}
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Date.After(items[j].Date) })
	return items[:min(len(items), maxFeedItems)]
}

func (snapshot Snapshot) Entries(profile Profile, category Category) []Entry {
	var entries []Entry
	for _, source := range profile.Sources {
		if category != "" && source.Category != category {
			continue
		}
		for _, item := range snapshot.BySource[source.URL] {
			entries = append(entries, Entry{Item: item, Source: source})
		}
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Date.After(entries[j].Date) })
	seen := make(map[string]bool, len(entries))
	unique := entries[:0]
	for _, entry := range entries {
		key := linkKey(entry.URL)
		if !seen[key] {
			unique = append(unique, entry)
			seen[key] = true
		}
	}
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

func saveCache(path string, snapshot Snapshot) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".snapshot-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	writeErr := json.NewEncoder(temp).Encode(snapshot)
	closeErr := temp.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temp.Name(), path)
}
