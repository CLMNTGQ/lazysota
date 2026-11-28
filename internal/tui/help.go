package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m model) helpLines(words language) []string {
	var lines []string
	width := m.width - 4
	for _, section := range words.shortcuts {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		for _, title := range wrap(section.title, width) {
			lines = append(lines, accent.Render(title))
		}
		for _, binding := range section.bindings {
			key, _, _ := strings.Cut(binding, "  ")
			wrapped := wrap(binding, width)
			if strings.HasPrefix(wrapped[0], key) {
				wrapped[0] = accent.Render(key) + strings.TrimPrefix(wrapped[0], key)
			}
			lines = append(lines, wrapped...)
		}
	}
	return lines
}

func (m model) helpPanel(words language) string {
	lines := m.helpLines(words)
	rows := m.panelRows()
	start := min(m.helpOffset, max(0, len(lines)-rows))
	end := min(start+rows, len(lines))
	title := words.helpTitle
	if len(lines) > rows {
		numbered := fmt.Sprintf("%s · %d–%d/%d", title, start+1, end, len(lines))
		if ansi.StringWidth(numbered) <= m.width-4 {
			title = numbered
		}
	}
	return panel(title, lines[start:end], m.width, rows, true)
}

func (m *model) navigateHelp(key string) {
	rows := m.panelRows()
	last := max(0, len(m.helpLines(languages[m.locale]))-rows)
	offset := min(m.helpOffset, last)
	switch key {
	case "esc", "?", "q":
		m.helpOpen = false
	case "up", "k":
		offset--
	case "down", "j":
		offset++
	case "pgup":
		offset -= rows
	case "pgdown":
		offset += rows
	case "home":
		offset = 0
	case "end":
		offset = last
	}
	m.helpOffset = min(max(0, offset), last)
}
