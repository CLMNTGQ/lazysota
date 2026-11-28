package tui

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
)

func (m model) detailLines(width int) []string {
	words := languages[m.locale]
	entry, ok := m.current()
	if !ok {
		return wrap(words.selectItem, width)
	}
	sourceIndex, count := 0, 1
	if m.tab == detailsTab {
		entry, sourceIndex, count = m.detailsEntry()
	}
	lines := wrap(feeds.SafeText(entry.Title), width)
	for i, line := range lines {
		lines[i] = heading.Render(line)
	}
	lines = append(lines, "")
	switch m.tab {
	case detailsTab:
		if count > 1 {
			lines = append(lines, wrap(fmt.Sprintf(words.articlePosition, sourceIndex+1, count), width)...)
		}
		return append(lines, m.articleDetails(entry, words, width)...)
	case sourcesTab:
		links, _ := m.sourceLines(entry, words, width)
		return append(lines, links...)
	default:
		return append(lines, summaryLines(entry, words, width)...)
	}
}

func summaryLines(entry feeds.Entry, words language, width int) []string {
	var lines []string
	add := func(text string) { lines = append(lines, wrap(text, width)...) }
	if keywords := feeds.TLDRKeywords(entry); len(keywords) > 0 {
		add(words.keywords + " · " + strings.Join(keywords, " · "))
		lines = append(lines, "")
	}
	if len(entry.Matches) > 0 {
		add(words.matches + " · " + feeds.SafeText(strings.Join(entry.Matches, ", ")))
		lines = append(lines, "")
	}

	articles := append([]feeds.Entry{entry}, entry.Coverage...)
	multiSource := len(articles) > 1
	displayed := 0
	for _, article := range articles {
		if article.Excerpt == "" {
			continue
		}
		if displayed > 0 {
			lines = append(lines, "")
		}
		label := words.sourceExcerpt
		source := article.Source.Name
		if article.Paper != nil {
			label = words.abstract
			if article.Paper.AbstractSource != "" {
				source = article.Paper.AbstractSource
			}
		}
		add(label + " · " + feeds.SafeText(source))
		sentences := 2
		limit := 360
		if multiSource {
			sentences, limit = 1, 220
		}
		excerpt := article.Excerpt
		if article.Paper != nil {
			excerpt = paperExcerpt(excerpt, sentences)
			sentences = 2
		}
		add(shortExcerpt(excerpt, sentences, limit))
		displayed++
		if displayed == 3 {
			break
		}
	}
	if displayed == 0 {
		add(words.noExcerpt)
	}
	return lines
}

// paperExcerpt favors a sentence reporting a result when one appears in the abstract.
func paperExcerpt(text string, count int) string {
	words := strings.Fields(feeds.SafeText(text))
	sentences := make([]string, 0, 8)
	start := 0
	for i, word := range words {
		if endsSentence(word) || i == len(words)-1 {
			sentences = append(sentences, strings.Join(words[start:i+1], " "))
			start = i + 1
			if len(sentences) == cap(sentences) {
				break
			}
		}
	}
	if len(sentences) == 0 {
		return ""
	}
	for i, sentence := range sentences {
		lower := strings.ToLower(sentence)
		for _, signal := range []string{"we find", "we show", "we observe", "we demonstrate", "results show", "experiments show", "outperforms", "achieves"} {
			if !strings.Contains(lower, signal) {
				continue
			}
			if count == 1 || i == 0 {
				return strings.Join(sentences[i:min(i+count, len(sentences))], " ")
			}
			return sentences[0] + " " + sentence
		}
	}
	return strings.Join(sentences[:min(count, len(sentences))], " ")
}

// shortExcerpt copies the opening sentences and stops at a word boundary.
func shortExcerpt(raw string, sentences, maxChars int) string {
	var result []string
	remaining := maxChars
	for _, word := range strings.Fields(feeds.SafeText(raw)) {
		width := utf8.RuneCountInString(word)
		if width > remaining {
			if len(result) == 0 {
				return string([]rune(word)[:maxChars]) + "…"
			}
			return strings.Join(result, " ") + "…"
		}
		result = append(result, word)
		remaining -= width + 1
		if endsSentence(word) {
			sentences--
			if sentences == 0 {
				break
			}
		}
	}
	return strings.Join(result, " ")
}

func endsSentence(word string) bool {
	token := strings.TrimRight(word, "\"'”’)]}")
	if token == "" || !strings.ContainsRune(".!?。！？", lastRune(token)) {
		return false
	}
	switch strings.ToLower(token) {
	case "mr.", "mrs.", "ms.", "dr.", "vs.", "al.", "e.g.", "i.e.", "etc.", "fig.", "no.":
		return false
	}
	return true
}

