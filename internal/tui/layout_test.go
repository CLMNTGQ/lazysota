package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
)

func testDashboard() model {
	news := feeds.Source{Name: "The News", Category: feeds.News, URL: "https://news.example/feed"}
	technology := feeds.Source{Name: "Releases", Category: feeds.Technology, URL: "https://tech.example/feed"}
	papers := feeds.Source{Name: "arXiv", Category: feeds.Papers, URL: "https://rss.arxiv.org/rss/cs.AI"}
	var headlines []feeds.Item
	for i := range 10 {
		headlines = append(headlines, feeds.Item{
			Title: fmt.Sprintf("Headline %d", i), Excerpt: "The first sentence. A second sentence. A third sentence.",
			URL: fmt.Sprintf("https://news.example/%d", i),
		})
	}
	m := model{
		locale: "en", version: "0.3.2", width: 122, height: 28,
		profile: feeds.Profile{Name: "Test", Topics: []string{"world models"}, Sources: []feeds.Source{news, technology, papers}},
		snapshot: feeds.Snapshot{BySource: map[string][]feeds.Item{
			news.URL:       headlines,
			technology.URL: {{Title: "New tool", URL: "https://tech.example/release"}},
			papers.URL: {{
				Title: "World models paper", URL: "https://arxiv.org/abs/2611.00001v2",
				Excerpt: "World models matter. Previous approaches use more data. We show that fewer samples suffice. A fourth sentence.",
			}},
		}},
	}
	m.reloadLists()
	return m
}

func press(m model, key tea.KeyMsg) model {
	next, _ := m.Update(key)
	return next.(model)
}

func digit(m model, r rune) model {
	return press(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
}

func TestDashboardKeepsTileSelectionsAndReadingTabs(t *testing.T) {
	m := testDashboard()
	m = digit(m, '2')
	for range 5 {
		m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	offset := m.lists[newsTile].offset
	m = digit(digit(m, '3'), '2')
	if entry, _ := m.current(); entry.Title != "Headline 5" || offset == 0 || m.lists[newsTile].offset != offset {
		t.Fatalf("news selection was lost: %+v", m.lists[newsTile])
	}

	m = digit(m, '4')
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "We show that fewer samples suffice.") || strings.Contains(view, "A fourth sentence.") {
		t.Fatalf("TL;DR should surface an attributed result excerpt: %s", view)
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyRight})
	if !strings.Contains(ansi.Strip(m.View()), "A fourth sentence.") {
		t.Fatal("Details should include the full abstract")
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyRight})
	m = digit(m, 's')
	if link := m.entryLink("o"); link != "https://arxiv.org/pdf/2611.00001v2" {
		t.Fatalf("wrong selected source: %s", link)
	}
	m = press(press(m, tea.KeyMsg{Type: tea.KeyTab}), tea.KeyMsg{Type: tea.KeyTab})
	if m.paperMode != feeds.ForYou || m.tab != sourcesTab {
		t.Fatal("paper sorting must stay independent of the reading tabs")
	}
}

