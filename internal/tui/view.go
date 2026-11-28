package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
)

const (
	splitMinWidth   = 72
	framedMinHeight = 19
)

var (
	accent   = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)
	muted    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	selected = lipgloss.NewStyle().Bold(true).Reverse(true)
	heading  = lipgloss.NewStyle().Bold(true)
	frame    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
)

func (m model) View() string {
	if m.width == 0 {
		return ""
	}
	words := languages[m.locale]
	if m.width < 25 || m.height < 9 {
		return ansi.Truncate(words.tooSmall, m.width, "…")
	}

	header := accent.Render("LazySOTA") + "  " + feeds.SafeText(m.profile.Name)
	help := words.help
	var content string
	switch {
	case m.editor != noEditor:
		content, help = m.editorPanel(words), words.editorHelp
	case m.helpOpen:
		content, help = m.helpPanel(words), words.closeHelp
	case m.splitLayout():
		width := m.leftWidth()
		content = lipgloss.JoinHorizontal(lipgloss.Top, m.framedDashboard(words, width), m.readingPanel(words, m.width-width))
	case m.detailOnly:
		header += "  /  " + m.tileTitle(m.tile, words)
		help = words.detailHelp
		content = m.readingPanel(words, m.width)
	default:
		help = words.listHelp
		if m.height >= framedMinHeight {
			content = m.framedDashboard(words, m.width)
		} else {
			content = m.shortDashboard(words)
		}
	}

	if m.tile == papersTile && m.filter != savedItems && m.editor == noEditor && !m.helpOpen {
		help = words.paperHelp + "  " + help
	}
	return strings.Join([]string{
		m.headerLine(header),
		muted.Render(ansi.Truncate(m.status(words), m.width, "…")),
		content,
		muted.Render(ansi.Truncate(help, m.width, "…")),
	}, "\n")
}

func (m model) headerLine(title string) string {
	version := "v" + m.version
	title = ansi.Truncate(title, m.width-len(version)-2, "…")
	gap := m.width - ansi.StringWidth(title) - len(version)
	return title + strings.Repeat(" ", gap) + muted.Render(version)
}

func (m model) framedDashboard(words language, width int) string {
	tiles := make([]string, 0, tileCount)
	for tile := range tileCount {
		rows := m.tileRows(tile)
		title := fmt.Sprintf("%d %s", tile+1, m.tileTitle(tile, words))
		tiles = append(tiles, panel(title, m.itemLines(tile, words, width-4, rows), width, rows, tile == m.tile))
	}
	return lipgloss.JoinVertical(lipgloss.Left, tiles...)
}

func (m model) shortDashboard(words language) string {
	lines := make([]string, 0, m.height-3)
	for tile := range tileCount {
		rows := m.sectionRows(tile)
		title := fmt.Sprintf("%d %s", tile+1, m.tileTitle(tile, words))
		items := m.itemLines(tile, words, m.width, m.tileRows(tile))
		if rows == 1 {
			lines = append(lines, ansi.Truncate(title+"  "+items[0], m.width, "…"))
			continue
		}
		lines = append(lines, ansi.Truncate(title, m.width, "…"))
		lines = append(lines, items...)
		for i := len(items) + 1; i < rows; i++ {
			lines = append(lines, "")
		}
	}
	return strings.Join(lines, "\n")
}

func (m model) editorPanel(words language) string {
	title, hint := words.search, words.searchHint
	if m.editor == topicsEditor {
		title, hint = words.topics, words.topicsHint
	}
	width, rows := m.width-4, m.panelRows()
	draft := string(m.draft)
	if cut := ansi.StringWidth(draft) - width + 2; cut > 0 {
		draft = ansi.TruncateLeft(draft, cut+1, "…")
	}
	lines := []string{draft + "▏", ""}
	lines = append(lines, wrap(hint, width)...)
	return panel(title, lines[:min(rows, len(lines))], m.width, rows, true)
}

func (m model) helpPanel(words language) string {
	var lines []string
	for _, shortcut := range words.shortcuts {
		lines = append(lines, wrap(shortcut, m.width-4)...)
	}
	rows := m.panelRows()
	start := min(m.helpOffset, max(0, len(lines)-rows))
	return panel(words.helpTitle, lines[start:min(start+rows, len(lines))], m.width, rows, true)
}

