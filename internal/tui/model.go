package tui

import (
	"context"
	"os/exec"
	"runtime"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
	"github.com/CLMNTGQ/lazysota/internal/reading"
)

const (
	briefingTile = iota
	newsTile
	technologyTile
	papersTile
	tileCount
)

const (
	tldrTab = iota
	detailsTab
	sourcesTab
	readingTabCount
)

type itemList struct {
	entries  []feeds.Entry
	selected int
	offset   int
}

func (l itemList) current() (feeds.Entry, bool) {
	if l.selected < len(l.entries) {
		return l.entries[l.selected], true
	}
	return feeds.Entry{}, false
}

func (l *itemList) replace(entries []feeds.Entry) {
	old, ok := l.current()
	l.entries = entries
	l.selected = min(l.selected, max(0, len(entries)-1))
	if ok {
		for i, entry := range entries {
			if entry.Key() == old.Key() {
				l.selected = i
				return
			}
		}
	}
}

func (l itemList) visibleOffset(rows int) int {
	offset := min(l.offset, max(0, len(l.entries)-rows))
	return max(min(offset, l.selected), l.selected-rows+1)
}

type model struct {
	ctx        context.Context
	profile    feeds.Profile
	cachePath  string
	snapshot   feeds.Snapshot
	lists      [papersTile + int(feeds.PaperModeCount)]itemList
	locale     string
	version    string
	tile       int
	tab        int
	scroll     int
	source     int
	detailOnly bool
	width      int
	height     int
	refreshing bool
	failed     int
	feedCount  int
	paperMode  feeds.PaperMode
	cacheError bool
	openError  bool

	store          reading.Store
	reading        reading.State
	since          time.Time
	newItems       [tileCount]int
	readingError   bool
	overrideTopics bool
	filter         listFilter
	topicsOnly     bool
	query          string
	editor         editorMode
	draft          []rune
	helpOpen       bool
	helpOffset     int
	sourceManager  sourceManager
	refreshPending bool
	articleRead    articleRead
	articleGroup   string
	articleIndex   int
}

func New(ctx context.Context, profile feeds.Profile, locale, version string, overrideTopics bool) tea.Model {
	path, pathErr := feeds.CachePath(profile)
	snapshot, readErr := feeds.LoadCache(path)
	store, stateErr := reading.ForProfile(path)
	m := model{
		ctx: ctx, profile: profile, locale: locale, version: version, cachePath: path, snapshot: snapshot,
		refreshing: true, cacheError: pathErr != nil || readErr != nil,
		store: store, readingError: stateErr != nil, overrideTopics: overrideTopics,
	}
	if stateErr == nil {
		m.updateReading(func(state *reading.State) {
			m.since = state.BeginVisit(snapshot.Entries(profile.WithSourcePreferences(state.Sources), ""), snapshot.LastSync, time.Now())
		})
	}
	m.reloadLists()
	return m
}

func (m model) Init() tea.Cmd { return m.refresh }

func (m model) refresh() tea.Msg {
	return feeds.Refresh(m.ctx, m.profile, m.snapshot, m.cachePath)
}

type browserResult struct{ err error }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	if load := next.prepareArticle(); load != nil {
		if cmd != nil {
			return next, tea.Batch(cmd, load)
		}
		return next, load
	}
	return next, cmd
}

