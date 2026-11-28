package feeds

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const keywordLimit = 6

const commonKeywordWords = " a about after again all an and are as at based be been being before between both but by can could did do does during each for from had has have how in into is it its introducing may might more most new next not of on one only or our out over paper presents release results should show shows some such than that the their them then these they this through to under up use using very via was we were what when where which who will with would you your " +
	" afin ainsi alors après au aucun aussi autre aux avec avant avoir beaucoup ce ceci cela ces cet cette comme dans de des deux donc dont du elle en encore entre est et eux fait faut grâce hors ici il ils je la le les leur leurs lui mais même mieux ne nos notre nous nouveau nouvelle on ou par pas pendant peu plus pour pourquoi près puis que quel quelle qui sans selon ses si sont sous sur tout toute tous très tu un une vers vos votre vous "

func cleanKeywords(values []string) []string {
	var keywords []string
	seen := make(map[string]bool)
	for _, value := range values {
		value = SafeText(value)
		key := topicWords(value)
		if key == "" || seen[key] || utf8.RuneCountInString(value) > 80 {
			continue
		}
		seen[key] = true
		keywords = append(keywords, value)
		if len(keywords) == keywordLimit {
			break
		}
	}
	return keywords
}

// TLDRKeywords also works for items cached before feeds stored their keywords.
func TLDRKeywords(entry Entry) []string {
	explicit := append([]string{}, entry.Keywords...)
	for _, article := range entry.Coverage {
		explicit = append(explicit, article.Keywords...)
	}
	if keywords := cleanKeywords(explicit); len(keywords) > 0 {
		return keywords
	}

	type candidate struct {
		text  string
		score int
		order int
	}
	terms := make(map[string]candidate)
	add := func(text string, weight int) {
		text = strings.Trim(text, "-")
		if text == "" {
			return
		}
		key := strings.ToLower(text)
		old, exists := terms[key]
		if !exists {
			old = candidate{text: text, order: len(terms)}
		}
		old.score += weight
		terms[key] = old
	}
	for _, article := range append([]Entry{entry}, entry.Coverage...) {
		title := keywordTokens(article.Title)
		for i, word := range title {
			add(word, 4)
			if i > 0 && title[i-1] != "" && word != "" {
				add(title[i-1]+" "+word, 6)
			}
		}
		excerpt := keywordTokens(article.Excerpt)
		for _, word := range excerpt[:min(200, len(excerpt))] {
			add(word, 1)
		}
	}
	ranked := slices.Collect(maps.Values(terms))
	slices.SortFunc(ranked, func(a, b candidate) int {
		if a.score != b.score {
			return cmp.Compare(b.score, a.score)
		}
		return cmp.Compare(a.order, b.order)
	})

	var keywords []string
	for _, term := range ranked {
		if slices.ContainsFunc(keywords, func(keyword string) bool {
			a, b := " "+strings.ToLower(keyword)+" ", " "+strings.ToLower(term.text)+" "
			return strings.Contains(a, b) || strings.Contains(b, a)
		}) {
			continue
		}
		keywords = append(keywords, term.text)
		if len(keywords) == keywordLimit {
			break
		}
	}
	return keywords
}

func keywordTokens(text string) []string {
	tokens := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '-'
	})
	for i, token := range tokens {
		token = strings.Trim(token, "-")
		if n := utf8.RuneCountInString(token); n < 2 || n > 40 ||
			n < 3 && token == strings.ToLower(token) ||
			strings.IndexFunc(token, unicode.IsLetter) < 0 ||
			strings.Contains(commonKeywordWords, " "+strings.ToLower(token)+" ") {
			tokens[i] = ""
		} else {
			tokens[i] = token
		}
	}
	return tokens
}
