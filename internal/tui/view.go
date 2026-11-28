package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
)

const wideLayout = 105

var (
	accent   = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)
	muted    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	selected = lipgloss.NewStyle().Bold(true).Reverse(true)
	heading  = lipgloss.NewStyle().Bold(true)
	border   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).Padding(0, 1)
)

func (m model) View() string {
	if m.width == 0 {
		return ""
	}
	words := languages[m.locale]
	if m.width < 25 || m.height < 10 {
		return ansi.Truncate(words.tooSmall, m.width, "…")
	}

	header := accent.Render("LazySOTA") + "  " + feeds.SafeText(m.profile.Name)
	viewTitle := words.categories[m.view]
	if m.inPapers() {
		viewTitle = words.paperModes[m.paperMode]
	}
	if m.width < wideLayout {
		header += "  /  " + viewTitle
	}
	status := m.status(words)
	help := words.help
	height := m.panelHeight()
	var content string
	if m.width >= wideLayout {
		viewsWidth, itemsWidth := 28, (m.width-28)/2
		detailWidth := m.width - viewsWidth - itemsWidth
		content = lipgloss.JoinHorizontal(lipgloss.Top,
			panel(words.views, m.viewLines(words, viewsWidth-4), viewsWidth, height),
			panel(viewTitle, m.itemLines(words, itemsWidth-4, height), itemsWidth, height),
			panel(words.details, m.visibleDetails(detailWidth-4, height), detailWidth, height),
		)
	} else if m.detailOnly {
		help = words.detailHelp
		content = panel(words.details, m.visibleDetails(m.width-4, height), m.width, height)
	} else {
		content = panel(words.items, m.itemLines(words, m.width-4, height), m.width, height)
	}

	if m.inPapers() {
		help = words.paperHelp + "  " + help
	}
	return strings.Join([]string{
		ansi.Truncate(header, m.width, "…"),
		muted.Render(ansi.Truncate(status, m.width, "…")),
		content,
		muted.Render(ansi.Truncate(help, m.width, "…")),
	}, "\n")
}

func (m model) status(words language) string {
	var parts []string
	if m.refreshing {
		parts = append(parts, words.refreshing)
	}
	if !m.snapshot.LastSync.IsZero() {
		parts = append(parts, words.synced+" "+m.snapshot.LastSync.Local().Format("2006-01-02 15:04"))
	}
	if m.failed > 0 {
		parts = append(parts, fmt.Sprintf(words.failed, m.failed, m.feedCount))
	}
	if m.cacheError {
		parts = append(parts, words.cacheError)
	}
	if m.openError {
		parts = append(parts, words.openError)
	}
	if len(parts) == 0 {
		return words.firstSync
	}
	return strings.Join(parts, "  ·  ")
}

func (m model) panelHeight() int {
	return max(1, m.height-6)
}

func (m model) detailWidth() int {
	if m.width >= wideLayout {
		return m.width - 28 - (m.width-28)/2 - 4
	}
	return max(1, m.width-4)
}

func panel(label string, lines []string, width, height int) string {
	header := accent.Render(ansi.Truncate(label, width-4, "…"))
	return border.Width(width - 2).Height(height + 1).Render(header + "\n" + strings.Join(lines, "\n"))
}

func (m model) viewLines(words language, width int) []string {
	lines := make([]string, 0, len(words.categories))
	for i, label := range words.categories {
		line := ansi.Truncate(fmt.Sprintf(" %d %s", i+1, label), width, "…")
		if i == m.view {
			line = selected.Render(line)
		}
		lines = append(lines, line)
	}
	return lines
}

func (m model) itemLines(words language, width, height int) []string {
	if len(m.entries) == 0 {
		message := words.empty
		if m.inPapers() && m.paperMode == feeds.ForYou && len(m.profile.Topics) == 0 {
			message = words.noTopics
		}
		lines := wrap(message, width)
		return lines[:min(height, len(lines))]
	}
	rows := max(1, height/2)
	start := min(max(0, m.selected-rows/2), max(0, len(m.entries)-rows))
	end := min(start+rows, len(m.entries))
	lines := make([]string, 0, 2*rows)
	for i := start; i < end; i++ {
		entry := m.entries[i]
		line := ansi.Truncate("  "+feeds.SafeText(entry.Title), width, "…")
		if i == m.selected {
			line = selected.Render(line)
		}
		source := "  " + feeds.SafeText(entry.Source.Name)
		switch {
		case len(entry.Matches) > 0:
			source = "  " + words.matches + " · " + strings.Join(entry.Matches, ", ")
		case m.inPapers() && m.paperMode == feeds.Trending && entry.Paper != nil && entry.Paper.HuggingFace != nil:
			source = "  " + fmt.Sprintf(words.hfFeatured, entry.Paper.HuggingFace.Votes)
		case !entry.Date.IsZero():
			source += " · " + entry.Date.Local().Format("2006-01-02")
		}
		lines = append(lines, line)
		if len(lines) < height {
			lines = append(lines, muted.Render(ansi.Truncate(source, width, "…")))
		}
	}
	return lines
}

