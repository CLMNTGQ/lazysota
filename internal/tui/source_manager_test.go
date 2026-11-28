package tui

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
	"github.com/CLMNTGQ/lazysota/internal/reading"
)

func TestSourceManagerKeepsBookmarksWhenRemoving(t *testing.T) {
	m := testDashboard()
	m.ctx = context.Background()
	m.store = reading.Store(filepath.Join(t.TempDir(), "reading.json"))
	source := feeds.Source{Name: "Example", Category: feeds.Technology, URL: "https://example.test/rss/"}
	m = digit(m, 'S')
	if m.sourceManager.mode != sourcesList || !strings.Contains(m.View(), "Manage sources") {
		t.Fatal("S must open the source manager")
	}
	m.addSource(source)
	if items := m.profile.ConfiguredSources(); items[len(items)-1].Source != source {
		t.Fatal("the custom source did not get added")
	}
	entry := feeds.Entry{Item: feeds.Item{Title: "Saved", URL: "https://example.test/post"}, Source: source}
	if !m.updateReading(func(state *reading.State) { state.SetSaved(entry, true, time.Now()) }) {
		t.Fatal("could not save a test entry")
	}
	m = press(m, tea.KeyMsg{Type: tea.KeySpace})
	items := m.profile.ConfiguredSources()
	if !items[len(items)-1].Paused {
		t.Fatal("Space must pause the selected source")
	}
	m = digit(m, 'd')
	if m.sourceManager.mode != sourceRemove {
		t.Fatal("d must show removal confirmation")
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	reloaded, err := m.store.Update(m.ctx, func(*reading.State) {})
	if err != nil || len(reloaded.Sources) != 0 || !reloaded.Saved(entry) {
		t.Fatalf("removal must persist and keep saved items: %+v / %v", reloaded, err)
	}
}
