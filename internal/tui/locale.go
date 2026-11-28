package tui

import "strings"

type language struct {
	categories    [4]string
	firstSync     string
	empty         string
	selectItem    string
	noExcerpt     string
	refreshing    string
	synced        string
	failed        string
	cacheError    string
	openError     string
	tooSmall      string
	help          string
	detailHelp    string
	listHelp      string
	tabs          [readingTabCount]string
	sourceExcerpt string
	article       string
	code          string
	project       string
	discussion    string
	linkHelp      string
	paperModes    [3]string
	paperHelp     string
	noTopics      string
	preprint      string
	published     string
	revision      string
	authors       string
	subjects      string
	abstract      string
	matches       string
	hfFeatured    string
}

var languages = map[string]language{
	"en": {
		categories:    [4]string{"Briefing", "News", "Technology", "Papers"},
		firstSync:     "Waiting for first sync",
		empty:         "No items in this view",
		selectItem:    "Select an item to read its source excerpt.",
		noExcerpt:     "The feed did not provide an excerpt.",
		refreshing:    "Refreshing feeds…",
		synced:        "Last sync",
		failed:        "Feeds unavailable: %d/%d",
		cacheError:    "Local cache unavailable",
		openError:     "Could not open the browser",
		tooSmall:      "Enlarge the terminal to continue. Press q to quit.",
		help:          "1–4 Lists  ↑↓ Select  ←→ Reading tabs  PgUp/PgDn Scroll  o Open  r Refresh  l FR  q Quit",
		detailHelp:    "Esc Back  ←→ Tabs  ↑↓ Scroll  o Open  l FR  q Quit",
		listHelp:      "Enter Read  1–4 Lists  ↑↓ Select  r Refresh  l FR  q Quit",
		tabs:          [readingTabCount]string{"TL;DR", "Details", "Sources"},
		sourceExcerpt: "Source excerpt",
		article:       "Article",
		code:          "Code",
		project:       "Project",
		discussion:    "Discussion",
		linkHelp:      "s Next link  ·  o Open",
		paperModes:    [3]string{"Recent", "Trending", "For you"},
		paperHelp:     "Tab Paper views",
		noTopics:      "Set -topics to follow topics in this view.",
		preprint:      "Preprint",
		published:     "Published %s",
		revision:      "Revision v%d",
		authors:       "Authors",
		subjects:      "Categories",
		abstract:      "Abstract",
		matches:       "Matches",
		hfFeatured:    "Featured on Hugging Face · %d votes",
	},
	"fr": {
		categories:    [4]string{"Briefing", "Actualités", "Technologies", "Articles"},
		firstSync:     "En attente de la première synchronisation",
		empty:         "Aucune publication dans cette vue",
		selectItem:    "Sélectionnez une publication pour lire son extrait.",
		noExcerpt:     "Ce flux ne fournit pas d’extrait.",
		refreshing:    "Actualisation des flux…",
		synced:        "Dernière synchronisation",
		failed:        "Flux indisponibles : %d/%d",
		cacheError:    "Cache local indisponible",
		openError:     "Impossible d’ouvrir le navigateur",
		tooSmall:      "Agrandissez le terminal pour continuer. Appuyez sur q pour quitter.",
		help:          "1–4 Listes  ↑↓ Choisir  ←→ Onglets  PgUp/PgDn Défiler  o Ouvrir  r Actualiser  l EN  q Quitter",
		detailHelp:    "Échap Retour  ←→ Onglets  ↑↓ Défiler  o Ouvrir  l EN  q Quitter",
		listHelp:      "Entrée Lire  1–4 Listes  ↑↓ Choisir  r Actualiser  l EN  q Quitter",
		tabs:          [readingTabCount]string{"En bref", "Détails", "Sources"},
		sourceExcerpt: "Extrait de la source",
		article:       "Article",
		code:          "Code",
		project:       "Projet",
		discussion:    "Discussion",
		linkHelp:      "s Lien suivant  ·  o Ouvrir",
		paperModes:    [3]string{"Récents", "Tendances", "Pour vous"},
		paperHelp:     "Tab Vues des articles",
		noTopics:      "Utilisez -topics pour suivre des thèmes dans cette vue.",
		preprint:      "Prépublication",
		published:     "Publié le %s",
		revision:      "Révision v%d",
		authors:       "Auteurs",
		subjects:      "Catégories",
		abstract:      "Résumé",
		matches:       "Thèmes correspondants",
		hfFeatured:    "Sélection Hugging Face · %d votes",
	},
}

func NormalizeLanguage(value string) (string, bool) {
	code := strings.ToLower(strings.TrimSpace(value))
	_, ok := languages[code]
	return code, ok
}
