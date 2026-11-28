package reading

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gofrs/flock"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
)

type observation struct {
	Revision int
	At       time.Time
}

type bookmark struct {
	Entry feeds.Entry
	At    time.Time
}

type State struct {
	LastVisit time.Time
	Seen      map[string]observation
	Read      map[string]int
	Bookmarks map[string]bookmark
	Topics    *[]string                         `json:",omitempty"`
	Sources   map[string]feeds.SourcePreference `json:",omitempty"`
}

type Store string

func ForProfile(cachePath string) (Store, error) {
	if cachePath == "" {
		return "", fmt.Errorf("profile identifier unavailable")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	profile := strings.TrimSuffix(filepath.Base(cachePath), ".json")
	return Store(filepath.Join(dir, "lazysota", profile+".reading.json")), nil
}

// Update serializes read-modify-write operations across terminal sessions.
func (s Store) Update(ctx context.Context, edit func(*State)) (State, error) {
	if s == "" {
		return State{}, fmt.Errorf("reading state path unavailable")
	}
	path := string(s)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return State{}, err
	}
	wait, cancel := context.WithTimeout(ctx, 750*time.Millisecond)
	defer cancel()
	lock := flock.New(path + ".lock")
	defer lock.Close()
	locked, err := lock.TryLockContext(wait, 20*time.Millisecond)
	if err != nil {
		return State{}, err
	}
	if !locked {
		return State{}, fmt.Errorf("reading state is locked")
	}

	var state State
	data, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(data, &state); err != nil {
			return State{}, err
		}
	} else if !os.IsNotExist(err) {
		return State{}, err
	}
	state.init()
	edit(&state)

	file, err := os.CreateTemp(dir, ".reading-*.json")
	if err != nil {
		return State{}, err
	}
	defer os.Remove(file.Name())
	writeErr := json.NewEncoder(file).Encode(state)
	closeErr := file.Close()
	if writeErr != nil {
		return State{}, writeErr
	}
	if closeErr != nil {
		return State{}, closeErr
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return State{}, err
	}
	return state, nil
}

func (s *State) init() {
	if s.Sources == nil {
		s.Sources = make(map[string]feeds.SourcePreference)
	}
	if s.Seen == nil {
		s.Seen = make(map[string]observation)
	}
	if s.Read == nil {
		s.Read = make(map[string]int)
	}
	if s.Bookmarks == nil {
		s.Bookmarks = make(map[string]bookmark)
	}
}

func (s *State) BeginVisit(entries []feeds.Entry, cachedAt, now time.Time) time.Time {
	previous := s.LastVisit
	if previous.IsZero() {
		previous = cachedAt
	}
	s.Observe(entries, cachedAt)
	s.visit(now)
	return previous
}

func (s *State) visit(now time.Time) {
	if now.After(s.LastVisit) {
		s.LastVisit = now
	}
}

func (s *State) Observe(entries []feeds.Entry, now time.Time) {
	s.visit(now)
	for _, entry := range entries {
		key, revision := entry.Key(), version(entry)
		if saved, ok := s.Bookmarks[key]; ok && revision >= version(saved.Entry) {
			entry.Coverage = saved.Entry.Coverage
			saved.Entry = entry
			s.Bookmarks[key] = saved
		}
		earlier, seen := s.Seen[key]
		switch {
		case !seen || revision > max(1, earlier.Revision):
			s.Seen[key] = observation{Revision: revision, At: now}
		case revision > earlier.Revision:
			earlier.Revision = revision
			s.Seen[key] = earlier
		}
	}
}

func version(entry feeds.Entry) int {
	if entry.Paper != nil {
		return entry.Paper.Version
	}
	return 0
}

func (s State) Unread(entry feeds.Entry) bool {
	if revision, exists := s.Read[entry.Key()]; !exists || version(entry) > max(1, revision) {
		return true
	}
	for _, article := range entry.Coverage {
		if s.Unread(article) {
			return true
		}
	}
	return false
}

func (s State) NewUnread(entry feeds.Entry, since time.Time) bool {
	observed := s.Seen[entry.Key()]
	if observed.At.After(since) {
		article := entry
		article.Coverage = nil
		if s.Unread(article) {
			return true
		}
	}
	for _, article := range entry.Coverage {
		if s.NewUnread(article, since) {
			return true
		}
	}
	return false
}

func (s *State) SetRead(entry feeds.Entry, read bool) {
	if read {
		key := entry.Key()
		s.Read[key] = max(s.Read[key], version(entry))
	} else {
		delete(s.Read, entry.Key())
	}
	for _, article := range entry.Coverage {
		s.SetRead(article, read)
	}
}

func (s State) Saved(entry feeds.Entry) bool {
	_, saved := s.Bookmarks[entry.Key()]
	return saved
}

func (s *State) SetSaved(entry feeds.Entry, saved bool, now time.Time) {
	if saved {
		s.Bookmarks[entry.Key()] = bookmark{Entry: entry, At: now}
	} else {
		delete(s.Bookmarks, entry.Key())
	}
}

func (s State) SavedEntries(category feeds.Category) []feeds.Entry {
	bookmarks := make([]bookmark, 0, len(s.Bookmarks))
	for _, item := range s.Bookmarks {
		if category == "" || item.Entry.Source.Category == category {
			bookmarks = append(bookmarks, item)
		}
	}
	sort.Slice(bookmarks, func(i, j int) bool {
		a, b := bookmarks[i], bookmarks[j]
		if !a.At.Equal(b.At) {
			return a.At.After(b.At)
		}
		return a.Entry.Key() < b.Entry.Key()
	})
	entries := make([]feeds.Entry, 0, len(bookmarks))
	for _, item := range bookmarks {
		entries = append(entries, item.Entry)
	}
	return entries
}
