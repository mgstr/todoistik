package web

import (
	"bytes"
	"html/template"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Markdown in a body.
//
// A capture's body, a description, the material under a reference item's first
// line: each is stored exactly as it arrived, and this is only how it is shown
// on an item's own screen — never in a list, and never on the first line, which
// is the item's name wherever it is read (design.md, "Formatted bodies"). It
// lives beside links.go for the reason that file gives: nothing here parses a
// field out of the text or writes anything back.
//
// It exists because the inbox is also where a program sends what it wants read
// — a spending summary, a week of geocaching — and a table typed as rows of `|`
// is a table nobody reads. Markdown is the format an agent writes without being
// taught, and the one that still reads as text in every place that does not
// render it: a Telegram reply, a mail, the filter line.
//
// Four departures from a stock renderer, each for a rule the app already has:
//   - a line break in the source is a line break on the screen. A body keeps the
//     breaks it arrived with (implementation.md, "The processing screen"), and a reminder's
//     note written as three lines must not become one paragraph because it
//     happens to be parsed as Markdown now
//   - raw HTML is shown as the characters it is, never obeyed. The text comes
//     from outside — mail, a chat bot, any script holding the token — so markup
//     in it is either a mistake or an attack, and showing it is right for both
//   - a link is live only where links.go would make it live: an explicit
//     `https://`. And a labelled link shows its label *and* where it goes, as
//     the same chip the item's links get beside a box, because a link whose
//     label differs from where it goes is the one thing a link may never be
//   - an image is never fetched. It is shown as its description and a link,
//     because a remote image in a body is a request the app makes on the
//     sender's behalf every time the item is opened
var md = goldmark.New(
	goldmark.WithExtensions(extension.Table, extension.Strikethrough),
	goldmark.WithRendererOptions(
		html.WithHardWraps(),
		renderer.WithNodeRenderers(util.Prioritized(mdRenderer{}, 100)),
	),
)

// markdown is a body as it reads rendered. Empty text renders nothing.
func markdown(s string) template.HTML {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	var b bytes.Buffer
	if err := md.Convert([]byte(s), &b); err != nil {
		// the text is still worth showing, so show it as it was written
		return linkify(s)
	}
	return template.HTML(b.String())
}

// formatted says whether rendering would show anything a box of the same text
// does not: a table, a list, emphasis, a heading. It is what decides whether an
// item's page draws the rendered body under its box at all — an account number
// or a two-line note is the same thing rendered and raw, and drawing it twice
// would be clutter.
func formatted(s string) bool {
	if strings.TrimSpace(s) == "" {
		return false
	}
	doc := md.Parser().Parse(text.NewReader([]byte(s)))
	found := false
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n.Kind() {
		case ast.KindDocument, ast.KindParagraph, ast.KindText, ast.KindString,
			ast.KindTextBlock, ast.KindAutoLink:
			return ast.WalkContinue, nil
		}
		found = true
		return ast.WalkStop, nil
	})
	return found
}

// body is the part of an item's text that renders: everything under the first
// line. The first line is the item's name, and stays plain text everywhere.
func body(s string) string {
	_, rest, _ := strings.Cut(s, "\n")
	return strings.TrimLeft(rest, "\n")
}

type mdRenderer struct{}

func (mdRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindText, mdText)
	reg.Register(ast.KindLink, mdLink)
	reg.Register(ast.KindImage, mdLink)
	reg.Register(ast.KindAutoLink, mdAutoLink)
	reg.Register(ast.KindRawHTML, mdRawHTML)
	reg.Register(ast.KindHTMLBlock, mdHTMLBlock)
}

// plainOf is a node's text with escapes resolved, the way a reader sees it.
func plainOf(v []byte) string {
	v = util.UnescapePunctuations(v)
	v = util.ResolveNumericReferences(v)
	v = util.ResolveEntityNames(v)
	return string(v)
}

// mdText is prose, with its bare `https://` links live exactly as linkify makes
// them anywhere else in the app.
func mdText(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.Text)
	v := n.Segment.Value(src)
	if n.IsRaw() {
		_, _ = w.WriteString(template.HTMLEscapeString(string(v)))
	} else {
		_, _ = w.WriteString(string(linkify(plainOf(v))))
	}
	if n.HardLineBreak() || n.SoftLineBreak() {
		_, _ = w.WriteString("<br>\n")
	}
	return ast.WalkContinue, nil
}

// labelOf is the words a link or an image is written with, as plain text.
func labelOf(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := c.(type) {
		case *ast.Text:
			b.WriteString(plainOf(t.Segment.Value(src)))
			if t.SoftLineBreak() || t.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

// chip is a link drawn the way a link beside a box is drawn: a shortened
// address, the whole one as its title — or, when the address is not one the app
// makes live, the address as the words it is.
func chip(w util.BufWriter, u string) {
	if spans := findLinks(u); len(spans) == 1 && spans[0] == [2]int{0, len(u)} {
		e := template.HTMLEscapeString(u)
		_, _ = w.WriteString(`<a class="badge ext" href="` + e + `" title="` + e +
			`" target="_blank" rel="noopener noreferrer">` +
			template.HTMLEscapeString(linkLabel(u)) + `</a>`)
		return
	}
	_, _ = w.WriteString(`<span class="muted">` + template.HTMLEscapeString(u) + `</span>`)
}

func mdLink(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	var dest string
	switch n := node.(type) {
	case *ast.Link:
		dest = string(n.Destination)
	case *ast.Image:
		dest = string(n.Destination)
	}
	label := strings.TrimSpace(labelOf(node, src))
	if label != "" && label != dest {
		_, _ = w.WriteString(template.HTMLEscapeString(label) + " ")
	}
	chip(w, dest)
	return ast.WalkSkipChildren, nil
}

func mdAutoLink(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.AutoLink)
	_, _ = w.WriteString(string(linkify(string(n.URL(src)))))
	return ast.WalkSkipChildren, nil
}

func mdRawHTML(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.RawHTML)
	for i := 0; i < n.Segments.Len(); i++ {
		s := n.Segments.At(i)
		_, _ = w.WriteString(template.HTMLEscapeString(string(s.Value(src))))
	}
	return ast.WalkSkipChildren, nil
}

func mdHTMLBlock(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.HTMLBlock)
	var b strings.Builder
	for i := 0; i < n.Lines().Len(); i++ {
		l := n.Lines().At(i)
		b.Write(l.Value(src))
	}
	if n.HasClosure() {
		b.Write(n.ClosureLine.Value(src))
	}
	_, _ = w.WriteString(`<p>` + strings.ReplaceAll(
		template.HTMLEscapeString(strings.TrimRight(b.String(), "\n")), "\n", "<br>\n") + "</p>\n")
	return ast.WalkSkipChildren, nil
}
