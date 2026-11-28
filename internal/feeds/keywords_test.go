package feeds

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestTLDRKeywordsUsesHuggingFaceMetadataAfterArxivMerge(t *testing.T) {
	items, err := parseDailyPapers(strings.NewReader(`[{"paper":{"id":"2611.00001","title":"World models","ai_keywords":["World models","world models","Model predictive control"]}}]`))
	if err != nil || len(items) != 1 {
		t.Fatalf("Daily Papers parse: %+v, %v", items, err)
	}
	arxiv := Item{Title: "World model planning", URL: "https://arxiv.org/abs/2611.00001", Paper: &Paper{ID: "2611.00001", Version: 2}}
	entry := Entry{Item: combinePaper(arxiv, items[0])}
	if got, want := TLDRKeywords(entry), []string{"World models", "Model predictive control"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("merged keywords = %v, want %v", got, want)
	}
}

func TestTLDRKeywordsUsesCachedTitleWithoutAnExcerpt(t *testing.T) {
	entry := Entry{
		Item:     Item{Title: "Introducing World Models with Self-supervised Planning"},
		Coverage: []Entry{{Item: Item{Title: "Adaptive robotics"}}},
	}
	got := TLDRKeywords(entry)
	if len(got) > 6 || !slices.Contains(got, "World Models") || !slices.Contains(got, "Self-supervised Planning") ||
		slices.Contains(got, "Introducing") || slices.Contains(got, "with") {
		t.Fatalf("unexpected cached title keywords: %v", got)
	}
}
