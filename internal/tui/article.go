package tui

import (
	"context"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
)

type articleRead struct {
	key     string
	request int
	cancel  context.CancelFunc
	doc     feeds.ArticleText
	lines   []string
	width   int
	busy    bool
	failed  bool
	retry   bool
}

type articleLoaded struct {
	request int
	doc     feeds.ArticleText
	err     error
}

func (m model) detailsVisible() bool {
	return m.tab == detailsTab && (m.splitLayout() || m.detailOnly) &&
		!m.helpOpen && m.editor == noEditor && m.sourceManager.mode == sourcesClosed
}

func (m model) detailsEntry() (feeds.Entry, int, int) {
	entry, ok := m.current()
	if !ok {
		return feeds.Entry{}, 0, 0
	}
	count := len(entry.Coverage) + 1
	if m.articleGroup == entry.Key() && m.articleIndex > 0 && m.articleIndex < count {
		return entry.Coverage[m.articleIndex-1], m.articleIndex, count
	}
	return entry, 0, count
}

func (m *model) cycleArticle(key string) {
	entry, ok := m.current()
	if !ok || len(entry.Coverage) == 0 {
		return
	}
	_, index, count := m.detailsEntry()
	delta := 1
	if key == "[" {
		delta = -1
	}
	m.articleGroup, m.articleIndex = entry.Key(), (index+delta+count)%count
	m.scroll = 0
}

func (m *model) prepareArticle() tea.Cmd {
	if !m.detailsVisible() || m.ctx == nil {
		m.stopArticleLoad()
		return nil
	}
	entry, _, count := m.detailsEntry()
	if count == 0 {
		m.stopArticleLoad()
		return nil
	}
	key := feeds.ArticleKey(entry)
	previous := m.articleRead
	if key == previous.key && !previous.retry {
		if previous.doc.Text != "" && previous.width != m.detailWidth() {
			m.wrapArticle()
		}
		return nil
	}

	m.stopArticleLoad()
	ctx, cancel := context.WithCancel(m.ctx)
	request, cachePath := previous.request+1, m.cachePath
	m.articleRead = articleRead{key: key, request: request, busy: true, cancel: cancel}
	return func() tea.Msg {
		// Avoid fetching each article as the user scrolls quickly through the list.
		timer := time.NewTimer(240 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
		}
		doc, err := feeds.LoadArticle(ctx, entry, cachePath, previous.retry)
		return articleLoaded{request, doc, err}
	}
}

func (m *model) stopArticleLoad() {
	if m.articleRead.cancel != nil {
		m.articleRead.cancel()
		m.articleRead.cancel = nil
		m.articleRead.busy = false
		m.articleRead.key = ""
	}
}

func (m *model) receiveArticle(msg articleLoaded) {
	if msg.request != m.articleRead.request || !m.articleRead.busy {
		return
	}
	m.articleRead.cancel()
	m.articleRead.cancel = nil
	m.articleRead.busy = false
	m.articleRead.failed = msg.err != nil
	m.articleRead.doc = msg.doc
	m.wrapArticle()
}

func (m *model) wrapArticle() {
	width := m.detailWidth()
	m.articleRead.width = width
	m.articleRead.lines = nil
	for _, line := range strings.Split(m.articleRead.doc.Text, "\n") {
		m.articleRead.lines = append(m.articleRead.lines, wrap(line, width)...)
	}
}
