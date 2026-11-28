package tui

import "strings"

type shortcutSection struct {
	title    string
	bindings []string
}

type language struct {
	categories         [4]string
	firstSync          string
	empty              string
	selectItem         string
	noExcerpt          string
	refreshing         string
	synced             string
	failed             string
	cacheError         string
	openError          string
	tooSmall           string
	help               string
	detailHelp         string
	listHelp           string
	tabs               [readingTabCount]string
	sourceExcerpt      string
	article            string
	code               string
	project            string
	discussion         string
	linkHelp           string
	paperModes         [3]string
	paperHelp          string
	noTopics           string
	preprint           string
	published          string
	revision           string
	authors            string
	subjects           string
	abstract           string
	keywords           string
	articlePosition    string
	publicationText    string
	pdfText            string
	feedText           string
	articleLoading     string
	articleUnavailable string
	matches            string
	hfFeatured         string
	unread             string
	saved              string
	topics             string
	search             string
	readingError       string
	topicsHint         string
	searchHint         string
	editorHelp         string
	helpTitle          string
	closeHelp          string
	shortcuts          []shortcutSection
}

var languages = map[string]language{
	"en": {
		categories:         [4]string{"Briefing", "News", "Technology", "Papers"},
		firstSync:          "Waiting for first sync",
		empty:              "No items in this view",
		selectItem:         "Select an item to read its source excerpt.",
		noExcerpt:          "The feed did not provide an excerpt.",
		refreshing:         "Refreshing feeds…",
		synced:             "Last sync",
		failed:             "Feeds unavailable: %d/%d",
		cacheError:         "Local cache unavailable",
		openError:          "Could not open the browser",
		tooSmall:           "Enlarge the terminal to continue. Press q to quit.",
		help:               "? Help  S Sources  1–4 Lists  ↑↓ Select  ←→ Tabs  u Unread  v Saved  / Search  q Quit",
		detailHelp:         "Esc Back  ? Help  S Sources  ←→ Tabs  ↑↓ Scroll  o Open  m Read  b Save",
		listHelp:           "Enter Read  ? Help  S Sources  1–4 Lists  ↑↓ Select  u Unread  v Saved  / Search",
		tabs:               [readingTabCount]string{"TL;DR", "Details", "Sources"},
		sourceExcerpt:      "Source excerpt",
		article:            "Article",
		code:               "Code",
		project:            "Project",
		discussion:         "Discussion",
		linkHelp:           "s Next link  ·  o Open",
		paperModes:         [3]string{"Recent", "Trending", "For you"},
		paperHelp:          "Tab Paper views",
		noTopics:           "Press t to add topics for this view.",
		preprint:           "Preprint",
		published:          "Published %s",
		revision:           "Revision v%d",
		authors:            "Authors",
		subjects:           "Categories",
		abstract:           "Abstract",
		keywords:           "Keywords",
		articlePosition:    "[ ]  Source %d/%d",
		publicationText:    "Publication text",
		pdfText:            "Publication text · PDF",
		feedText:           "Text supplied by the feed",
		articleLoading:     "Loading publication text…",
		articleUnavailable: "Full text unavailable. Press o to open the source or R to retry.",
		matches:            "Matches",
		hfFeatured:         "Featured on Hugging Face · %d votes",
		unread:             "Unread",
		saved:              "Saved",
		topics:             "Topics",
		search:             "Search",
		readingError:       "Reading state unavailable",
		topicsHint:         "Enter comma-separated topics. Leave empty to clear the list.",
		searchHint:         "Search titles, authors and excerpts. Leave empty to clear the search.",
		editorHelp:         "Enter Apply  ·  Esc Cancel  ·  Ctrl+U Clear",
		helpTitle:          "Keyboard shortcuts",
		closeHelp:          "? / Esc  Back  ·  ↑↓ Scroll",
		shortcuts: []shortcutSection{
			{"Navigation", []string{
				"1–4  Select Briefing, News, Technology or Papers",
				"↑↓ / j k  Select an item or scroll in compact reading",
				"←→  Switch reading tabs",
				"Enter / Esc  Open or close compact reading",
				"PgUp / PgDn  Scroll the reading pane",
				"Home / End  Jump to the start or end of Details",
				"[ / ]  Change publications in a grouped Details entry",
				"R  Reload the publication in Details",
				"Tab / Shift+Tab  Switch paper views",
			}},
			{"Reading and filters", []string{
				"m  Mark read or unread",
				"u  Toggle Unread",
				"b  Save or remove an item",
				"v  Toggle Saved",
				"t  Edit followed topics",
				"f  Filter by followed topics",
				"/  Search titles, authors and excerpts",
			}},
			{"Sources", []string{
				"S  Open the source manager",
				"a / Space / d  Add, pause or remove in the source manager",
				"←→ / Enter  Choose category and add in the feed preview",
				"r / Esc  Refresh sources or return from the manager",
				"s  Select the next link in Sources",
				"o  Open the item or selected source link",
				"c / p / d  Open code, project or discussion",
			}},
			{"Search and topic editors", []string{
				"Enter / Esc  Apply or cancel",
				"Backspace / Ctrl+H  Delete a character",
				"Ctrl+U  Clear the input",
			}},
			{"Application and help", []string{
				"?  Open or close keyboard shortcuts",
				"↑↓ / j k  Scroll help",
				"PgUp / PgDn  Page through help",
				"Home / End  Jump to the beginning or end of help",
				"Esc / q  Close help",
				"r  Refresh feeds",
				"l  Switch language",
				"q  Quit from the dashboard · Ctrl+C quit from any view",
			}},
		},
	},
	"fr": {
		categories:         [4]string{"Briefing", "Actualités", "Technologies", "Articles"},
		firstSync:          "En attente de la première synchronisation",
		empty:              "Aucune publication dans cette vue",
		selectItem:         "Sélectionnez une publication pour lire son extrait.",
		noExcerpt:          "Ce flux ne fournit pas d’extrait.",
		refreshing:         "Actualisation des flux…",
		synced:             "Dernière synchronisation",
		failed:             "Flux indisponibles : %d/%d",
		cacheError:         "Cache local indisponible",
		openError:          "Impossible d’ouvrir le navigateur",
		tooSmall:           "Agrandissez le terminal pour continuer. Appuyez sur q pour quitter.",
		help:               "? Aide  S Sources  1–4 Listes  ↑↓ Choisir  ←→ Onglets  u Non lus  v Favoris  / Recherche  q Quitter",
		detailHelp:         "Échap Retour  ? Aide  S Sources  ←→ Onglets  ↑↓ Défiler  o Ouvrir  m Lu  b Garder",
		listHelp:           "Entrée Lire  ? Aide  S Sources  1–4 Listes  ↑↓ Choisir  u Non lus  v Favoris  / Recherche",
		tabs:               [readingTabCount]string{"En bref", "Détails", "Sources"},
		sourceExcerpt:      "Extrait de la source",
		article:            "Article",
		code:               "Code",
		project:            "Projet",
		discussion:         "Discussion",
		linkHelp:           "s Lien suivant  ·  o Ouvrir",
		paperModes:         [3]string{"Récents", "Tendances", "Pour vous"},
		paperHelp:          "Tab Vues des articles",
		noTopics:           "Appuyez sur t pour ajouter des thèmes.",
		preprint:           "Prépublication",
		published:          "Publié le %s",
		revision:           "Révision v%d",
		authors:            "Auteurs",
		subjects:           "Catégories",
		abstract:           "Résumé",
		keywords:           "Mots-clés",
		articlePosition:    "[ ]  Source %d/%d",
		publicationText:    "Texte de la publication",
		pdfText:            "Texte de la publication · PDF",
		feedText:           "Texte fourni par le flux",
		articleLoading:     "Chargement du texte de la publication…",
		articleUnavailable: "Texte intégral indisponible. Appuie sur o pour ouvrir la source ou R pour réessayer.",
		matches:            "Thèmes correspondants",
		hfFeatured:         "Sélection Hugging Face · %d votes",
		unread:             "Non lus",
		saved:              "Favoris",
		topics:             "Thèmes",
		search:             "Recherche",
		readingError:       "Suivi de lecture indisponible",
		topicsHint:         "Séparez les thèmes par des virgules. Laissez vide pour effacer la liste.",
		searchHint:         "Cherchez dans les titres, auteurs et extraits. Laissez vide pour effacer la recherche.",
		editorHelp:         "Entrée Appliquer  ·  Échap Annuler  ·  Ctrl+U Effacer",
		helpTitle:          "Raccourcis clavier",
		closeHelp:          "? / Échap  Retour  ·  ↑↓ Défiler",
		shortcuts: []shortcutSection{
			{"Navigation", []string{
				"1–4  Choisir Briefing, Actualités, Technologies ou Articles",
				"↑↓ / j k  Choisir une publication ou défiler en lecture compacte",
				"←→  Changer d’onglet de lecture",
				"Entrée / Échap  Ouvrir ou fermer la lecture compacte",
				"Page haut / Page bas  Défiler dans le panneau de lecture",
				"Début / Fin  Aller au début ou à la fin de Détails",
				"[ / ]  Changer de publication dans un groupe dans Détails",
				"R  Recharger la publication dans Détails",
				"Tab / Maj+Tab  Changer le tri des articles",
			}},
			{"Lecture et filtres", []string{
				"m  Marquer comme lu ou non lu",
				"u  Filtrer les non-lus",
				"b  Ajouter ou retirer un favori",
				"v  Afficher les favoris",
				"t  Modifier les thèmes suivis",
				"f  Filtrer par thème",
				"/  Chercher dans les titres, auteurs et extraits",
			}},
			{"Sources", []string{
				"S  Ouvrir le gestionnaire de sources",
				"a / Espace / d  Ajouter, mettre en pause ou retirer une source",
				"←→ / Entrée  Choisir la catégorie et ajouter depuis l’aperçu",
				"r / Échap  Actualiser les sources ou quitter le gestionnaire",
				"s  Choisir le lien suivant dans Sources",
				"o  Ouvrir la publication ou le lien sélectionné",
				"c / p / d  Ouvrir le code, le projet ou la discussion",
			}},
			{"Éditeurs de recherche et de thèmes", []string{
				"Entrée / Échap  Appliquer ou annuler",
				"Retour arrière / Ctrl+H  Effacer un caractère",
				"Ctrl+U  Effacer le champ",
			}},
			{"Application et aide", []string{
				"?  Ouvrir ou fermer les raccourcis clavier",
				"↑↓ / j k  Défiler dans l’aide",
				"Page haut / Page bas  Feuilleter l’aide",
				"Début / Fin  Aller au début ou à la fin de l’aide",
				"Échap / q  Fermer l’aide",
				"r  Actualiser les flux",
				"l  Changer de langue",
				"q  Quitter depuis le tableau de bord · Ctrl+C depuis toute vue",
			}},
		},
	},
}

func NormalizeLanguage(value string) (string, bool) {
	code := strings.ToLower(strings.TrimSpace(value))
	_, ok := languages[code]
	return code, ok
}