func (m model) visibleDetails(width, height int) []string {
	lines := m.detailLines(width)
	start := min(m.scroll, max(0, len(lines)-height))
	return lines[start:min(start+height, len(lines))]
}

func (m model) detailLines(width int) []string {
	words := languages[m.locale]
	entry, ok := m.current()
	if !ok {
		return wrap(words.selectItem, width)
	}
	lines := wrap(feeds.SafeText(entry.Title), width)
	for i, line := range lines {
		lines[i] = heading.Render(line)
	}
	if entry.Paper != nil {
		return append(lines, paperDetails(entry, words, width)...)
	}
	meta := feeds.SafeText(entry.Source.Name)
	for i, category := range categories[1:] {
		if category == entry.Source.Category {
			meta += " · " + words.categories[i+1]
			break
		}
	}
	excerpt := feeds.SafeText(entry.Excerpt)
	if excerpt == "" {
		excerpt = words.noExcerpt
	}
	lines = append(lines, wrap(meta, width)...)
	lines = append(lines, "")
	lines = append(lines, wrap(excerpt, width)...)
	lines = append(lines, "")
	lines = append(lines, wrap(feeds.SafeText(entry.URL), width)...)
	return lines
}

func paperDetails(entry feeds.Entry, words language, width int) []string {
	paper := entry.Paper
	var lines []string
	add := func(text string) { lines = append(lines, wrap(text, width)...) }
	meta := []string{words.preprint}
	if !entry.Date.IsZero() {
		meta = append(meta, fmt.Sprintf(words.published, entry.Date.UTC().Format("2006-01-02")))
	}
	if paper.Version > 0 {
		revision := fmt.Sprintf(words.revision, paper.Version)
		if !paper.Updated.IsZero() && paper.Version > 1 {
			revision += " · " + paper.Updated.UTC().Format("2006-01-02")
		}
		meta = append(meta, revision)
	}
	add(strings.Join(meta, " · "))

	sourceNames := make([]string, 0, len(entry.Sources))
	for _, source := range entry.Sources {
		sourceNames = append(sourceNames, feeds.SafeText(source.Name))
	}
	add(words.sources + " · " + strings.Join(sourceNames, ", "))
	if len(entry.Matches) > 0 {
		add(words.matches + " · " + feeds.SafeText(strings.Join(entry.Matches, ", ")))
	}
	if len(paper.Authors) > 0 {
		add(words.authors + " · " + feeds.SafeText(paper.AuthorsSource))
		add(feeds.SafeText(strings.Join(paper.Authors, ", ")))
	}
	if len(paper.Categories) > 0 {
		add(words.subjects + " · " + feeds.SafeText(strings.Join(paper.Categories, ", ")))
	}
	if paper.DOI != "" {
		add("DOI · " + feeds.SafeText(paper.DOI))
	}
	if hf := paper.HuggingFace; hf != nil {
		add(fmt.Sprintf(words.hfFeatured, hf.Votes))
		links := []string{words.hubLink}
		if hf.Discussion != "" {
			links[0] = words.discussionLink
		}
		if hf.Code != "" {
			links = append(links, words.codeLink)
		}
		if hf.Project != "" {
			links = append(links, words.projectLink)
		}
		add(strings.Join(links, "  ·  "))
	}

	excerpt := feeds.SafeText(entry.Excerpt)
	lines = append(lines, "")
	if excerpt == "" {
		add(words.noExcerpt)
	} else {
		source := paper.AbstractSource
		if source == "" {
			source = entry.Source.Name
		}
		add(words.abstract + " · " + feeds.SafeText(source))
		add(excerpt)
	}
	lines = append(lines, "")
	add(feeds.SafeText(entry.URL))
	add("PDF · " + feeds.SafeText(paper.PDF()))
	return lines
}

func wrap(value string, width int) []string {
	return strings.Split(ansi.Wrap(value, width, ""), "\n")
}
