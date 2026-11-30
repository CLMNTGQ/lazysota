# LazySOTA

LazySOTA is a keyboard-driven terminal app for keeping up with the state of the art in a field. It starts with AI and brings research papers, technical releases, and industry news into one briefing.

## Development preview

LazySOTA combines RSS, Atom, and Hugging Face Daily Papers. It caches up to 60 recent items per source for offline reading. The AI profile backfills up to 30 arXiv papers on first launch and after gaps in successful RSS refreshes. The interface defaults to English. Switch to French at launch or from inside the app. Titles and excerpts stay in the language of their source.

## Install with Homebrew

Add the public LazySOTA tap and install its formula. Homebrew builds LazySOTA from a pinned source archive and installs Go as a build dependency if needed.

```sh
brew tap clmntgq/lazysota https://github.com/CLMNTGQ/lazysota.git && brew install clmntgq/lazysota/lazysota
```

Run `lazysota` to open the dashboard. To upgrade an existing installation, run `brew update && brew upgrade clmntgq/lazysota/lazysota`.

If you have installed more than one copy, run this command to check the version of the binary in the Homebrew tap.

```sh
"$(brew --prefix clmntgq/lazysota/lazysota)/bin/lazysota" --version
```

Run the same command without `--version` to open that binary. The version shown in the dashboard header should match.

## Run from source

This development preview requires Go 1.24 or later.

```sh
git clone https://github.com/CLMNTGQ/lazysota.git
cd lazysota
go run .
```

Install the binary into your Go bin directory with the following command.

```sh
go install github.com/CLMNTGQ/lazysota@main
lazysota
```

## Dashboard

The dashboard shows four independently navigable lists on the left and a reading pane on the right. Each list remembers its selection. The running version appears in the upper-right corner. The side-by-side layout fits terminals of at least 72 columns by 19 rows. Smaller terminals stack all four lists and open a full-screen reading pane with `Enter`.

| List | Content |
| --- | --- |
| Briefing | Up to four recent topics. Coverage can be grouped when outlets use the same specific title or link directly to a matching article or preprint. |
| News | Recent headlines, with the publisher and date when there is room |
| Technology | Updates from technical sources |
| Papers | Research papers in the selected Recent, Trending, or For you view |

The reading pane has three tabs. **TL;DR** shows up to six keywords above short excerpts attributed to their sources. It uses feed tags or Hugging Face keywords when available and extracts terms from the title and excerpt otherwise. **Details** loads publication text on demand, with headings, paragraphs and code blocks where available. arXiv papers use public HTML where available and can fall back to PDF text. Text loaded from a publication is cached locally. PDF extraction uses Poppler’s `pdftotext`, which Homebrew installs with LazySOTA. If only feed material is available, the panel labels it and keeps the original link. **Sources** provides links to the original coverage and, where available, the PDF, DOI, code, project, and discussion.

## Keyboard shortcuts

| Key | Action |
| --- | --- |
| `1`–`4` | Select the Briefing, News, Technology, or Papers list |
| `Tab` / `Shift+Tab` | Cycle through Recent, Trending, and For you in Papers |
| `↑` / `↓`, `k` / `j` | Move through items |
| `←` / `→` | Switch between TL;DR, Details, and Sources |
| `Enter` / `Esc` | Open or close the reading pane on a narrow terminal |
| `Page Up` / `Page Down` | Scroll through the detail view |
| `Home` / `End` | Go to the start or end of a publication in Details |
| `[` / `]` | Change publications in a grouped briefing entry in Details |
| `R` | Reload the publication text in Details |
| `S` | Open the source manager for the active profile |
| `s` | Select the next link in Sources |
| `o` | Open the selected source link or the current article in your browser |
| `c`, `p`, `d` | Open a paper’s code, project, or Hugging Face discussion or paper page when available |
| `m` | Toggle read or unread for the selected entry |
| `u` | Toggle the Unread filter |
| `b` | Save or remove the selected entry |
| `v` | Toggle the Saved view |
| `t` | Edit and save followed topics |
| `f` | Toggle topic filtering across the dashboard |
| `/` | Search titles, authors, and excerpts. Submit an empty search to clear it. |
| `?` | Open or close the centered shortcut menu. Scroll with the arrows, Page Up or Page Down. |
| `r` | Refresh the feeds |
| `l` | Switch between English and French for the current session |
| `q` | Quit |

