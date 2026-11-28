package feeds

import (
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const briefingSize = 4

func articleLinks(baseURL, content string) []string {
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil
	}
	var links []string
	tokenizer := html.NewTokenizer(strings.NewReader(content))
	for len(links) < 24 {
		kind := tokenizer.Next()
		if kind == html.ErrorToken {
			break
		}
		if kind != html.StartTagToken {
			continue
		}
		tag := tokenizer.Token()
		if tag.Data != "a" {
			continue
		}
		for _, attr := range tag.Attr {
			if attr.Key != "href" {
				continue
			}
			href := strings.TrimSpace(attr.Val)
			if href == "" || strings.HasPrefix(href, "#") {
				break
			}
			link, err := base.Parse(href)
			if err == nil && ValidURL(link.String()) && !slices.Contains(links, link.String()) {
				links = append(links, link.String())
			}
			break
		}
	}
	return links
}

// Briefing puts corroborating coverage first and uses recent entries across
// categories to fill the remaining slots.
func (s Snapshot) Briefing(profile Profile) []Entry {
	entries := s.Entries(profile, "")
	if len(entries) == 0 {
		return nil
	}
	if latest := entries[0].Date; !latest.IsZero() {
		cutoff := latest.AddDate(0, 0, -7)
		entries = slices.DeleteFunc(entries, func(entry Entry) bool {
			return !entry.Date.IsZero() && entry.Date.Before(cutoff)
		})
	}

	groups := groupCoverage(entries)
	slices.SortStableFunc(groups, func(a, b Entry) int {
		left, right := hasBriefExcerpt(a), hasBriefExcerpt(b)
		if left == right {
			return 0
		}
		if left {
			return -1
		}
		return 1
	})
	brief := make([]Entry, 0, briefingSize)
	usedCategories := make(map[Category]bool)
	used := make(map[string]bool)
	add := func(entry Entry) {
		if len(brief) == briefingSize || used[entry.Key()] {
			return
		}
		brief = append(brief, entry)
		used[entry.Key()] = true
		usedCategories[entry.Source.Category] = true
		for _, related := range entry.Coverage {
			usedCategories[related.Source.Category] = true
		}
	}
	for _, entry := range groups {
		if len(entry.Coverage) > 0 {
			add(entry)
		}
	}
	for _, entry := range groups {
		if !usedCategories[entry.Source.Category] {
			add(entry)
		}
	}
	for _, entry := range groups {
		add(entry)
	}
	return brief
}

func hasBriefExcerpt(entry Entry) bool {
	if entry.Excerpt != "" {
		return true
	}
	for _, article := range entry.Coverage {
		if article.Excerpt != "" {
			return true
		}
	}
	return false
}

func groupCoverage(entries []Entry) []Entry {
	indicesByKey := make(map[string]int, len(entries))
	indicesByTitle := make(map[string][]int)
	titles := make([]string, len(entries))
	parents := make([]int, len(entries))
	for i, entry := range entries {
		indicesByKey[entry.Key()] = i
		if entry.Paper != nil && entry.Paper.HuggingFace != nil && entry.Paper.HuggingFace.URL != "" {
			indicesByKey[linkKey(entry.Paper.HuggingFace.URL)] = i
		}
		titles[i], parents[i] = topicWords(entry.Title), i
	}
	root := func(i int) int {
		for parents[i] != i {
			i = parents[i]
		}
		return i
	}
	connect := func(i, j int) {
		a, b := entries[i], entries[j]
		if i == j || a.Source.URL == b.Source.URL {
			return
		}
		if !a.Date.IsZero() && !b.Date.IsZero() && a.Date.Sub(b.Date).Abs() > 7*24*time.Hour {
			return
		}
		x, y := root(i), root(j)
		parents[max(x, y)] = min(x, y)
	}
	for i, entry := range entries {
		title := titles[i]
		if len(strings.Fields(title)) >= 4 {
			for _, j := range indicesByTitle[title] {
				connect(i, j)
			}
			indicesByTitle[title] = append(indicesByTitle[title], i)
		}
		for _, link := range entry.References {
			key := linkKey(link)
			if id, _ := arxivFromURL(link); id != "" {
				key = "arxiv:" + id
			}
			if j, ok := indicesByKey[key]; ok && titlesOverlap(title, titles[j]) {
				connect(i, j)
			}
		}
	}
	var groups []Entry
	positions := make(map[int]int)
	for i, entry := range entries {
		key := root(i)
		if pos, ok := positions[key]; ok {
			groups[pos].Coverage = append(groups[pos].Coverage, entry)
			continue
		}
		positions[key] = len(groups)
		groups = append(groups, entry)
	}
	return groups
}

func titlesOverlap(a, b string) bool {
	hits := make(map[string]bool)
	for _, word := range strings.Fields(a) {
		if len([]rune(word)) < 4 || strings.Contains(" about after from into over that their these this using what when with your ", " "+word+" ") {
			continue
		}
		if strings.Contains(" "+b+" ", " "+word+" ") {
			hits[word] = true
			if len(hits) >= 2 {
				return true
			}
		}
	}
	return false
}
