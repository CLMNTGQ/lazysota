package feeds

import (
	"strings"
	"unicode"

	"golang.org/x/net/html"
)

func nodeAttr(node *html.Node, key string) string {
	for _, attr := range node.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func findNode(node *html.Node, match func(*html.Node) bool) *html.Node {
	if node == nil {
		return nil
	}
	if node.Type == html.ElementNode && match(node) {
		return node
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if found := findNode(child, match); found != nil {
			return found
		}
	}
	return nil
}

func feedBody(raw string) string {
	root, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return ""
	}
	text := htmlText(root)
	if len(text) > maxArticleText {
		return ""
	}
	return text
}

func htmlText(root *html.Node) string {
	var blocks []string
	var paragraph strings.Builder
	flush := func() {
		if text := SafeText(paragraph.String()); text != "" {
			blocks = append(blocks, text)
		}
		paragraph.Reset()
	}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node == nil {
			return
		}
		if node.Type == html.TextNode {
			paragraph.WriteString(node.Data)
			return
		}
		if node.Type == html.CommentNode {
			return
		}
		switch node.Data {
		case "script", "head", "style", "nav", "button", "svg", "noscript":
			return
		case "br", "hr":
			flush()
			return
		case "pre":
			flush()
			var code strings.Builder
			var literal func(*html.Node)
			literal = func(n *html.Node) {
				if n.Type == html.TextNode {
					code.WriteString(n.Data)
				}
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					literal(c)
				}
			}
			literal(node)
			value := strings.Map(func(r rune) rune {
				switch r {
				case '\t':
					return ' '
				case '\n':
					return r
				}
				if unicode.IsControl(r) {
					return -1
				}
				return r
			}, code.String())
			if strings.TrimSpace(value) != "" {
				blocks = append(blocks, strings.Trim(value, "\n"))
			}
			return
		case "math":
			if formula := nodeAttr(node, "alttext"); formula != "" {
				paragraph.WriteString(formula)
				return
			}
		case "img":
			if alt := strings.TrimSpace(nodeAttr(node, "alt")); alt != "" {
				paragraph.WriteString(" [" + alt + "] ")
			}
			return
		case "td", "th":
			if paragraph.Len() > 0 {
				paragraph.WriteString(" | ")
			}
		}
		block := strings.Contains(" address article blockquote dd div dl dt figcaption figure h1 h2 h3 h4 h5 h6 li ol p section table tr ul ", " "+node.Data+" ")
		if block {
			flush()
		}
		if node.Data == "li" {
			paragraph.WriteString("• ")
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		if block {
			flush()
		}
	}
	walk(root)
	flush()
	return strings.Join(blocks, "\n\n")
}
