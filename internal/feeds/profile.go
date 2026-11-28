package feeds

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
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
	Name    string   `json:"name"`
	Sources []Source `json:"sources"`
}

func LoadProfile(path string) (Profile, error) {
	if path == "" {
		return Profile{
			Name: "AI",
			Sources: []Source{
				{"MIT Technology Review", News, "https://www.technologyreview.com/topic/artificial-intelligence/feed/"},
				{"Hugging Face Blog", Technology, "https://huggingface.co/blog/feed.xml"},
				{"Simon Willison", Technology, "https://simonwillison.net/tags/ai.atom"},
				{"arXiv cs.AI + cs.LG", Papers, "https://rss.arxiv.org/rss/cs.AI+cs.LG"},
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
	return profile, nil
}

func ValidURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") &&
		parsed.Hostname() != "" && parsed.User == nil
}
