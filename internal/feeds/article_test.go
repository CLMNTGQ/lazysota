package feeds

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadArticleReadsAndCachesPublicationText(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><head><title>Technical notes</title></head><body><nav>Site navigation</nav><article>
		<h1>Technical notes</h1><p>This guide walks through the implementation choices for a robust tool. The first section establishes the constraints and explains why measurement matters.</p>
		<h2>Results</h2><p>The final experiment finds a measurable improvement and explains the tradeoffs. The appendix documents the complete validation process for future use.</p>
		<pre><code>first := 1
  second := 2</code></pre>
		<p>This is the ending of the publication, after the sample.</p>
		</article></body></html>`)
	}))
	path := filepath.Join(t.TempDir(), "snapshot.json")
	entry := Entry{Item: Item{URL: server.URL, Excerpt: "A short excerpt."}}
	full, err := LoadArticle(context.Background(), entry, path, false)
	server.Close()
	if err != nil || full.Format != "html" || !strings.Contains(full.Text, "ending of the publication") ||
		!strings.Contains(full.Text, "Results\n\nThe final") || !strings.Contains(full.Text, "first := 1\n  second := 2") ||
		strings.Contains(full.Text, "Site navigation") {
		t.Fatalf("incomplete article or lost formatting: %+v / %v", full, err)
	}
	cached, err := LoadArticle(context.Background(), entry, path, false)
	if err != nil || cached != full {
		t.Fatalf("cached article not available offline: %+v / %v", cached, err)
	}
}

func TestLoadArticleUsesJournalPDF(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("Poppler is not installed")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/paper":
			fmt.Fprint(w, `<html><head><meta name="citation_pdf_url" content="/paper.pdf"></head><body>An abstract.</body></html>`)
		case "/paper.pdf":
			w.Header().Set("Content-Type", "application/pdf")
			w.Write(pdfFixture())
		}
	}))
	defer server.Close()
	entry := Entry{Item: Item{URL: server.URL + "/paper"}}
	full, err := LoadArticle(context.Background(), entry, "", false)
	if err != nil || full.Format != "pdf" || !strings.Contains(full.Text, "The final section") {
		t.Fatalf("journal PDF not extracted: %+v / %v", full, err)
	}

}

func TestLoadArticleHandlesRestrictedPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><script type="application/ld+json">{"isAccessibleForFree": false}</script></head><body><article><p>Restricted article.</p></article></body></html>`)
	}))
	defer server.Close()
	entry := Entry{Item: Item{URL: server.URL}}
	if _, err := LoadArticle(context.Background(), entry, "", false); err == nil {
		t.Fatal("restricted HTML must fall back to the source excerpt")
	}
	entry.Body = "Content supplied by the feed."
	full, err := LoadArticle(context.Background(), entry, "", false)
	if err != nil || full.Format != "feed" || full.Text != entry.Body {
		t.Fatalf("published feed fallback failed: %+v / %v", full, err)
	}
}

func pdfFixture() []byte {
	stream := "BT /F1 12 Tf 72 700 Td (The final section of the paper.) Tj ET\n"
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Count 1 /Kids [3 0 R] >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream),
	}
	var doc bytes.Buffer
	doc.WriteString("%PDF-1.4\n")
	var offsets []int
	for i, object := range objects {
		offsets = append(offsets, doc.Len())
		fmt.Fprintf(&doc, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xref := doc.Len()
	fmt.Fprintf(&doc, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&doc, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&doc, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return doc.Bytes()
}
