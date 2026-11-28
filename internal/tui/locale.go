package tui

import "strings"

type language struct {
	categories     [4]string
	views          string
	items          string
	details        string
	firstSync      string
	empty          string
	selectItem     string
	noExcerpt      string
	refreshing     string
	synced         string
	failed         string
	cacheError     string
	openError      string
	tooSmall       string
	help           string
	detailHelp     string
	paperModes     [3]string
	paperHelp      string
	noTopics       string
	preprint       string
	published      string
	revision       string
	authors        string
	subjects       string
	abstract       string
	matches        string
	sources        string
	hfFeatured     string
	codeLink       string
	projectLink    string
	discussionLink string
	hubLink        string
}

var languages = map[string]language{
	"en": {
		categories:     [4]string{"Briefing", "News", "Technology", "Papers"},
		views:          "Views",
		items:          "Items",
		details:        "Details",
		firstSync:      "Waiting for first sync",
		empty:          "No items in this view",
		selectItem:     "Select an item to read its source excerpt.",
		noExcerpt:      "The feed did not provide an excerpt.",
		refreshing:     "Refreshing feeds…",
		synced:         "Last sync",
		failed:         "Feeds unavailable: %d/%d",
		cacheError:     "Local cache unavailable",
		openError:      "Could not open the browser",
		tooSmall:       "Enlarge the terminal to continue. Press q to quit.",
		help:           "1–4 Views  ↑↓ Move  Enter Details  o Source  r Refresh  l FR  q Quit",
		detailHelp:     "Enter Back  ↑↓ Scroll  o Source  l FR  q Quit",
		paperModes:     [3]string{"Recent", "Trending", "For you"},
		paperHelp:      "Tab Paper views",
		noTopics:       "Set -topics to follow topics in this view.",
		preprint:       "Preprint",
		published:      "Published %s",
		revision:       "Revision v%d",
		authors:        "Authors",
		subjects:       "Categories",
		abstract:       "Abstract",
		matches:        "Matches",
		sources:        "Sources",
		hfFeatured:     "Featured on Hugging Face · %d votes",
		codeLink:       "c Code",
		projectLink:    "p Project",
		discussionLink: "d Discussion",
		hubLink:        "d Hugging Face",
	},
	"fr": {
		categories:     [4]string{"Briefing", "Actualités", "Technologies", "Articles scientifiques"},
		views:          "Vues",
		items:          "Publications",
		details:        "Détails",
		firstSync:      "En attente de la première synchronisation",
		empty:          "Aucune publication dans cette vue",
		selectItem:     "Sélectionnez une publication pour lire son extrait.",
		noExcerpt:      "Ce flux ne fournit pas d’extrait.",
		refreshing:     "Actualisation des flux…",
		synced:         "Dernière synchronisation",
		failed:         "Flux indisponibles : %d/%d",
		cacheError:     "Cache local indisponible",
		openError:      "Impossible d’ouvrir le navigateur",
		tooSmall:       "Agrandissez le terminal pour continuer. Appuyez sur q pour quitter.",
		help:           "1–4 Vues  ↑↓ Liste  Entrée Détails  o Source  r Actualiser  l EN  q Quitter",
		detailHelp:     "Entrée Retour  ↑↓ Défiler  o Source  l EN  q Quitter",
		paperModes:     [3]string{"Récents", "Tendances", "Pour vous"},
		paperHelp:      "Tab Vues des articles",
		noTopics:       "Utilisez -topics pour suivre des thèmes dans cette vue.",
		preprint:       "Prépublication",
		published:      "Publié le %s",
		revision:       "Révision v%d",
		authors:        "Auteurs",
		subjects:       "Catégories",
		abstract:       "Résumé",
		matches:        "Thèmes correspondants",
		sources:        "Sources",
		hfFeatured:     "Sélection Hugging Face · %d votes",
		codeLink:       "c Code",
		projectLink:    "p Projet",
		discussionLink: "d Discussion",
		hubLink:        "d Hugging Face",
	},
}

func NormalizeLanguage(value string) (string, bool) {
	code := strings.ToLower(strings.TrimSpace(value))
	_, ok := languages[code]
	return code, ok
}
