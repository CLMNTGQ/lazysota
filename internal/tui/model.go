package tui

import (
	"context"
	"os/exec"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
)

var categories = [...]feeds.Category{"", feeds.News, feeds.Technology, feeds.Papers}

type model struct {
	ctx        context.Context
	profile    feeds.Profile
	cachePath  string
	snapshot   feeds.Snapshot
	entries    []feeds.Entry
	locale     string
	view       int
	selected   int
	scroll     int
	detailOnly bool
	width      int
	height     int
	refreshing bool
	failed     int
	feedCount  int
	paperMode  feeds.PaperMode
	cacheError bool
	openError  bool
}

func New(ctx context.Context, profile feeds.Profile, locale string) tea.Model {
	path, pathErr := feeds.CachePath(profile)
	snapshot, readErr := feeds.LoadCache(path)
	m := model{
		ctx: ctx, profile: profile, locale: locale, cachePath: path, snapshot: snapshot,
		refreshing: true, cacheError: pathErr != nil || readErr != nil,
	}
	m.reloadEntries(false)
	return m
}

func (m model) Init() tea.Cmd {
	return m.refresh
}

func (m model) refresh() tea.Msg {
	return feeds.Refresh(m.ctx, m.profile, m.snapshot, m.cachePath)
}

type browserResult struct{ err error }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.scroll = 0
	case feeds.Result:
		m.snapshot, m.failed, m.feedCount, m.refreshing = msg.Snapshot, msg.Failed, msg.Total, false
		if msg.Failed < msg.Total {
			m.cacheError = m.cachePath == "" || msg.CacheError != nil
		}
		m.reloadEntries(true)
	case browserResult:
		m.openError = msg.err != nil
	case tea.KeyMsg:
		switch key := msg.String(); key {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "1", "2", "3", "4":
			m.view = int(key[0] - '1')
			m.reloadEntries(false)
		case "tab", "shift+tab":
			if m.inPapers() {
				delta := feeds.PaperMode(1)
				if key == "shift+tab" {
					delta = -1
				}
				m.paperMode = (m.paperMode + delta + feeds.PaperModeCount) % feeds.PaperModeCount
				m.reloadEntries(false)
			}
		case "up", "k":
			m.move(-1)
		case "down", "j":
			m.move(1)
		case "pgup":
			m.scrollDetail(-m.panelHeight())
		case "pgdown":
			m.scrollDetail(m.panelHeight())
		case "enter":
			if m.width < wideLayout && len(m.entries) > 0 {
				m.detailOnly = !m.detailOnly
				m.scroll = 0
			}
		case "esc":
			m.detailOnly = false
			m.scroll = 0
		case "l":
			switch m.locale {
			case "fr":
				m.locale = "en"
			default:
				m.locale = "fr"
			}
			m.scroll = 0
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

func (m model) inPapers() bool {
	return categories[m.view] == feeds.Papers
}

func (m *model) reloadEntries(keepSelection bool) {
	current, ok := m.current()
	m.selected, m.scroll = 0, 0
	if m.inPapers() {
		m.entries = m.snapshot.Papers(m.profile, m.paperMode)
	} else {
		m.entries = m.snapshot.Entries(m.profile, categories[m.view])
	}
	if keepSelection && ok {
		for i, entry := range m.entries {
			if entry.Key() == current.Key() {
				m.selected = i
				return
			}
		}
	}
	m.detailOnly = false
}

func (m model) entryLink(key string) string {
	entry, ok := m.current()
	if !ok {
		return ""
	}
	if key == "o" {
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

func (m model) current() (feeds.Entry, bool) {
	if m.selected < len(m.entries) {
		return m.entries[m.selected], true
	}
	return feeds.Entry{}, false
}

func (m *model) move(delta int) {
	if m.width < wideLayout && m.detailOnly {
		m.scrollDetail(delta)
		return
	}
	if len(m.entries) > 0 {
		m.selected = min(max(0, m.selected+delta), len(m.entries)-1)
		m.scroll = 0
	}
}

func (m *model) scrollDetail(delta int) {
	lines := m.detailLines(m.detailWidth())
	m.scroll = min(max(0, m.scroll+delta), max(0, len(lines)-m.panelHeight()))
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
