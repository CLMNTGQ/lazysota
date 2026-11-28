package feeds

import (
	"cmp"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/mmcdole/gofeed"
)

var (
	arxivRSS    = Source{"arXiv cs.AI + cs.LG", Papers, "https://rss.arxiv.org/rss/cs.AI+cs.LG"}
	arxivAPI    = Source{"arXiv API", Papers, "https://export.arxiv.org/api/query?search_query=cat%3Acs.AI+OR+cat%3Acs.LG&start=0&max_results=30&sortBy=submittedDate&sortOrder=descending"}
	dailyPapers = Source{"Hugging Face Daily Papers", Papers, "https://huggingface.co/api/daily_papers?limit=50"}
	arxivID     = regexp.MustCompile(`^(\d{4}\.\d{4,5}|[a-z][a-z0-9.-]*/\d{7})(?:v([1-9]\d*))?$`)
)

type Paper struct {
	ID             string
	Version        int
	Updated        time.Time
	Authors        []string
	Categories     []string
	DOI            string
	AbstractSource string
	AuthorsSource  string
	HuggingFace    *HuggingFace
}

type HuggingFace struct {
	FeaturedAt time.Time
	Votes      int
	URL        string
	Code       string
	Project    string
	Discussion string
}

func parseArxivID(value string) (string, int) {
	match := arxivID.FindStringSubmatch(value)
	if match == nil {
		return "", 0
	}
	version, err := strconv.Atoi(match[2])
	if err != nil {
		version = 0
	}
	return match[1], version
}

func arxivFromURL(raw string) (string, int) {
	u, err := url.Parse(raw)
	if err != nil || !isArxivHost(u.Hostname()) {
		return "", 0
	}
	for _, prefix := range []string{"/abs/", "/pdf/", "/html/"} {
		if id, ok := strings.CutPrefix(u.Path, prefix); ok {
			return parseArxivID(strings.TrimSuffix(strings.TrimSuffix(id, "/"), ".pdf"))
		}
	}
	return "", 0
}

func isArxivHost(host string) bool {
	return strings.HasSuffix("."+strings.ToLower(host), ".arxiv.org")
}

func paperIdentifier(item Item) (string, int) {
	if item.Paper != nil {
		return item.Paper.ID, item.Paper.Version
	}
	return arxivFromURL(item.URL)
}

func paperKey(item Item) string {
	if id, _ := paperIdentifier(item); id != "" {
		return "arxiv:" + id
	}
	return ""
}

func (e Entry) Key() string {
	if e.Source.Category == Papers {
		if key := paperKey(e.Item); key != "" {
			return key
		}
	}
	return linkKey(e.URL)
}

func (p Paper) arxivURL() string {
	return "https://arxiv.org/abs/" + p.ID
}

func (p Paper) PDF() string {
	link := "https://arxiv.org/pdf/" + p.ID
	if p.Version > 0 {
		link += fmt.Sprintf("v%d", p.Version)
	}
	return link
}

func arxivMetadata(item Item, raw *gofeed.Item, source Source) *Paper {
	id, version := arxivFromURL(item.URL)
	if guidID, guidVersion := arxivFromURL(raw.GUID); guidID != "" && (id == "" || id == guidID && guidVersion > version) {
		id, version = guidID, guidVersion
	}
	if id == "" {
		return nil
	}
	paper := &Paper{
		ID: id, Version: version, Categories: raw.Categories,
		AbstractSource: source.Name, AuthorsSource: source.Name,
	}
	for _, author := range raw.Authors {
		if author != nil {
			if name := SafeText(author.Name); name != "" {
				paper.Authors = append(paper.Authors, name)
			}
		}
	}
	if raw.DublinCoreExt != nil && len(raw.DublinCoreExt.Creator) > 0 {
		// gofeed translates only the first RSS Dublin Core creator.
		paper.Authors = nil
		for _, creator := range raw.DublinCoreExt.Creator {
			name := plainText(creator)
			if name != "" {
				paper.Authors = append(paper.Authors, name)
			}
		}
	}
	if raw.UpdatedParsed != nil {
		paper.Updated = *raw.UpdatedParsed
	}
	if values := raw.Extensions["arxiv"]["doi"]; len(values) > 0 {
		paper.DOI = SafeText(values[0].Value)
	}
	return paper
}

// preferPaper keeps explicit revisions in order and prefers official metadata
// when a community item or an unversioned link describes the same paper.
func preferPaper(candidate, current Entry) bool {
	_, newVersion := paperIdentifier(candidate.Item)
	_, oldVersion := paperIdentifier(current.Item)
	if newVersion != oldVersion {
		return newVersion > oldVersion
	}
	return paperSourceRank(candidate) > paperSourceRank(current)
}

func paperSourceRank(entry Entry) int {
	switch entry.Source.URL {
	case arxivAPI.URL:
		return 3
	case dailyPapers.URL:
		return 0
	}
	if u, err := url.Parse(entry.Source.URL); err == nil && isArxivHost(u.Hostname()) {
		return 2
	}
	return 1
}

