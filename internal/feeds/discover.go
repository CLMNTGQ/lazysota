package feeds

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
	"golang.org/x/net/html"
)

var ErrSourceURL = errors.New("invalid source URL")

type Preview struct {
	Source Source
	Titles []string
}

func acquireArxiv(ctx context.Context, target *url.URL) (func(), error) {
	if !isArxivHost(target.Hostname()) {
		return func() {}, nil
	}
	select {
	case arxivSlot <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	release := func() { <-arxivSlot }
	timer := time.NewTimer(time.Until(arxivNext))
	defer timer.Stop()
	select {
	case <-timer.C:
		arxivNext = time.Now().Add(3 * time.Second)
		return release, nil
	case <-ctx.Done():
		release()
		return nil, ctx.Err()
	}
}

// Discover accepts an RSS or Atom feed or a page an end user wants to follow.
func Discover(ctx context.Context, raw string) (Preview, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	if !ValidURL(raw) {
		return Preview{}, ErrSourceURL
	}
	target, _ := url.Parse(raw)
	target.Fragment = ""
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	client := &http.Client{
		Timeout: 4 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 || !ValidURL(req.URL.String()) {
				return ErrSourceURL
			}
			return nil
		},
	}

	if target.String() == dailyPapers.URL {
		items, err := fetch(ctx, client, dailyPapers)
		if err != nil {
			return Preview{}, err
		}
		return makePreview(dailyPapers, items), nil
	}
	first, body, final, err := discoverAt(ctx, client, target)
	if first.Source.URL != "" {
		return first, nil
	}
	if final == nil {
		final = target
	}
	candidates := advertisedFeeds(body, final)
	for _, path := range []string{"/rss/", "/feed", "/feed.xml", "/rss.xml", "/atom.xml"} {
		candidates = append(candidates, final.ResolveReference(&url.URL{Path: path}).String())
	}
	seen := map[string]bool{target.String(): true, final.String(): true}
	attempts := 0
	for _, address := range candidates {
		if seen[address] {
			continue
		}
		seen[address] = true
		attempts++
		if attempts > 8 || ctx.Err() != nil {
			break
		}
		feedURL, _ := url.Parse(address)
		if preview, _, _, _ := discoverAt(ctx, client, feedURL); preview.Source.URL != "" {
			return preview, nil
		}
	}
	return Preview{}, err
}

func discoverAt(ctx context.Context, client *http.Client, target *url.URL) (Preview, []byte, *url.URL, error) {
	release, err := acquireArxiv(ctx, target)
	if err != nil {
		return Preview{}, nil, nil, err
	}
	defer release()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return Preview{}, nil, nil, err
	}
	req.Header.Set("User-Agent", "LazySOTA (+https://github.com/CLMNTGQ/lazysota)")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, text/html, application/xml, */*")
	resp, err := client.Do(req)
	if err != nil {
		return Preview{}, nil, nil, err
	}
	defer resp.Body.Close()
	final := resp.Request.URL
	if resp.StatusCode != http.StatusOK {
		return Preview{}, nil, final, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFeedBytes))
	if err != nil {
		return Preview{}, nil, final, err
	}
	feed, err := gofeed.NewParser().Parse(bytes.NewReader(body))
	if err != nil {
		return Preview{}, body, final, err
	}
	name := plainText(feed.Title)
	if name == "" {
		name = final.Hostname()
	}
	category := Technology
	if isArxivHost(final.Hostname()) {
		category = Papers
	}
	source := Source{Name: name, URL: final.String(), Category: category}
	items, err := feedItems(feed, source)
	if err != nil {
		return Preview{}, body, final, err
	}
	return makePreview(source, items), body, final, nil
}

func makePreview(source Source, items []Item) Preview {
	preview := Preview{Source: source}
	for _, item := range items[:min(3, len(items))] {
		preview.Titles = append(preview.Titles, item.Title)
	}
	return preview
}

func advertisedFeeds(body []byte, base *url.URL) []string {
	var entries []string
	tokens := html.NewTokenizer(bytes.NewReader(body))
	for len(entries) < 4 {
		switch tokens.Next() {
		case html.ErrorToken:
			return entries
		case html.StartTagToken, html.SelfClosingTagToken:
			tag := tokens.Token()
			if tag.Data == "body" {
				return entries
			}
			if tag.Data != "link" {
				continue
			}
			var rel, media, address string
			for _, attr := range tag.Attr {
				switch attr.Key {
				case "rel":
					rel = strings.ToLower(attr.Val)
				case "type":
					media, _, _ = strings.Cut(strings.ToLower(attr.Val), ";")
				case "href":
					address = attr.Val
				}
			}
			media = strings.TrimSpace(media)
			if address == "" || !slices.Contains(strings.Fields(rel), "alternate") ||
				(media != "application/rss+xml" && media != "application/atom+xml") {
				continue
			}
			target, err := base.Parse(address)
			if err == nil && ValidURL(target.String()) &&
				strings.EqualFold(strings.TrimPrefix(target.Hostname(), "www."), strings.TrimPrefix(base.Hostname(), "www.")) {
				target.Fragment = ""
				entries = append(entries, target.String())
			}
		}
	}
	return entries
}
