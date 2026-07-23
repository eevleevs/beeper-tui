package api

import (
	"strings"
	"testing"
)

func TestRenderHTML_PlainText(t *testing.T) {
	in := "hello world"
	if got := renderHTML(in); got != in {
		t.Errorf("renderHTML(%q) = %q, want %q", in, got, in)
	}
}

func TestRenderHTML_NoHTMLPassthrough(t *testing.T) {
	in := "no tags here & stuff"
	if got := renderHTML(in); got != in {
		t.Errorf("renderHTML(%q) = %q, want %q", in, got, in)
	}
}

func TestRenderHTML_Bold(t *testing.T) {
	got := renderHTML("<b>bold</b>")
	if !strings.Contains(got, "bold") {
		t.Errorf("bold text missing from output: %q", got)
	}
	if !strings.Contains(got, "\033[1m") {
		t.Errorf("expected bold ANSI escape (\\033[1m) in output: %q", got)
	}
}

func TestRenderHTML_Strong(t *testing.T) {
	got := renderHTML("<strong>strong</strong>")
	if !strings.Contains(got, "\033[1m") {
		t.Errorf("expected bold ANSI escape for <strong>: %q", got)
	}
}

func TestRenderHTML_Italic(t *testing.T) {
	got := renderHTML("<i>italic</i>")
	if !strings.Contains(got, "\033[3m") {
		t.Errorf("expected italic ANSI escape (\\033[3m): %q", got)
	}
}

func TestRenderHTML_Em(t *testing.T) {
	got := renderHTML("<em>emphasized</em>")
	if !strings.Contains(got, "\033[3m") {
		t.Errorf("expected italic ANSI escape for <em>: %q", got)
	}
}

func TestRenderHTML_Underline(t *testing.T) {
	got := renderHTML("<u>underline</u>")
	if !strings.Contains(got, "\033[4") {
		t.Errorf("expected underline ANSI escape (\\033[4..): %q", got)
	}
}

func TestRenderHTML_Strikethrough(t *testing.T) {
	for _, tag := range []string{"s", "del", "strike"} {
		got := renderHTML("<" + tag + ">struck</" + tag + ">")
		if !strings.Contains(got, "\033[9m") {
			t.Errorf("expected strikethrough ANSI escape (\\033[9m) for <%s>: %q", tag, got)
		}
	}
}

func TestRenderHTML_Code(t *testing.T) {
	got := renderHTML("<code>inline</code>")
	if !strings.Contains(got, "\033[2m") {
		t.Errorf("expected faint ANSI escape (\\033[2m) for <code>: %q", got)
	}
	if !strings.Contains(got, "inline") {
		t.Errorf("code text missing: %q", got)
	}
}

func TestRenderHTML_Link(t *testing.T) {
	got := renderHTML("<a href=\"https://example.com\">click me</a>")
	if !strings.Contains(got, "click me") {
		t.Errorf("link text missing: %q", got)
	}
	if !strings.Contains(got, "\033]8;;https://example.com\033\\") {
		t.Errorf("expected OSC 8 hyperlink escape for href: %q", got)
	}
	if !strings.Contains(got, "\033]8;;\033\\") {
		t.Errorf("expected OSC 8 closing escape: %q", got)
	}
}

func TestRenderHTML_LinkEmptyHref(t *testing.T) {
	got := renderHTML("<a href=\"\">text</a>")
	if !strings.Contains(got, "text") {
		t.Errorf("link text missing for empty href: %q", got)
	}
	if strings.Contains(got, "\033]8;;") {
		t.Errorf("should not produce OSC 8 for empty href: %q", got)
	}
}

func TestRenderHTML_Br(t *testing.T) {
	got := renderHTML("line1<br>line2")
	if !strings.Contains(got, "line1\nline2") {
		t.Errorf("expected newline from <br>: %q", got)
	}
}

func TestRenderHTML_P(t *testing.T) {
	got := renderHTML("<p>first</p><p>second</p>")
	if !strings.Contains(got, "first") || !strings.Contains(got, "second") {
		t.Errorf("paragraph text missing: %q", got)
	}
	if !strings.Contains(got, "\n\n") {
		t.Errorf("expected double newline between paragraphs: %q", got)
	}
}

func TestRenderHTML_MxReplyStripped(t *testing.T) {
	got := renderHTML("<mx-reply><blockquote>quoted</blockquote></mx-reply>visible")
	if strings.Contains(got, "quoted") {
		t.Errorf("mx-reply content should be stripped: %q", got)
	}
	if !strings.Contains(got, "visible") {
		t.Errorf("content after mx-reply should be preserved: %q", got)
	}
}

func TestRenderHTML_MxReplyNested(t *testing.T) {
	got := renderHTML("before<mx-reply><blockquote><p>nested</p></blockquote></mx-reply>after")
	if strings.Contains(got, "nested") {
		t.Errorf("nested mx-reply content should be stripped: %q", got)
	}
	if !strings.Contains(got, "before") || !strings.Contains(got, "after") {
		t.Errorf("surrounding text should be preserved: %q", got)
	}
}

func TestRenderHTML_NestedBoldItalic(t *testing.T) {
	got := renderHTML("<b><i>both</i></b>")
	if !strings.Contains(got, "\033[1m") {
		t.Errorf("expected bold escape in nested output: %q", got)
	}
	if !strings.Contains(got, "\033[3m") {
		t.Errorf("expected italic escape in nested output: %q", got)
	}
	if !strings.Contains(got, "both") {
		t.Errorf("text content missing in nested output: %q", got)
	}
}

