package tui

import (
	"slices"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
	"github.com/CLMNTGQ/lazysota/internal/reading"
)

type listFilter int

const (
	allItems listFilter = iota
	unreadItems
	savedItems
)

type editorMode int

const (
	noEditor editorMode = iota
	searchEditor
	topicsEditor
)

func (m *model) updateReading(edit func(*reading.State)) bool {
	state, err := m.store.Update(m.ctx, edit)
	m.readingError = err != nil
	if err != nil {
		return false
	}
	m.reading = state
	if !m.overrideTopics && state.Topics != nil {
		m.profile.Topics = *state.Topics
	}
	return true
}

func (m *model) reloadLists() {
	briefing := m.snapshot.Briefing(m.profile)
	news := m.snapshot.Entries(m.profile, feeds.News)
	technology := m.snapshot.Entries(m.profile, feeds.Technology)
	papers := m.snapshot.Entries(m.profile, feeds.Papers)
	for tile, entries := range [tileCount][]feeds.Entry{briefing, news, technology, papers} {
		m.newItems[tile] = 0
		for _, entry := range entries {
			if m.reading.NewUnread(entry, m.since) {
				m.newItems[tile]++
			}
		}
	}
	if m.filter == savedItems {
		m.lists[briefingTile].replace(m.filtered(m.reading.SavedEntries("")))
		m.lists[newsTile].replace(m.filtered(m.reading.SavedEntries(feeds.News)))
		m.lists[technologyTile].replace(m.filtered(m.reading.SavedEntries(feeds.Technology)))
		m.lists[m.listIndex(papersTile)].replace(m.filtered(m.reading.SavedEntries(feeds.Papers)))
		return
	}
	m.lists[briefingTile].replace(m.filtered(briefing))
	m.lists[newsTile].replace(m.filtered(news))
	m.lists[technologyTile].replace(m.filtered(technology))
	m.lists[papersTile].replace(m.filtered(papers))
	for mode := feeds.Trending; mode < feeds.PaperModeCount; mode++ {
		m.lists[papersTile+int(mode)].replace(m.filtered(m.snapshot.Papers(m.profile, mode)))
	}
}

func (m model) filtered(entries []feeds.Entry) []feeds.Entry {
	if m.filter == unreadItems {
		entries = slices.DeleteFunc(entries, func(entry feeds.Entry) bool { return !m.reading.Unread(entry) })
	}
	if m.topicsOnly {
		entries = feeds.MatchTopics(entries, m.profile.Topics)
	}
	return feeds.Search(entries, m.query)
}

func (m *model) refreshLists() {
	m.reloadLists()
	m.resetReading()
	if _, ok := m.current(); !ok {
		m.detailOnly = false
	}
}

func (m *model) switchFilter(filter listFilter) {
	if m.filter == filter {
		m.filter = allItems
	} else {
		m.filter = filter
	}
	m.detailOnly = false
	m.refreshLists()
}

func (m *model) editEntry(key string) {
	entry, ok := m.current()
	if !ok {
		return
	}
	now := time.Now()
	if m.updateReading(func(state *reading.State) {
		if key == "m" {
			state.SetRead(entry, state.Unread(entry))
		} else {
			state.SetSaved(entry, !state.Saved(entry), now)
		}
	}) {
		m.refreshLists()
	}
}

func (m *model) openTopics() {
	m.editor, m.draft = topicsEditor, []rune(strings.Join(m.profile.Topics, ", "))
}

func (m *model) edit(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		m.editor, m.draft = noEditor, nil
	case tea.KeyCtrlU:
		m.draft = nil
	case tea.KeyBackspace, tea.KeyCtrlH:
		if len(m.draft) > 0 {
			m.draft = m.draft[:len(m.draft)-1]
		}
	case tea.KeyRunes, tea.KeySpace:
		runes := msg.Runes
		if msg.Type == tea.KeySpace && len(runes) == 0 {
			runes = []rune{' '}
		}
		for _, r := range runes {
			if len(m.draft) >= 512 {
				break
			}
			if unicode.IsSpace(r) {
				r = ' '
			}
			if !unicode.IsControl(r) {
				m.draft = append(m.draft, r)
			}
		}
	case tea.KeyEnter:
		value := feeds.SafeText(string(m.draft))
		if m.editor == topicsEditor {
			topics := append([]string{}, feeds.ParseTopics(value)...)
			if !m.updateReading(func(state *reading.State) { state.Topics = &topics }) {
				return
			}
			m.overrideTopics, m.profile.Topics = false, topics
		} else {
			m.query = value
		}
		m.editor, m.draft = noEditor, nil
		m.refreshLists()
	}
}

func (m *model) navigateHelp(key string) {
	switch key {
	case "esc", "?", "q":
		m.helpOpen = false
	case "up", "k":
		m.helpOffset = max(0, m.helpOffset-1)
	case "down", "j":
		m.helpOffset++
	case "pgup":
		m.helpOffset = max(0, m.helpOffset-m.panelRows())
	case "pgdown":
		m.helpOffset += m.panelRows()
	}
}
