package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m model) helpLines(words language) []string {
	var lines []string
	width := m.helpWidth() - 4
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

func (m model) helpWidth() int {
	return min(m.width-4, max(52, min(84, m.width*2/3)))
}

func (m model) helpRows(lines []string) int {
	return min(len(lines), max(1, m.panelRows()-2))
}

func (m model) helpOverlay(content string, words language) string {
	lines := m.helpLines(words)
	rows, width := m.helpRows(lines), m.helpWidth()
	start := min(m.helpOffset, max(0, len(lines)-rows))
	end := min(start+rows, len(lines))
	title := words.helpTitle
	if len(lines) > rows {
		numbered := fmt.Sprintf("%s · %d–%d/%d", title, start+1, end, len(lines))
		if ansi.StringWidth(numbered) <= width-4 {
			title = numbered
		}
	}
	popup := panel(accent.Render(title), lines[start:end], width, rows, true)
	background := strings.Split(content, "\n")
	window := strings.Split(popup, "\n")
	top, left := (len(background)-len(window))/2, (m.width-width)/2
	right := left + width
	for i, line := range window {
		base := background[top+i]
		prefix := ansi.Truncate(base, left, "")
		suffix := ansi.TruncateLeft(base, right, "")
		// A wide glyph cut by an edge leaves a blank cell, so the popup stays aligned.
		before := strings.Repeat(" ", max(0, left-ansi.StringWidth(prefix)))
		after := strings.Repeat(" ", max(0, ansi.StringWidth(base)-right-ansi.StringWidth(suffix)))
		background[top+i] = prefix + "\x1b[0m" + before + line + "\x1b[0m" + after + suffix
	}
	return strings.Join(background, "\n")
}

func (m *model) navigateHelp(key string) {
	lines := m.helpLines(languages[m.locale])
	rows := m.helpRows(lines)
	last := max(0, len(lines)-rows)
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