func TestDashboardFitsTerminalAndOpensCompactReading(t *testing.T) {
	m := testDashboard()
	m.profile.Name = "A long profile name that should never hide the version"
	for _, size := range [][2]int{{122, 28}, {80, 24}, {72, 19}, {71, 19}, {110, 18}, {60, 24}, {60, 14}, {25, 9}} {
		m.width, m.height = size[0], size[1]
		for _, locale := range []string{"en", "fr"} {
			m.locale = locale
			for _, reading := range []bool{false, true} {
				m.detailOnly = reading
				view := m.View()
				if !reading || m.splitLayout() {
					screen := ansi.Strip(view)
					for i, label := range languages[locale].categories {
						if !strings.Contains(screen, fmt.Sprintf("%d %s", i+1, label)) {
							t.Fatalf("%v %s layout is missing tile %q", size, locale, label)
						}
					}
				}
				lines := strings.Split(view, "\n")
				if !strings.HasSuffix(ansi.Strip(lines[0]), "v"+m.version) {
					t.Fatalf("%v %s layout hides the version: %q", size, locale, lines[0])
				}
				if len(lines) != m.height {
					t.Fatalf("%v %s layout has %d rows", size, locale, len(lines))
				}
				for _, line := range lines {
					if ansi.StringWidth(line) > m.width {
						t.Fatalf("%v %s layout overflow: %q", size, locale, line)
					}
				}
			}
		}
	}

	m.width, m.height, m.locale, m.detailOnly = 80, 24, "en", false
	if !m.splitLayout() || !strings.Contains(ansi.Strip(m.View()), "TL;DR") {
		t.Fatal("an 80x24 terminal must show the dashboard and reading pane together")
	}
	resized, _ := m.Update(tea.WindowSizeMsg{Width: 60, Height: 24})
	m = resized.(model)
	if strings.Contains(ansi.Strip(m.View()), "TL;DR") {
		t.Fatal("a narrow terminal must show the dashboard before opening a reading pane")
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.detailOnly || !strings.Contains(m.View(), "Source excerpt") {
		t.Fatal("Enter must open the reading pane on a compact terminal")
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.detailOnly {
		t.Fatal("Esc must return to the compact dashboard")
	}
}

func TestShortcutMenuOpensScrollsAndReturnsToReading(t *testing.T) {
	m := testDashboard()
	m.width, m.height = 60, 12
	m = digit(m, '2')
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	m = digit(m, '?')
	if !m.helpOpen || !strings.Contains(ansi.Strip(m.View()), "Keyboard shortcuts") {
		t.Fatal("question mark must open the shortcut menu from compact reading")
	}
	for range len(m.helpLines(languages["en"])) {
		m = press(m, tea.KeyMsg{Type: tea.KeyPgDown})
	}
	bottom := m.helpOffset
	lines := m.helpLines(languages["en"])
	if bottom != len(lines)-m.helpRows(lines) ||
		!strings.Contains(ansi.Strip(m.View()), "Ctrl+C") {
		t.Fatal("paging down must stop at the last shortcuts")
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyUp})
	if m.helpOffset != bottom-1 {
		t.Fatal("the first up key must scroll back from the bottom")
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyHome})
	if m.helpOffset != 0 {
		t.Fatal("Home must return to the first shortcuts")
	}
	m = digit(m, '?')
	if m.helpOpen || !m.detailOnly || m.tile != newsTile {
		t.Fatal("closing help must restore the previous reading view")
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyEsc})
	m = digit(m, '?')
	m = press(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.helpOpen || m.detailOnly {
		t.Fatal("Escape must close the menu without opening an item")
	}
}

func TestShortcutOverlayKeepsDashboardVisible(t *testing.T) {
	m := testDashboard()
	m.width, m.height = 130, 32
	before := ansi.Strip(m.View())
	menu := digit(m, '?')
	rows := strings.Split(ansi.Strip(menu.View()), "\n")
	if len(rows) != m.height || !strings.Contains(strings.Join(rows, "\n"), "1 Briefing") {
		t.Fatal("the help overlay should keep the dashboard visible")
	}
	for _, row := range rows {
		if ansi.StringWidth(row) > m.width {
			t.Fatal("the overlay exceeds the terminal width")
		}
	}
	for _, row := range rows {
		if strings.Contains(row, "Keyboard shortcuts") {
			left := (m.width - menu.helpWidth()) / 2
			if ansi.StringWidth(strings.SplitN(row, "Keyboard shortcuts", 2)[0]) != left+2 {
				t.Fatal("the shortcut popup is not horizontally centered")
			}
		}
	}
	if restored := ansi.Strip(digit(menu, '?').View()); restored != before {
		t.Fatal("closing the overlay should restore the original view")
	}
}
