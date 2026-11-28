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
	m.entries = snapshot.Entries(profile, categories[m.view])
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
		current, ok := m.current()
		m.snapshot, m.failed, m.refreshing = msg.Snapshot, msg.Failed, false
		if msg.Failed < len(m.profile.Sources) {
			m.cacheError = m.cachePath == "" || msg.CacheError != nil
		}
		m.entries = m.snapshot.Entries(m.profile, categories[m.view])
		m.selected, m.scroll = 0, 0
		if ok {
			for i, entry := range m.entries {
				if entry.URL == current.URL {
					m.selected = i
					break
				}
			}
		}
	case browserResult:
		m.openError = msg.err != nil
	case tea.KeyMsg:
		switch key := msg.String(); key {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "1", "2", "3", "4":
			m.view = int(key[0] - '1')
			m.entries = m.snapshot.Entries(m.profile, categories[m.view])
			m.selected, m.scroll, m.detailOnly = 0, 0, false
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
		case "o":
			if entry, ok := m.current(); ok && feeds.ValidURL(entry.URL) {
				m.openError = false
				return m, func() tea.Msg { return browserResult{openURL(m.ctx, entry.URL)} }
			}
		}
	}
	return m, nil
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