// combinePaper enriches a selected record without mutating either cached item.
func combinePaper(primary, extra Item) Item {
	id, version := paperIdentifier(primary)
	if id == "" {
		return primary
	}
	otherID, otherVersion := paperIdentifier(extra)
	if id != otherID {
		return primary
	}
	merged := Paper{ID: id, Version: version}
	if primary.Paper != nil {
		merged = *primary.Paper
	}
	if extra.Paper != nil {
		other := extra.Paper
		compatible := version == otherVersion || otherVersion == 0
		if len(primary.Keywords) == 0 && compatible {
			primary.Keywords = extra.Keywords
		}
		if len(merged.Authors) == 0 && compatible {
			merged.Authors, merged.AuthorsSource = other.Authors, other.AuthorsSource
		}
		if len(merged.Categories) == 0 {
			merged.Categories = other.Categories
		}
		if merged.DOI == "" {
			merged.DOI = other.DOI
		}
		if merged.Updated.IsZero() && version == otherVersion {
			merged.Updated = other.Updated
		}
		if primary.Excerpt == "" && compatible {
			primary.Excerpt, merged.AbstractSource = extra.Excerpt, other.AbstractSource
		}
		if other.HuggingFace != nil && (merged.HuggingFace == nil || other.HuggingFace.FeaturedAt.After(merged.HuggingFace.FeaturedAt)) {
			merged.HuggingFace = other.HuggingFace
		}
	}
	primary.Paper = &merged
	primary.URL = merged.arxivURL()
	return primary
}

func topicWords(text string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}), " ")
}

type PaperMode int

const (
	Recent PaperMode = iota
	Trending
	ForYou
	PaperModeCount
)

func (s Snapshot) Papers(profile Profile, mode PaperMode) []Entry {
	entries := s.Entries(profile, Papers)
	switch mode {
	case Trending:
		return trendingPapers(entries)
	case ForYou:
		return MatchTopics(entries, profile.Topics)
	default:
		return entries
	}
}

func trendingPapers(entries []Entry) []Entry {
	var latest time.Time
	for _, entry := range entries {
		if entry.Paper != nil && entry.Paper.HuggingFace != nil && entry.Paper.HuggingFace.FeaturedAt.After(latest) {
			latest = entry.Paper.HuggingFace.FeaturedAt
		}
	}
	cutoff := latest.AddDate(0, 0, -6)
	trending := entries[:0]
	for _, entry := range entries {
		if entry.Paper != nil && entry.Paper.HuggingFace != nil {
			featuredAt := entry.Paper.HuggingFace.FeaturedAt
			if !featuredAt.IsZero() && !featuredAt.Before(cutoff) {
				trending = append(trending, entry)
			}
		}
	}
	slices.SortStableFunc(trending, func(a, b Entry) int {
		x, y := a.Paper.HuggingFace, b.Paper.HuggingFace
		if x.Votes != y.Votes {
			return cmp.Compare(y.Votes, x.Votes)
		}
		return y.FeaturedAt.Compare(x.FeaturedAt)
	})
	return trending
}

// MatchTopics keeps matching entries and ranks matches in titles above those in excerpts.
func MatchTopics(entries []Entry, topics []string) []Entry {
	for i, entry := range entries {
		entries[i].Matches, entries[i].score = nil, 0
		title := " " + topicWords(entry.Title) + " "
		abstract := " " + topicWords(entry.Excerpt) + " "
		for _, related := range entry.Coverage {
			title += topicWords(related.Title) + " "
			abstract += topicWords(related.Excerpt) + " "
		}
		for _, topic := range topics {
			query := " " + topicWords(topic) + " "
			switch {
			case strings.Contains(title, query):
				entries[i].score += 3
			case strings.Contains(abstract, query):
				entries[i].score++
			default:
				continue
			}
			entries[i].Matches = append(entries[i].Matches, topic)
		}
	}
	entries = slices.DeleteFunc(entries, func(entry Entry) bool { return entry.score == 0 })
	slices.SortStableFunc(entries, func(a, b Entry) int { return b.score - a.score })
	return entries
}

// Search matches each query term against titles, excerpts and author names.
func Search(entries []Entry, query string) []Entry {
	terms := strings.Fields(topicWords(query))
	if len(terms) == 0 {
		return entries
	}
	return slices.DeleteFunc(entries, func(entry Entry) bool {
		var text strings.Builder
		for _, article := range append([]Entry{entry}, entry.Coverage...) {
			text.WriteString(article.Title + " " + article.Excerpt + " ")
			if article.Paper != nil {
				text.WriteString(strings.Join(article.Paper.Authors, " ") + " ")
			}
		}
		fields := topicWords(text.String())
		for _, term := range terms {
			if !strings.Contains(fields, term) {
				return true
			}
		}
		return false
	})
}
