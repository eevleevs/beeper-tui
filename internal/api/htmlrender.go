package api

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
	"golang.org/x/net/html"
)

// urlRe matches bare http/https URLs. It stops at whitespace, angle brackets,
// quotes, parens, and brackets. Trailing punctuation (.,;:) is excluded.
var urlRe = regexp.MustCompile(`https?://[^\s<>"')\]]+[^\s<>"')\].,;:!?)\]]`)

// renderHTML converts a Matrix-style HTML string into a terminal-styled string
// using ANSI escape codes via Lipgloss. It handles the common inline formatting
// tags from the Matrix spec and strips reply fallback markup.
func renderHTML(s string) string {
	if strings.TrimSpace(s) == "" {
		return s
	}
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return s
	}
	var b strings.Builder
	renderNode(&b, doc, false)
	return b.String()
}

func renderNode(w io.Writer, n *html.Node, insideLink bool) {
	switch n.Type {
	case html.TextNode:
		renderTextNode(w, n, insideLink)
	case html.ElementNode:
		renderElement(w, n, insideLink)
	case html.DocumentNode:
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(w, c, insideLink)
		}
	}
}

// renderTextNode writes a text node. If we are not inside an <a> element and
// the text contains bare URLs, it linkifies them by re-parsing the linked
// fragment and rendering the result.
func renderTextNode(w io.Writer, n *html.Node, insideLink bool) {
	if insideLink {
		io.WriteString(w, n.Data)
		return
	}
	linked := urlRe.ReplaceAllString(n.Data, `<a href="$0">$0</a>`)
	if linked == n.Data {
		io.WriteString(w, n.Data)
		return
	}
	// URL found — parse the linked HTML fragment and render it inline.
	frag, err := html.Parse(strings.NewReader(linked))
	if err != nil {
		io.WriteString(w, n.Data)
		return
	}
	renderNode(w, frag, false)
}

func renderElement(w io.Writer, n *html.Node, insideLink bool) {
	tag := strings.ToLower(n.Data)

	switch tag {
	case "mx-reply":
		return
	case "br":
		io.WriteString(w, "\n")
		return
	case "p":
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(w, c, insideLink)
		}
		io.WriteString(w, "\n\n")
		return
	case "a":
		renderLink(w, n)
		return
	case "span":
		if _, ok := attrVal(n, "data-mx-spoiler"); ok {
			style := lipgloss.NewStyle().Faint(true)
			io.WriteString(w, style.Render(renderChildren(n, true)))
			return
		}
	case "b", "strong":
		style := lipgloss.NewStyle().Bold(true)
		io.WriteString(w, style.Render(renderChildren(n, insideLink)))
		return
	case "i", "em":
		style := lipgloss.NewStyle().Italic(true)
		io.WriteString(w, style.Render(renderChildren(n, insideLink)))
		return
	case "u":
		style := lipgloss.NewStyle().Underline(true)
		io.WriteString(w, style.Render(renderChildren(n, insideLink)))
		return
	case "s", "del", "strike":
		style := lipgloss.NewStyle().Strikethrough(true)
		io.WriteString(w, style.Render(renderChildren(n, insideLink)))
		return
	case "code":
		style := lipgloss.NewStyle().Faint(true)
		io.WriteString(w, style.Render(renderChildren(n, insideLink)))
		return
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		renderNode(w, c, insideLink)
	}
}

func renderLink(w io.Writer, n *html.Node) {
	href, _ := attrVal(n, "href")
	text := renderChildren(n, true)
	if href == "" {
		io.WriteString(w, text)
		return
	}
	fmt.Fprintf(w, "\033]8;;%s\033\\%s\033]8;;\033\\", href, text)
}

func renderChildren(n *html.Node, insideLink bool) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		renderNode(&b, c, insideLink)
	}
	return b.String()
}

func attrVal(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if strings.ToLower(a.Key) == key {
			return a.Val, true
		}
	}
	return "", false
}

// RenderTextForTest exposes the HTML rendering pipeline for tests in other packages.
func RenderTextForTest(s string) string {
	return renderHTML(s)
}
