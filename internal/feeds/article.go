package feeds

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	readability "codeberg.org/readeck/go-readability/v2"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

const (
	maxArticleDownload = 24 << 20
	maxArticleText     = 2 << 20
)

var errArticleUnavailable = errors.New("no readable article text")

type ArticleText struct {
	Text   string
	Format string
}

func ArticleKey(entry Entry) string {
	if entry.Paper != nil {
		return entry.Paper.PDF()
	}
	return entry.URL
}

func LoadArticle(ctx context.Context, entry Entry, cachePath string, refresh bool) (ArticleText, error) {
	cache := ""
	var cached ArticleText
	if cachePath != "" {
		key := sha256.Sum256([]byte(ArticleKey(entry)))
		cache = filepath.Join(filepath.Dir(cachePath), "articles", fmt.Sprintf("%x.json", key[:16]))
		if data, err := os.ReadFile(cache); err == nil && len(data) <= maxArticleText*2 {
			var stored ArticleText
			if err := json.Unmarshal(data, &stored); err == nil && stored.Text != "" {
				if !refresh {
					return stored, nil
				}
				cached = stored
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	client := &http.Client{
		Timeout: 12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 || !ValidURL(req.URL.String()) {
				return errArticleUnavailable
			}
			return nil
		},
	}
	value, err := fetchArticle(ctx, client, entry)
	if err != nil {
		if cached.Text != "" {
			return cached, nil
		}
		if entry.Body != "" {
			return ArticleText{Text: entry.Body, Format: "feed"}, nil
		}
		return ArticleText{}, err
	}
	if len(entry.Body) > len(value.Text) {
		return ArticleText{Text: entry.Body, Format: "feed"}, nil
	}
	if cache != "" {
		_ = saveCache(cache, value)
	}
	return value, nil
}

func fetchArticle(ctx context.Context, client *http.Client, entry Entry) (ArticleText, error) {
	if entry.Paper != nil {
		target := strings.Replace(entry.Paper.PDF(), "/pdf/", "/html/", 1)
		if result, err := readArticleURL(ctx, client, target, true); err == nil {
			return result, nil
		}
		return readArticleURL(ctx, client, entry.Paper.PDF(), false)
	}
	return readArticleURL(ctx, client, entry.URL, false)
}

func readArticleURL(ctx context.Context, client *http.Client, address string, arxivHTML bool) (ArticleText, error) {
	body, contentType, final, err := articlePage(ctx, client, address)
	if err != nil {
		return ArticleText{}, err
	}
	if bytes.HasPrefix(body, []byte("%PDF-")) {
		content, err := pdfText(ctx, body)
		return ArticleText{Text: content, Format: "pdf"}, err
	}
	if arxivHTML && !strings.HasPrefix(final.Path, "/html/") ||
		isArxivHost(final.Hostname()) && strings.HasPrefix(final.Path, "/pdf/") {
		return ArticleText{}, errArticleUnavailable
	}
	input, err := charset.NewReader(bytes.NewReader(body), contentType)
	if err != nil {
		return ArticleText{}, err
	}
	doc, err := html.Parse(input)
	if err != nil || restrictedArticle(doc) {
		return ArticleText{}, errArticleUnavailable
	}

	// Journal pages often contain only metadata and link to the full text as PDF.
	if !arxivHTML {
		if reference := articleMeta(doc, "citation_pdf_url"); reference != "" {
			if pdfURL, err := final.Parse(reference); err == nil &&
				pdfURL.Hostname() == final.Hostname() && ValidURL(pdfURL.String()) && pdfURL.String() != final.String() {
				payload, _, _, err := articlePage(ctx, client, pdfURL.String())
				if err == nil && bytes.HasPrefix(payload, []byte("%PDF-")) {
					content, err := pdfText(ctx, payload)
					if err == nil {
						return ArticleText{Text: content, Format: "pdf"}, nil
					}
				}
				// A journal's landing-page abstract is already present in the feed.
				return ArticleText{}, errArticleUnavailable
			}
		}
	}
	var content *html.Node
	if arxivHTML {
		content = findNode(doc, func(n *html.Node) bool {
			return n.Data == "article" || strings.Contains(" "+nodeAttr(n, "class")+" ", " ltx_document ")
		})
	} else {
		article, err := readability.FromDocument(doc, final)
		if err == nil {
			content = article.Node
		}
	}
	text := htmlText(content)
	if len(text) < 80 || len(text) > maxArticleText {
		return ArticleText{}, errArticleUnavailable
	}
	return ArticleText{Text: text, Format: "html"}, nil
}

func articlePage(ctx context.Context, client *http.Client, address string) ([]byte, string, *url.URL, error) {
	if !ValidURL(address) {
		return nil, "", nil, errArticleUnavailable
	}
	target, _ := url.Parse(address)
	release, err := acquireArxiv(ctx, target)
	if err != nil {
		return nil, "", nil, err
	}
	defer release()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, "", nil, err
	}
	req.Header.Set("User-Agent", "LazySOTA (+https://github.com/CLMNTGQ/lazysota)")
	req.Header.Set("Accept", "text/html, application/xhtml+xml, application/pdf")
	response, err := client.Do(req)
	if err != nil {
		return nil, "", nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, "", nil, fmt.Errorf("HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxArticleDownload+1))
	if err != nil {
		return nil, "", nil, err
	}
	if len(body) > maxArticleDownload {
		return nil, "", nil, errArticleUnavailable
	}
	return body, response.Header.Get("Content-Type"), response.Request.URL, nil
}

func pdfText(ctx context.Context, data []byte) (string, error) {
	cmd := exec.CommandContext(ctx, "pdftotext", "-enc", "UTF-8", "-nopgbrk", "-", "-")
	cmd.Stdin = bytes.NewReader(data)
	var raw articleBuffer
	cmd.Stdout = &raw
	if err := cmd.Run(); err != nil {
		return "", err
	}
	lines := strings.Split(raw.String(), "\n")
	for i, line := range lines {
		lines[i] = SafeText(line)
	}
	if text := strings.TrimSpace(strings.Join(lines, "\n")); text != "" {
		return text, nil
	}
	return "", errArticleUnavailable
}

type articleBuffer struct{ bytes.Buffer }

func (b *articleBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > maxArticleText {
		return 0, errArticleUnavailable
	}
	return b.Buffer.Write(p)
}

func articleMeta(doc *html.Node, name string) string {
	node := findNode(doc, func(n *html.Node) bool {
		return n.Data == "meta" && strings.EqualFold(nodeAttr(n, "name"), name)
	})
	if node == nil {
		return ""
	}
	return nodeAttr(node, "content")
}

func restrictedArticle(doc *html.Node) bool {
	if strings.EqualFold(articleMeta(doc, "isAccessibleForFree"), "false") {
		return true
	}
	return findNode(doc, func(n *html.Node) bool {
		if n.Data != "script" || n.FirstChild == nil || nodeAttr(n, "type") != "application/ld+json" {
			return false
		}
		var data bytes.Buffer
		if err := json.Compact(&data, []byte(n.FirstChild.Data)); err != nil {
			return false
		}
		return bytes.Contains(data.Bytes(), []byte(`"isAccessibleForFree":false`)) ||
			bytes.Contains(data.Bytes(), []byte(`"isAccessibleForFree":"False"`)) ||
			bytes.Contains(data.Bytes(), []byte(`"isAccessibleForFree":"false"`))
	}) != nil
}