Use `lazysota -lang fr` to launch in French.

## AI profile

| View | Sources |
| --- | --- |
| News | [MIT Technology Review — Artificial Intelligence](https://www.technologyreview.com/topic/artificial-intelligence/) |
| Technology | [Hugging Face Blog](https://huggingface.co/blog), [Simon Willison's AI posts](https://simonwillison.net/tags/ai/) |
| Papers | [arXiv — Artificial Intelligence and Machine Learning](https://rss.arxiv.org/rss/cs.AI+cs.LG), [Journal of Machine Learning Research](https://www.jmlr.org/), [Hugging Face Daily Papers](https://huggingface.co/papers) |

## Pick up where you left off

A `+N` next to a list title counts unread items first seen since the previous visit. New entries show `+` and older unread entries show `•`. Entries already cached when upgrading are treated as known. Press `m` to mark an item as read or unread. An arXiv revision can make a paper unread again. Marking a grouped briefing entry as read also marks its coverage as read.

Press `b` to save an entry and `v` to browse Saved. The Briefing tile lists all saved entries in that view. The other tiles show bookmarks by category. Saved entries stay available offline after they age out of the feed cache.

Press `t` to edit your topics and `f` to filter News, Technology, Papers, and Briefing by those topics. Read flags, bookmarks, and topics are stored locally for each profile.

## Follow research topics

Press `4` to open Papers and `Tab` to switch views.

| View | What it shows |
| --- | --- |
| Recent | Papers sorted by date, with arXiv revisions and Hugging Face coverage merged by arXiv ID |
| Trending | Cached Hugging Face picks from the seven days ending with the latest available selection, ranked by votes |
| For you | Papers matching your topics in the title or abstract. Title matches rank higher and each result shows the matching topics. |

```sh
lazysota -topics "world models, AI evaluation, inference optimization"
```

The app uses saved topics, then the profile’s `topics` array or `LAZYSOTA_TOPICS`. The `-topics` flag overrides those settings for the current launch. Saving an edit with `t` updates the persisted topic list. Topic matching runs locally. It matches whole words and phrases without case sensitivity.

Paper details show the source of the abstract and author list, the latest known revision, and available links. arXiv entries are marked as preprints. Hugging Face votes indicate community attention.

## Manage sources

Press `S` to see the sources and their last sync status. Press `a` and paste a website or a direct RSS/Atom URL. LazySOTA discovers feeds advertised by the same site and previews up to three titles. For a feed hosted elsewhere, paste its direct URL. Use the arrow keys to choose News, Technology, or Papers, then press `Enter` to add the feed.

For example, paste `https://felixrieseberg.com/?reading=1#posts` to discover `https://felixrieseberg.com/rss/`. Choose Technology to follow it alongside the default sources.

Use `Space` to pause or resume a selected source, `d` then `Enter` to remove it, and `r` to refresh. Paused and removed sources are hidden from the feed lists. Saved items stay available. Source settings are stored locally per profile and restored at launch.

## Follow another field

Pass a JSON profile with `lazysota -profile path/to/profile.json`. Use one of the category IDs `news`, `technology`, or `papers` for each source. Profiles have separate local caches.

```json
{
  "name": "AI research",
  "topics": ["world models", "AI evaluation"],
  "sources": [
    {
      "name": "arXiv — Machine Learning",
      "category": "papers",
      "url": "https://rss.arxiv.org/rss/cs.LG"
    }
  ]
}
```

## Roadmap

- Add a cited synthesis across sources and surface related coverage.
- Add community-maintained profiles and more interface languages.
