package api

import (
	"fmt"
	"io"
	"strings"

	"charm.land/lipgloss/v2"
	"golang.org/x/net/html"
)

// renderHTML converts a Matrix-style HTML string into a terminal-styled string
// using ANSI escape codes via Lipgloss. It handles the common inline formatting
// tags from the Matrix spec and strips reply fallback markup.
func renderHTML(s string) string {
	if !strings.ContainsAny(s, "<>&") {
		return s
	}
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		return s
	}
	var b strings.Builder
	renderNode(&b, doc)
	return b.String()
}

func renderNode(w io.Writer, n *html.Node) {
	switch n.Type {
	case html.TextNode:
		io.WriteString(w, n.Data)
	case html.ElementNode:
		renderElement(w, n)
	case html.DocumentNode:
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(w, c)
		}
	}
}

func renderElement(w io.Writer, n *html.Node) {
	tag := strings.ToLower(n.Data)

	switch tag {
	case "mx-reply":
		return
	case "br":
		io.WriteString(w, "\n")
		return
	case "p":
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(w, c)
		}
		io.WriteString(w, "\n\n")
		return
	case "a":
		renderLink(w, n)
		return
	case "span":
		if _, ok := attrVal(n, "data-mx-spoiler"); ok {
			style := lipgloss.NewStyle().Faint(true)
			io.WriteString(w, style.Render(renderChildren(n)))
			return
		}
	case "b", "strong":
		style := lipgloss.NewStyle().Bold(true)
		io.WriteString(w, style.Render(renderChildren(n)))
		return
	case "i", "em":
		style := lipgloss.NewStyle().Italic(true)
		io.WriteString(w, style.Render(renderChildren(n)))
		return
	case "u":
		style := lipgloss.NewStyle().Underline(true)
		io.WriteString(w, style.Render(renderChildren(n)))
		return
	case "s", "del", "strike":
		style := lipgloss.NewStyle().Strikethrough(true)
		io.WriteString(w, style.Render(renderChildren(n)))
		return
	case "code":
		style := lipgloss.NewStyle().Faint(true)
		io.WriteString(w, style.Render(renderChildren(n)))
		return
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		renderNode(w, c)
	}
}

func renderLink(w io.Writer, n *html.Node) {
	href, _ := attrVal(n, "href")
	text := renderChildren(n)
	if href == "" {
		io.WriteString(w, text)
		return
	}
	fmt.Fprintf(w, "\033]8;;%s\033\\%s\033]8;;\033\\", href, text)
}

func renderChildren(n *html.Node) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		renderNode(&b, c)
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
