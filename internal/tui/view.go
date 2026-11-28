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
	if m.width < wideLayout {
		header += "  /  " + words.categories[m.view]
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
			panel(words.categories[m.view], m.itemLines(words, itemsWidth-4, height), itemsWidth, height),
			panel(words.details, m.visibleDetails(detailWidth-4, height), detailWidth, height),
		)
	} else if m.detailOnly {
		help = words.detailHelp
		content = panel(words.details, m.visibleDetails(m.width-4, height), m.width, height)
	} else {
		content = panel(words.items, m.itemLines(words, m.width-4, height), m.width, height)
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
		parts = append(parts, fmt.Sprintf(words.failed, m.failed, len(m.profile.Sources)))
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
		return []string{ansi.Truncate(words.empty, width, "…")}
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
		if !entry.Date.IsZero() {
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

func wrap(value string, width int) []string {
	return strings.Split(ansi.Wrap(value, width, ""), "\n")
}
