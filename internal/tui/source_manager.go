package tui

import (
	"errors"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
	"github.com/CLMNTGQ/lazysota/internal/reading"
)

type sourceMode int

const (
	sourcesClosed sourceMode = iota
	sourcesList
	sourceAddress
	sourceSearching
	sourcePreview
	sourceRemove
)

var sourceCategories = [...]feeds.Category{feeds.News, feeds.Technology, feeds.Papers}

type sourceManager struct {
	mode     sourceMode
	selected int
	draft    []rune
	request  int
	preview  feeds.Preview
	category int
	problem  string
	remove   feeds.Source
}

type sourceDiscovery struct {
	request int
	preview feeds.Preview
	err     error
}

func (m *model) handleSourceKey(msg tea.KeyMsg) tea.Cmd {
	manager := &m.sourceManager
	words := sourceWords[m.locale]
	key := msg.String()
	if key == "esc" {
		if manager.mode == sourcesList {
			manager.mode = sourcesClosed
		} else {
			manager.mode = sourcesList
		}
		manager.problem = ""
		return nil
	}

	switch manager.mode {
	case sourceAddress:
		if key == "enter" {
			address := strings.TrimSpace(string(manager.draft))
			if address == "" {
				manager.problem = words.invalid
				return nil
			}
			manager.mode, manager.problem = sourceSearching, ""
			manager.request++
			request := manager.request
			ctx := m.ctx
			return func() tea.Msg {
				preview, err := feeds.Discover(ctx, address)
				return sourceDiscovery{request, preview, err}
			}
		}
		manager.draft = editDraft(manager.draft, msg, 2048)
	case sourcePreview:
		switch key {
		case "tab", "down", "right":
			manager.category = (manager.category + 1) % len(sourceCategories)
		case "shift+tab", "up", "left":
			manager.category = (manager.category + len(sourceCategories) - 1) % len(sourceCategories)
		case "enter":
			source := manager.preview.Source
			source.Category = sourceCategories[manager.category]
			return m.addSource(source)
		}
	case sourceRemove:
		if key == "enter" {
			return m.toggleSource(manager.remove, true)
		}
	case sourcesList:
		sources := m.profile.ConfiguredSources()
		switch key {
		case "S", "q":
			manager.mode = sourcesClosed
		case "?":
			m.helpOpen, m.helpOffset = true, 0
		case "up", "k":
			manager.selected = max(0, manager.selected-1)
		case "down", "j":
			manager.selected = min(manager.selected+1, max(0, len(sources)-1))
		case "a":
			manager.mode, manager.draft, manager.problem = sourceAddress, nil, ""
		case "r":
			return m.refreshSources()
		case " ", "space", "d":
			if len(sources) > 0 {
				source := sources[min(manager.selected, len(sources)-1)].Source
				if key == "d" {
					manager.mode, manager.remove = sourceRemove, source
					return nil
				}
				return m.toggleSource(source, false)
			}
		}
	}
	return nil
}

func (m *model) finishDiscovery(msg sourceDiscovery) {
	manager := &m.sourceManager
	if manager.mode != sourceSearching || msg.request != manager.request {
		return
	}
	words := sourceWords[m.locale]
	if msg.err != nil {
		manager.mode = sourceAddress
		manager.problem = words.noFeed
		if errors.Is(msg.err, feeds.ErrSourceURL) {
			manager.problem = words.invalid
		}
		return
	}
	manager.mode, manager.preview, manager.category = sourcePreview, msg.preview, 1
	for i, category := range sourceCategories {
		if msg.preview.Source.Category == category {
			manager.category = i
			break
		}
	}
}

func (m *model) addSource(source feeds.Source) tea.Cmd {
	added := false
	if !m.updateReading(func(state *reading.State) {
		for _, entry := range m.profile.WithSourcePreferences(state.Sources).ConfiguredSources() {
			if entry.Source.URL == source.URL {
				return
			}
		}
		state.Sources[source.URL] = feeds.SourcePreference{Source: source}
		added = true
	}) {
		m.sourceManager.problem = sourceWords[m.locale].saveError
		return nil
	}
	if !added {
		m.sourceManager.problem = sourceWords[m.locale].duplicate
		return nil
	}
	for i, entry := range m.profile.ConfiguredSources() {
		if entry.Source.URL == source.URL {
			m.sourceManager.selected = i
			break
		}
	}
	m.sourceManager.mode, m.sourceManager.problem = sourcesList, ""
	m.refreshLists()
	return m.refreshSources()
}

func (m *model) toggleSource(source feeds.Source, remove bool) tea.Cmd {
	resume := false
	if !m.updateReading(func(state *reading.State) {
		entry, exists := state.Sources[source.URL]
		if !exists {
			entry = feeds.SourcePreference{Source: source}
		}
		if remove {
			if m.profile.IsDefaultSource(source.URL) {
				entry.Removed = true
				state.Sources[source.URL] = entry
			} else {
				delete(state.Sources, source.URL)
			}
			return
		}
		if !entry.Removed {
			entry.Paused = !entry.Paused
			state.Sources[source.URL] = entry
			resume = !entry.Paused
		}
	}) {
		m.sourceManager.mode, m.sourceManager.problem = sourcesList, sourceWords[m.locale].saveError
		return nil
	}
	m.sourceManager.mode, m.sourceManager.problem = sourcesList, ""
	m.sourceManager.selected = min(m.sourceManager.selected, max(0, len(m.profile.ConfiguredSources())-1))
	m.refreshLists()
	if resume {
		return m.refreshSources()
	}
	return nil
}

func (m *model) refreshSources() tea.Cmd {
	if m.refreshing {
		m.refreshPending = true
		return nil
	}
	m.refreshing = true
	return m.refresh
}