func (m model) status(words language) string {
	var parts []string
	if m.readingError {
		parts = append(parts, words.readingError)
	}
	switch m.filter {
	case unreadItems:
		parts = append(parts, words.unread)
	case savedItems:
		parts = append(parts, words.saved)
	}
	if m.topicsOnly {
		parts = append(parts, words.topics)
	}
	if m.query != "" {
		parts = append(parts, words.search+" “"+m.query+"”")
	}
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

func (m model) splitLayout() bool {
	return m.width >= splitMinWidth && m.height >= framedMinHeight
}

func (m model) leftWidth() int {
	return max(30, m.width*36/100)
}

func (m model) panelRows() int {
	return max(1, m.height-6)
}

func (m model) sectionRows(tile int) int {
	rows := m.height - 3
	if m.height >= framedMinHeight {
		rows -= tileCount * 3
	}
	extra := 0
	if tile < rows%tileCount {
		extra = 1
	}
	return rows/tileCount + extra
}

func (m model) tileRows(tile int) int {
	rows := m.sectionRows(tile)
	if m.height < framedMinHeight {
		rows--
	}
	return max(1, rows)
}

func (m model) listRows(tile int) int {
	rows := m.tileRows(tile)
	if tile != briefingTile && rows >= 4 {
		return rows - 1
	}
	return rows
}

func (m model) detailWidth() int {
	if m.splitLayout() {
		return m.width - m.leftWidth() - 4
	}
	return max(1, m.width-4)
}

func panel(title string, lines []string, width, rows int, active bool) string {
	style := frame.BorderForeground(lipgloss.Color("8"))
	if active {
		style = style.BorderForeground(lipgloss.Color("6"))
	}
	title = ansi.Truncate(title, width-4, "…")
	return style.Width(width - 2).Height(rows + 1).Render(title + "\n" + strings.Join(lines, "\n"))
}

func (m model) tileTitle(tile int, words language) string {
	title := words.categories[tile]
	if m.filter != savedItems && m.newItems[tile] > 0 {
		title += fmt.Sprintf(" +%d", m.newItems[tile])
	}
	if tile == papersTile && m.filter != savedItems {
		title += " · " + words.paperModes[m.paperMode]
	}
	if tile == m.tile {
		return accent.Render(title)
	}
	return heading.Render(title)
}

func (m model) itemLines(tile int, words language, width, height int) []string {
	list := m.lists[m.listIndex(tile)]
	if len(list.entries) == 0 {
		message := words.empty
		if (m.topicsOnly || tile == papersTile && m.filter != savedItems && m.paperMode == feeds.ForYou) && len(m.profile.Topics) == 0 {
			message = words.noTopics
		}
		lines := wrap(message, width)
		return lines[:min(height, len(lines))]
	}
	rows := m.listRows(tile)
	start := list.visibleOffset(rows)
	end := min(start+rows, len(list.entries))
	lines := make([]string, 0, height)
	for i := start; i < end; i++ {
		entry := list.entries[i]
		marker := "  "
		if i == list.selected {
			marker = "› "
		}
		if m.reading.Saved(entry) {
			marker += "★ "
		}
		if m.reading.NewUnread(entry, m.since) {
			marker += "+ "
		} else if m.reading.Unread(entry) {
			marker += "• "
		}
		suffix := ""
		if len(entry.Coverage) > 0 {
			suffix = fmt.Sprintf(" +%d", len(entry.Coverage))
		}
		line := ansi.Truncate(marker+feeds.SafeText(entry.Title), max(1, width-ansi.StringWidth(suffix)), "…") + suffix
		line = ansi.Truncate(line, width, "…")
		if i == list.selected && tile == m.tile {
			line = selected.Render(line)
		}
		lines = append(lines, line)
	}
	if rows < height {
		entry, _ := list.current()
		source := feeds.SafeText(entry.Source.Name)
		switch {
		case len(entry.Matches) > 0:
			source = words.matches + " · " + strings.Join(entry.Matches, ", ")
		case tile == papersTile && m.paperMode == feeds.Trending && entry.Paper != nil && entry.Paper.HuggingFace != nil:
			source = fmt.Sprintf(words.hfFeatured, entry.Paper.HuggingFace.Votes)
		case !entry.Date.IsZero():
			source = entry.Date.UTC().Format("01-02") + " · " + source
		}
		lines = append(lines, muted.Render(ansi.Truncate(source, width, "…")))
	}
	return lines
}

func (m model) readingPanel(words language, width int) string {
	tabs := make([]string, 0, readingTabCount)
	for i, name := range words.tabs {
		if i == m.tab {
			name = selected.Render(" " + name + " ")
		}
		tabs = append(tabs, name)
	}
	lines := m.detailLines(width - 4)
	rows := m.panelRows()
	start := min(m.scroll, max(0, len(lines)-rows))
	title := strings.Join(tabs, " · ")
	if ansi.StringWidth(title) > width-4 {
		title = "‹ " + tabs[m.tab] + " ›"
	}
	return panel(title, lines[start:min(start+rows, len(lines))], width, rows, false)
}

func wrap(value string, width int) []string {
	return strings.Split(ansi.Wrap(value, max(1, width), ""), "\n")
}
