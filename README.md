# LazySOTA

LazySOTA is a keyboard-driven terminal app for keeping up with the state of the art in a field. It starts with AI and brings research papers, technical releases, and industry news into one briefing.

## Development preview

The first version fetches RSS and Atom feeds, removes duplicate links, and shows recent items alongside source excerpts and links. It caches up to 60 recent items per source for offline reading. The interface defaults to English. Switch to French at launch or from inside the app. Titles and excerpts stay in the language of their source.

## Install with Homebrew

Add the LazySOTA tap and install the formula. Homebrew builds LazySOTA from a pinned source archive and installs Go as a build dependency if needed.

```sh
brew tap clmntgq/lazysota https://github.com/CLMNTGQ/lazysota.git
brew install clmntgq/lazysota/lazysota
lazysota
```

The fully qualified install command lets Homebrew 6 trust this formula individually. To use the short command with Homebrew 6, trust the formula after adding the tap.

```sh
brew trust --formula clmntgq/lazysota/lazysota
brew install lazysota
```

To upgrade, run `brew update` and then `brew upgrade clmntgq/lazysota/lazysota`.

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

## Keyboard shortcuts

| Key | Action |
| --- | --- |
| `1`–`4` | Open Briefing, News, Technology, or Papers |
| `↑` / `↓`, `k` / `j` | Move through items |
| `Enter` | Open or close the detail view on a narrow terminal |
| `Page Up` / `Page Down` | Scroll through the detail view |
| `o` | Open the source in your browser |
| `r` | Refresh the feeds |
| `l` | Switch between English and French for the current session |
| `q` | Quit |

Use `lazysota -lang fr` to launch in French.

## AI profile

| View | Sources |
| --- | --- |
| News | [MIT Technology Review — Artificial Intelligence](https://www.technologyreview.com/topic/artificial-intelligence/) |
| Technology | [Hugging Face Blog](https://huggingface.co/blog), [Simon Willison's AI posts](https://simonwillison.net/tags/ai/) |
| Papers | [arXiv — Artificial Intelligence and Machine Learning](https://rss.arxiv.org/rss/cs.AI+cs.LG), [Journal of Machine Learning Research](https://www.jmlr.org/) |

arXiv entries are preprints and may be awaiting peer review. The technology feeds include publisher announcements and independent commentary. The briefing presents recent items from these sources, using the text provided by each feed.

## Follow another field

Pass a JSON profile with `lazysota -profile path/to/profile.json`. Use one of the category IDs `news`, `technology`, or `papers` for each source. Profiles have separate local caches.

```json
{
  "name": "AI research",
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

- Group coverage of the same development and generate a cited synthesis across sources.
- Highlight what changed since the last visit and let users follow topics.
- Add community-maintained profiles and more interface languages.