func lastRune(value string) rune {
	r, _ := utf8.DecodeLastRuneInString(value)
	return r
}

func (m model) articleDetails(article feeds.Entry, words language, width int) []string {
	var lines []string
	add := func(text string) { lines = append(lines, wrap(text, width)...) }
	add(feeds.SafeText(article.Source.Name))
	if !article.Date.IsZero() {
		add(fmt.Sprintf(words.published, article.Date.UTC().Format("2006-01-02")))
	}
	if paper := article.Paper; paper != nil {
		meta := words.preprint
		if paper.Version > 0 {
			meta += " · " + fmt.Sprintf(words.revision, paper.Version)
			if !paper.Updated.IsZero() && paper.Version > 1 {
				meta += " · " + paper.Updated.UTC().Format("2006-01-02")
			}
		}
		add(meta)
		if len(paper.Authors) > 0 {
			add(words.authors + " · " + feeds.SafeText(paper.AuthorsSource))
			add(feeds.SafeText(strings.Join(paper.Authors, ", ")))
		}
		if len(paper.Categories) > 0 {
			add(words.subjects + " · " + feeds.SafeText(strings.Join(paper.Categories, ", ")))
		}
		if paper.HuggingFace != nil {
			add(fmt.Sprintf(words.hfFeatured, paper.HuggingFace.Votes))
		}
	}
	if len(article.Matches) > 0 {
		add(words.matches + " · " + feeds.SafeText(strings.Join(article.Matches, ", ")))
	}
	lines = append(lines, "")

	state := m.articleRead
	if state.key == feeds.ArticleKey(article) && state.doc.Text != "" {
		switch state.doc.Format {
		case "pdf":
			add(words.pdfText)
		case "feed":
			add(words.feedText)
		default:
			add(words.publicationText)
		}
		lines = append(lines, "")
		return append(lines, state.lines...)
	}
	if state.key == feeds.ArticleKey(article) {
		if state.busy {
			add(words.articleLoading)
		} else if state.failed {
			add(words.articleUnavailable)
		}
		lines = append(lines, "")
	}
	excerpt := feeds.SafeText(article.Excerpt)
	if excerpt == "" {
		excerpt = words.noExcerpt
	} else if article.Paper != nil && article.Paper.AbstractSource != "" {
		add(words.abstract + " · " + feeds.SafeText(article.Paper.AbstractSource))
	} else {
		add(words.sourceExcerpt)
	}
	add(excerpt)
	return lines
}

type sourceLink struct {
	label string
	url   string
}

func sourceLinks(entry feeds.Entry, words language) []sourceLink {
	var links []sourceLink
	seen := make(map[string]bool)
	add := func(label, target string) {
		if feeds.ValidURL(target) && !seen[target] {
			links = append(links, sourceLink{label, target})
			seen[target] = true
		}
	}
	for _, article := range append([]feeds.Entry{entry}, entry.Coverage...) {
		if article.Paper == nil {
			add(article.Source.Name+" · "+words.article, article.URL)
			continue
		}
		paper := article.Paper
		add("arXiv · "+words.preprint, article.URL)
		add("arXiv · PDF", paper.PDF())
		if strings.HasPrefix(paper.DOI, "10.") {
			doi := url.URL{Scheme: "https", Host: "doi.org", Path: "/" + paper.DOI}
			add("DOI · "+paper.DOI, doi.String())
		}
		if hf := paper.HuggingFace; hf != nil {
			if hf.Discussion != "" {
				add("Hugging Face · "+words.discussion, hf.Discussion)
			} else {
				add("Hugging Face · "+words.article, hf.URL)
			}
			add(words.code, hf.Code)
			add(words.project, hf.Project)
		}
	}
	return links
}

func (m model) sourceLines(entry feeds.Entry, words language, width int) ([]string, []int) {
	lines := wrap(words.linkHelp, width)
	lines = append(lines, "")
	positions := make([]int, 0)
	for i, link := range sourceLinks(entry, words) {
		positions = append(positions, len(lines))
		marker := "  "
		if i == m.source {
			marker = "› "
		}
		label := wrap(marker+feeds.SafeText(link.label), width)
		for _, line := range label {
			if i == m.source {
				line = selected.Render(line)
			}
			lines = append(lines, line)
		}
		lines = append(lines, wrap(feeds.SafeText(link.url), width)...)
		lines = append(lines, "")
	}
	return lines, positions
}