func TestRenderHTML_Spoiler(t *testing.T) {
	got := renderHTML("<span data-mx-spoiler>secret</span>")
	if !strings.Contains(got, "secret") {
		t.Errorf("spoiler text missing: %q", got)
	}
	if !strings.Contains(got, "\033[2m") {
		t.Errorf("expected faint ANSI escape for spoiler: %q", got)
	}
}

func TestRenderHTML_UnknownTagsPassthrough(t *testing.T) {
	for _, tag := range []string{"div", "table", "tr", "td", "h1", "blockquote", "ul", "ol", "li"} {
		got := renderHTML("<" + tag + ">content</" + tag + ">")
		if !strings.Contains(got, "content") {
			t.Errorf("content missing for <%s>: %q", tag, got)
		}
	}
}

func TestRenderHTML_MixedContent(t *testing.T) {
	in := "hello <b>world</b> and <i>friends</i>"
	got := renderHTML(in)
	if !strings.Contains(got, "hello") {
		t.Errorf("text before tags missing: %q", got)
	}
	if !strings.Contains(got, "\033[1m") {
		t.Errorf("bold escape missing: %q", got)
	}
	if !strings.Contains(got, "\033[3m") {
		t.Errorf("italic escape missing: %q", got)
	}
}

func TestRenderHTML_EmptyString(t *testing.T) {
	if got := renderHTML(""); got != "" {
		t.Errorf("renderHTML(\"\") = %q, want empty", got)
	}
}

func TestRenderHTML_WhitespaceOnly(t *testing.T) {
	in := "   \t  "
	if got := renderHTML(in); got != in {
		t.Errorf("renderHTML(%q) = %q, want %q", in, got, in)
	}
}

func TestLinkifyURLs_BareHTTPS(t *testing.T) {
	in := "check https://example.com out"
	got := renderHTML(in)
	if !strings.Contains(got, "\033]8;;https://example.com\033\\") {
		t.Errorf("expected OSC 8 hyperlink for bare URL: %q", got)
	}
	if !strings.Contains(got, "check") {
		t.Errorf("surrounding text missing: %q", got)
	}
}

func TestLinkifyURLs_BareHTTP(t *testing.T) {
	in := "go to http://example.com now"
	got := renderHTML(in)
	if !strings.Contains(got, "\033]8;;http://example.com\033\\") {
		t.Errorf("expected OSC 8 hyperlink for http URL: %q", got)
	}
}

func TestLinkifyURLs_TrailingPeriod(t *testing.T) {
	in := "see https://example.com."
	got := renderHTML(in)
	if !strings.Contains(got, "\033]8;;https://example.com\033\\") {
		t.Errorf("expected OSC 8 hyperlink: %q", got)
	}
	if !strings.Contains(got, ".") {
		t.Errorf("trailing period should remain: %q", got)
	}
}

func TestLinkifyURLs_TrailingComma(t *testing.T) {
	in := "see https://example.com, ok"
	got := renderHTML(in)
	if !strings.Contains(got, "\033]8;;https://example.com\033\\") {
		t.Errorf("expected OSC 8 hyperlink: %q", got)
	}
}

func TestLinkifyURLs_MultipleURLs(t *testing.T) {
	in := "see https://a.com and http://b.com"
	got := renderHTML(in)
	if !strings.Contains(got, "\033]8;;https://a.com\033\\") {
		t.Errorf("first URL not linked: %q", got)
	}
	if !strings.Contains(got, "\033]8;;http://b.com\033\\") {
		t.Errorf("second URL not linked: %q", got)
	}
}

func TestLinkifyURLs_NoURLs(t *testing.T) {
	in := "just plain text here"
	if got := renderHTML(in); got != in {
		t.Errorf("renderHTML(%q) = %q, want unchanged", in, got)
	}
}

func TestLinkifyURLs_AlreadyInAnchor(t *testing.T) {
	in := "<a href=\"https://example.com\">click</a>"
	got := renderHTML(in)
	if !strings.Contains(got, "click") {
		t.Errorf("link text should be preserved: %q", got)
	}
	if !strings.Contains(got, "\033]8;;https://example.com\033\\") {
		t.Errorf("should contain an OSC 8 link: %q", got)
	}
}

func TestLinkifyURLs_DoesNotCorruptHref(t *testing.T) {
	in := "<a href=\"https://matrix.to/#/@user:beeper.com\" rel=\"noopener noreferrer\" target=\"_blank\">Giulio Malventi sei sempre qui o sei già nel freddo nord??</a>"
	got := renderHTML(in)
	if !strings.Contains(got, "Giulio Malventi") {
		t.Errorf("link text missing: %q", got)
	}
	if !strings.Contains(got, "\033]8;;https://matrix.to/#/@user:beeper.com\033\\") {
		t.Errorf("expected OSC 8 hyperlink for href: %q", got)
	}
	if strings.Count(got, "matrix.to") > 1 {
		t.Errorf("URL should not be duplicated: %q", got)
	}
}

func TestLinkifyURLs_BareURLNotDoubleLinked(t *testing.T) {
	in := "check https://example.com out"
	got := renderHTML(in)
	if !strings.Contains(got, "check") {
		t.Errorf("surrounding text missing: %q", got)
	}
	if !strings.Contains(got, "\033]8;;https://example.com\033\\") {
		t.Errorf("expected OSC 8 hyperlink for bare URL: %q", got)
	}
	// The URL appears in both the href (OSC 8) and as visible link text — that's
	// correct. Verify we don't produce nested/duplicate <a> markup.
	if strings.Contains(got, "<a") {
		t.Errorf("raw HTML tags should not appear in rendered output: %q", got)
	}
}
