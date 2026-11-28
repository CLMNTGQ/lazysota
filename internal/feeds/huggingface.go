package feeds

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

type dailyPaper struct {
	Paper struct {
		ID                 string
		Title              string
		Summary            string
		Authors            []struct{ Name string }
		PublishedAt        time.Time
		SubmittedOnDailyAt time.Time
		Upvotes            int
		GithubRepo         string
		ProjectPage        string
		DiscussionID       string
		AIKeywords         []string `json:"ai_keywords"`
	}
	Title       string
	Summary     string
	PublishedAt time.Time
}

func parseDailyPapers(body io.Reader) ([]Item, error) {
	var rows []dailyPaper
	if err := json.NewDecoder(body).Decode(&rows); err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(rows))
	for _, row := range rows {
		raw := row.Paper
		id, version := parseArxivID(raw.ID)
		if id == "" {
			continue
		}
		paperURL := "https://huggingface.co/papers/" + id
		hf := &HuggingFace{
			FeaturedAt: raw.SubmittedOnDailyAt, Votes: max(0, raw.Upvotes), URL: paperURL,
		}
		if ValidURL(raw.GithubRepo) {
			hf.Code = raw.GithubRepo
		}
		if ValidURL(raw.ProjectPage) {
			hf.Project = raw.ProjectPage
		}
		if raw.DiscussionID != "" {
			hf.Discussion = paperURL
		}
		paper := &Paper{
			ID: id, Version: version, HuggingFace: hf,
			AbstractSource: dailyPapers.Name, AuthorsSource: dailyPapers.Name,
		}
		for _, author := range raw.Authors {
			if name := SafeText(author.Name); name != "" {
				paper.Authors = append(paper.Authors, name)
			}
		}
		item := Item{
			Title: SafeText(raw.Title), Excerpt: SafeText(raw.Summary),
			URL: paper.arxivURL(), Date: raw.PublishedAt, Paper: paper,
			Keywords: cleanKeywords(raw.AIKeywords),
		}
		if item.Title == "" {
			item.Title = SafeText(row.Title)
		}
		if item.Excerpt == "" {
			item.Excerpt = SafeText(row.Summary)
		}
		if item.Date.IsZero() {
			item.Date = row.PublishedAt
		}
		if hf.FeaturedAt.IsZero() {
			hf.FeaturedAt = row.PublishedAt
		}
		if item.Title != "" {
			items = append(items, item)
		}
	}
	if len(rows) > 0 && len(items) == 0 {
		return nil, fmt.Errorf("Hugging Face returned no valid paper entries")
	}
	return items, nil
}
