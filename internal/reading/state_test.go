package reading

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
)

func TestReadingPersistsAcrossVisitsAndPaperRevisions(t *testing.T) {
	store := Store(filepath.Join(t.TempDir(), "reading.json"))
	ctx := context.Background()
	friday := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	monday := friday.Add(72 * time.Hour)
	paper := feeds.Entry{
		Item:   feeds.Item{Title: "World models", URL: "https://arxiv.org/abs/2611.00001", Paper: &feeds.Paper{ID: "2611.00001", Version: 1}},
		Source: feeds.Source{Category: feeds.Papers},
	}
	update := func(edit func(*State)) State {
		t.Helper()
		state, err := store.Update(ctx, edit)
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	update(func(state *State) {
		state.BeginVisit([]feeds.Entry{paper}, friday.Add(-time.Hour), friday)
		state.SetSaved(paper, true, friday)
		state.SetRead(paper, true)
		topics := []string{"world models"}
		state.Topics = &topics
	})

	var previous time.Time
	offline := update(func(state *State) { previous = state.BeginVisit(nil, time.Time{}, monday) })
	saved := offline.SavedEntries(feeds.Papers)
	if !previous.Equal(friday) || len(saved) != 1 || offline.Unread(saved[0]) ||
		offline.Topics == nil || len(*offline.Topics) != 1 || (*offline.Topics)[0] != "world models" {
		t.Fatalf("the visit, read flag, saved paper, and topics must survive a cache miss: %+v", offline)
	}

	paper.Paper.Version = 2
	revised := update(func(state *State) { state.Observe([]feeds.Entry{paper}, monday.Add(time.Minute)) })
	if !revised.NewUnread(paper, previous) || revised.SavedEntries(feeds.Papers)[0].Paper.Version != 2 {
		t.Fatal("a revision should reappear as new and update the archived bookmark")
	}
	read := update(func(state *State) { state.SetRead(paper, true) })
	if read.NewUnread(paper, previous) || read.Unread(paper) {
		t.Fatal("reading the revision should remove it from both unread counts")
	}
}

func TestUpdatesFromSeparateSessionsDoNotOverwriteEachOther(t *testing.T) {
	store := Store(filepath.Join(t.TempDir(), "reading.json"))
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			entry := feeds.Entry{Item: feeds.Item{URL: fmt.Sprintf("https://example.test/article/%d", i)}}
			if _, err := store.Update(ctx, func(state *State) { state.SetRead(entry, true) }); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	state, err := store.Update(ctx, func(*State) {})
	if err != nil || len(state.Read) != 8 {
		t.Fatalf("concurrent updates lost data: %+v, %v", state, err)
	}
}
