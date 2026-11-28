package feeds

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
)

type Category string

const (
	News       Category = "news"
	Technology Category = "technology"
	Papers     Category = "papers"
)

type Source struct {
	Name     string   `json:"name"`
	Category Category `json:"category"`
	URL      string   `json:"url"`
}

type Profile struct {
	Name              string   `json:"name"`
	Sources           []Source `json:"sources"`
	Topics            []string `json:"topics,omitempty"`
	research          bool
	sourcePreferences map[string]SourcePreference
}

func LoadProfile(path string) (Profile, error) {
	if path == "" {
		return Profile{
			Name:     "AI",
			research: true,
			Sources: []Source{
				{"MIT Technology Review", News, "https://www.technologyreview.com/topic/artificial-intelligence/feed/"},
				{"Hugging Face Blog", Technology, "https://huggingface.co/blog/feed.xml"},
				{"Simon Willison", Technology, "https://simonwillison.net/tags/ai.atom"},
				arxivRSS,
				{"Journal of Machine Learning Research", Papers, "https://www.jmlr.org/jmlr.xml"},
			},
		}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, err
	}
	var profile Profile
	if err := json.Unmarshal(data, &profile); err != nil {
		return Profile{}, err
	}
	if strings.TrimSpace(profile.Name) == "" || len(profile.Sources) == 0 {
		return Profile{}, fmt.Errorf("a profile needs a name and at least one source")
	}
	seen := make(map[string]bool, len(profile.Sources))
	for i, source := range profile.Sources {
		if strings.TrimSpace(source.Name) == "" || !ValidURL(source.URL) {
			return Profile{}, fmt.Errorf("source %d needs a name and an HTTP or HTTPS URL", i+1)
		}
		switch source.Category {
		case News, Technology, Papers:
		default:
			return Profile{}, fmt.Errorf("source %d has an unknown category: %q", i+1, source.Category)
		}
		if seen[source.URL] {
			return Profile{}, fmt.Errorf("source %d repeats a feed URL", i+1)
		}
		seen[source.URL] = true
	}
	profile.Topics = ParseTopics(strings.Join(profile.Topics, ","))
	return profile, nil
}

func ValidURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") &&
		parsed.Hostname() != "" && parsed.User == nil
}

// ParseTopics preserves the display spelling of the first occurrence of each topic.
func ParseTopics(value string) []string {
	var topics []string
	seen := make(map[string]bool)
	for _, raw := range strings.Split(value, ",") {
		topic := SafeText(raw)
		key := topicWords(topic)
		if key != "" && !seen[key] {
			topics = append(topics, topic)
			seen[key] = true
		}
	}
	return topics
}

type SourcePreference struct {
	Source  Source
	Paused  bool `json:",omitempty"`
	Removed bool `json:",omitempty"`
}

func (p Profile) WithSourcePreferences(preferences map[string]SourcePreference) Profile {
	p.sourcePreferences = preferences
	return p
}

func (p Profile) IsDefaultSource(address string) bool {
	return (p.research && (address == arxivAPI.URL || address == dailyPapers.URL)) ||
		slices.ContainsFunc(p.Sources, func(source Source) bool { return source.URL == address })
}

func (p Profile) ConfiguredSources() []SourcePreference {
	defaults := append([]Source(nil), p.Sources...)
	if p.research {
		defaults = append(defaults, arxivAPI, dailyPapers)
	}
	seen := make(map[string]bool)
	sources := make([]SourcePreference, 0, len(defaults)+len(p.sourcePreferences))
	for _, source := range defaults {
		entry, exists := p.sourcePreferences[source.URL]
		if !exists {
			entry = SourcePreference{Source: source}
		}
		if !entry.Removed {
			sources = append(sources, entry)
		}
		seen[source.URL] = true
	}
	var additions []SourcePreference
	for key, entry := range p.sourcePreferences {
		if !seen[key] && !entry.Removed {
			additions = append(additions, entry)
		}
	}
	slices.SortFunc(additions, func(a, b SourcePreference) int {
		if order := cmp.Compare(strings.ToLower(a.Source.Name), strings.ToLower(b.Source.Name)); order != 0 {
			return order
		}
		return cmp.Compare(a.Source.URL, b.Source.URL)
	})
	return append(sources, additions...)
}

func (p Profile) sources() []Source {
	var sources []Source
	for _, entry := range p.ConfiguredSources() {
		if !entry.Paused {
			sources = append(sources, entry.Source)
		}
	}
	return sources
}