func (m model) update(msg tea.Msg) (model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		wasSplit := m.splitLayout()
		m.width, m.height = msg.Width, msg.Height
		if wasSplit && !m.splitLayout() {
			m.detailOnly = false
		}
		m.scroll = 0
	case feeds.Result:
		previousArticle, _, _ := m.detailsEntry()
		m.snapshot, m.failed, m.feedCount, m.refreshing = msg.Snapshot, msg.Failed, msg.Total, false
		if msg.Total > 0 {
			m.cacheError = m.cachePath == "" || msg.CacheError != nil
		}
		if msg.Failed < msg.Total {
			m.updateReading(func(state *reading.State) {
				state.Observe(m.snapshot.Entries(m.profile.WithSourcePreferences(state.Sources), ""), time.Now())
			})
		}
		m.reloadLists()
		currentArticle, _, _ := m.detailsEntry()
		if !m.detailsVisible() || feeds.ArticleKey(previousArticle) != feeds.ArticleKey(currentArticle) {
			m.resetReading()
		}
		if m.refreshPending {
			m.refreshPending, m.refreshing = false, true
			return m, m.refresh
		}
	case articleLoaded:
		m.receiveArticle(msg)
	case sourceDiscovery:
		m.finishDiscovery(msg)
	case browserResult:
		m.openError = msg.err != nil
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		if m.editor != noEditor {
			m.edit(msg)
			return m, nil
		}
		if m.helpOpen {
			m.navigateHelp(msg.String())
			return m, nil
		}
		if m.sourceManager.mode != sourcesClosed {
			cmd := m.handleSourceKey(msg)
			return m, cmd
		}
		switch key := msg.String(); key {
		case "S":
			m.sourceManager.mode, m.sourceManager.selected = sourcesList, 0
			m.sourceManager.problem = ""
		case "q":
			return m, tea.Quit
		case "?":
			m.helpOpen, m.helpOffset = true, 0
		case "u":
			m.switchFilter(unreadItems)
		case "v":
			m.switchFilter(savedItems)
		case "m", "b":
			m.editEntry(key)
		case "f":
			m.topicsOnly = !m.topicsOnly
			m.refreshLists()
		case "/":
			m.editor, m.draft = searchEditor, []rune(m.query)
		case "t":
			m.openTopics()
		case "1", "2", "3", "4":
			m.tile = int(key[0] - '1')
			m.detailOnly = false
			m.resetReading()
		case "tab", "shift+tab":
			if m.tile == papersTile && m.filter != savedItems {
				delta := feeds.PaperMode(1)
				if key == "shift+tab" {
					delta = -1
				}
				m.paperMode = (m.paperMode + delta + feeds.PaperModeCount) % feeds.PaperModeCount
				m.resetReading()
			}
		case "left", "right":
			if m.splitLayout() || m.detailOnly {
				delta := 1
				if key == "left" {
					delta = -1
				}
				m.tab = (m.tab + delta + readingTabCount) % readingTabCount
				m.resetReading()
			}
		case "up", "k":
			m.move(-1)
		case "down", "j":
			m.move(1)
		case "[", "]":
			if m.detailsVisible() {
				m.cycleArticle(key)
			}
		case "R":
			if m.detailsVisible() {
				m.articleRead.retry = true
				m.scroll = 0
			}
		case "home", "end":
			if m.detailsVisible() {
				m.scroll = 0
				if key == "end" {
					m.scrollDetail(len(m.detailLines(m.detailWidth())))
				}
			}
		case "pgup":
			m.scrollDetail(-m.panelRows())
		case "pgdown":
			m.scrollDetail(m.panelRows())
		case "enter":
			if _, ok := m.current(); !m.splitLayout() && ok {
				m.detailOnly = !m.detailOnly
				m.resetReading()
			}
		case "esc":
			m.detailOnly = false
			m.resetReading()
		case "s":
			if m.tab == sourcesTab && (m.splitLayout() || m.detailOnly) {
				m.nextSource()
			}
		case "l":
			if m.locale == "fr" {
				m.locale = "en"
			} else {
				m.locale = "fr"
			}
			m.resetReading()
		case "r":
			if !m.refreshing {
				m.refreshing = true
				return m, m.refresh
			}
		case "o", "c", "p", "d":
			if link := m.entryLink(key); feeds.ValidURL(link) {
				m.openError = false
				return m, func() tea.Msg { return browserResult{openURL(m.ctx, link)} }
			}
		}
	}
	return m, nil
}

func (m model) listIndex(tile int) int {
	if tile == papersTile {
		return papersTile + int(m.paperMode)
	}
	return tile
}

func (m model) current() (feeds.Entry, bool) {
	return m.lists[m.listIndex(m.tile)].current()
}

func (m *model) resetReading() {
	m.scroll, m.source = 0, 0
}

func (m *model) move(delta int) {
	if !m.splitLayout() && m.detailOnly {
		m.scrollDetail(delta)
		return
	}
	list := &m.lists[m.listIndex(m.tile)]
	if len(list.entries) > 0 {
		list.selected = min(max(0, list.selected+delta), len(list.entries)-1)
		list.offset = list.visibleOffset(m.listRows(m.tile))
		m.resetReading()
	}
}

func (m *model) scrollDetail(delta int) {
	lines := m.detailLines(m.detailWidth())
	m.scroll = min(max(0, m.scroll+delta), max(0, len(lines)-m.panelRows()))
}

func (m *model) nextSource() {
	entry, ok := m.current()
	if !ok {
		return
	}
	links := sourceLinks(entry, languages[m.locale])
	if len(links) == 0 {
		return
	}
	m.source = (m.source + 1) % len(links)
	width := m.detailWidth()
	_, positions := m.sourceLines(entry, languages[m.locale], width)
	m.scroll = positions[m.source] + len(wrap(feeds.SafeText(entry.Title), width)) + 1
}

func (m model) entryLink(key string) string {
	entry, ok := m.current()
	if !ok {
		return ""
	}
	if m.detailsVisible() {
		entry, _, _ = m.detailsEntry()
	}
	if key == "o" {
		if m.tab == sourcesTab && (m.splitLayout() || m.detailOnly) {
			links := sourceLinks(entry, languages[m.locale])
			if m.source < len(links) {
				return links[m.source].url
			}
		}
		return entry.URL
	}
	if entry.Paper == nil || entry.Paper.HuggingFace == nil {
		return ""
	}
	hf := entry.Paper.HuggingFace
	switch key {
	case "c":
		return hf.Code
	case "p":
		return hf.Project
	case "d":
		if hf.Discussion != "" {
			return hf.Discussion
		}
		return hf.URL
	}
	return ""
}

func openURL(ctx context.Context, url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.CommandContext(ctx, "open", url).Run()
	case "windows":
		return exec.CommandContext(ctx, "rundll32", "url.dll,FileProtocolHandler", url).Run()
	default:
		return exec.CommandContext(ctx, "xdg-open", url).Run()
	}
}
