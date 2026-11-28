package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/CLMNTGQ/lazysota/internal/feeds"
)

type sourceLanguage struct {
	title, address, searching, preview, remove     string
	active, paused, failed, pending, synced, empty string
	invalid, noFeed, duplicate, saveError          string
	listHelp, addressHelp, previewHelp, back       string
	removeHelp, confirm, noTitles                  string
}

var sourceWords = map[string]sourceLanguage{
	"en": {
		title: "Manage sources", address: "Add source · website or RSS/Atom URL",
		searching: "Looking for a feed…", preview: "Feed preview", remove: "Remove source",
		active: "Active", paused: "Paused", failed: "Error", pending: "Not synced",
		synced: "Last success", empty: "No sources. Press a to add one.",
		invalid:     "Enter a valid HTTP or HTTPS address.",
		noFeed:      "No RSS or Atom feed found. Try entering its direct URL.",
		duplicate:   "This source is already in the current profile.",
		saveError:   "Could not save the source settings.",
		listHelp:    "a Add  ·  Space Pause/Resume  ·  d Remove  ·  r Refresh  ·  Esc Back",
		addressHelp: "Enter Find feed  ·  Esc Back  ·  Ctrl+U Clear",
		previewHelp: "←/→ Choose category  ·  Enter Add  ·  Esc Back",
		back:        "Esc Back", removeHelp: "Enter Remove  ·  Esc Cancel",
		confirm:  "Remove this source from the current profile? Saved items are kept.",
		noTitles: "This feed has no entries to preview.",
	},
	"fr": {
		title: "Gérer les sources", address: "Ajouter une source · site ou URL RSS/Atom",
		searching: "Recherche du flux…", preview: "Aperçu du flux", remove: "Retirer la source",
		active: "Active", paused: "En pause", failed: "Erreur", pending: "À synchroniser",
		synced: "Dernier succès", empty: "Aucune source. Appuie sur a pour en ajouter une.",
		invalid:     "Saisis une adresse HTTP ou HTTPS valide.",
		noFeed:      "Aucun flux RSS ou Atom trouvé. Essaie son URL directe.",
		duplicate:   "Cette source est déjà dans le profil actif.",
		saveError:   "Impossible d’enregistrer les réglages de la source.",
		listHelp:    "a Ajouter  ·  Espace Pause/Reprise  ·  d Retirer  ·  r Actualiser  ·  Échap Retour",
		addressHelp: "Entrée Chercher  ·  Échap Retour  ·  Ctrl+U Effacer",
		previewHelp: "←/→ Choisir la catégorie  ·  Entrée Ajouter  ·  Échap Retour",
		back:        "Échap Retour", removeHelp: "Entrée Retirer  ·  Échap Annuler",
		confirm:  "Retirer cette source du profil actif ? Les favoris restent disponibles.",
		noTitles: "Aucune publication à afficher dans cet aperçu.",
	},
}

func (m model) sourceManagerPanel(locale language) (string, string) {
	words := sourceWords[m.locale]
	manager := m.sourceManager
	width, rows := m.width-4, m.panelRows()
	title, help := words.title, words.listHelp
	var lines []string
	add := func(text string) { lines = append(lines, wrap(text, width)...) }
	if manager.problem != "" {
		add(manager.problem)
	}
	switch manager.mode {
	case sourceAddress:
		title, help = words.address, words.addressHelp
		draft := string(manager.draft)
		if cut := ansi.StringWidth(draft) - width + 2; cut > 0 {
			draft = ansi.TruncateLeft(draft, cut+1, "…")
		}
		add(draft + "▏")
	case sourceSearching:
		title, help = words.searching, words.back
		add(string(manager.draft))
	case sourcePreview:
		title, help = words.preview, words.previewHelp
		var categories []string
		for i, name := range locale.categories[1:] {
			if i == manager.category {
				name = selected.Render("‹ " + name + " ›")
			}
			categories = append(categories, name)
		}
		add(strings.Join(categories, "  "))
		add(heading.Render(feeds.SafeText(manager.preview.Source.Name)))
		add(manager.preview.Source.URL)
		if len(manager.preview.Titles) == 0 {
			add(words.noTitles)
		}
		for _, item := range manager.preview.Titles {
			add("• " + feeds.SafeText(item))
		}
	case sourceRemove:
		title, help = words.remove, words.removeHelp
		add(feeds.SafeText(manager.remove.Name))
		add(words.confirm)
	default:
		lines = append(lines, m.sourceList(locale, words, width, max(1, rows-len(lines)))...)
	}
	return panel(title, lines[:min(rows, len(lines))], m.width, rows, true), help
}

func (m model) sourceList(locale language, words sourceLanguage, width, rows int) []string {
	sources := m.profile.ConfiguredSources()
	if len(sources) == 0 {
		return wrap(words.empty, width)
	}
	index := min(m.sourceManager.selected, len(sources)-1)
	current := sources[index].Source
	details := wrap(m.sourceStatus(sources[index], words), width)
	details = append(details, wrap(current.URL, width)...)
	if date := m.snapshot.Fetched[current.URL]; !date.IsZero() {
		details = append(details, wrap(words.synced+" · "+date.Local().Format("2006-01-02 15:04"), width)...)
	}
	if problem := m.snapshot.Failures[current.URL]; problem != "" {
		details = append(wrap(words.failed+" · "+feeds.SafeText(problem), width), details...)
	}
	details = details[:min(len(details), rows/2)]
	listRows := rows - len(details)
	offset := max(0, min(index-listRows/2, len(sources)-listRows))
	var lines []string
	for i := offset; i < min(len(sources), offset+listRows); i++ {
		entry := sources[i]
		category := ""
		for j, c := range sourceCategories {
			if entry.Source.Category == c {
				category = locale.categories[j+1]
			}
		}
		status := m.sourceStatus(entry, words)
		meta := fmt.Sprintf("  ·  %s · %s", category, status)
		name := feeds.SafeText(entry.Source.Name)
		line := ansi.Truncate(name, width, "…")
		if space := width - ansi.StringWidth(meta); space >= 12 {
			line = ansi.Truncate(name, space, "…") + meta
		} else if i == index {
			line = ansi.Truncate("› "+name, width, "…")
		}
		if i == index {
			line = selected.Render(line)
		}
		lines = append(lines, line)
	}
	return append(lines, details...)
}

func (m model) sourceStatus(entry feeds.SourcePreference, words sourceLanguage) string {
	switch {
	case entry.Paused:
		return words.paused
	case m.snapshot.Failures[entry.Source.URL] != "":
		return words.failed
	case m.snapshot.Fetched[entry.Source.URL].IsZero():
		return words.pending
	default:
		return words.active
	}
}
