package web

import (
	"strings"
	"testing"
)

// The rules markdown.go departs from a stock renderer for, each pinned — see
// design.md, "Formatted bodies".

func TestMarkdownRendersATable(t *testing.T) {
	got := string(markdown("| Category | Today |\n|---|---:|\n| Groceries | €12.40 |"))
	for _, want := range []string{"<table>", "<th>Category</th>", `<td style="text-align:right">€12.40</td>`} {
		if !strings.Contains(got, want) {
			t.Errorf("want %q in\n%s", want, got)
		}
	}
}

func TestMarkdownKeepsLineBreaks(t *testing.T) {
	got := string(markdown("milk\nthe good coffee"))
	if !strings.Contains(got, "milk<br>") {
		t.Errorf("a single line break must stay a break, got\n%s", got)
	}
}

func TestMarkdownShowsRawHTMLAsText(t *testing.T) {
	for _, in := range []string{
		`<script>alert(1)</script>`,
		"text <img src=x onerror=alert(1)> more",
		`<a href="javascript:alert(1)">x</a>`,
	} {
		got := string(markdown(in))
		if strings.Contains(got, "<script") || strings.Contains(got, "<img") || strings.Contains(got, `<a href="javascript`) {
			t.Errorf("raw HTML obeyed for %q:\n%s", in, got)
		}
		if !strings.Contains(got, "&lt;") {
			t.Errorf("raw HTML should be shown as text for %q:\n%s", in, got)
		}
	}
}

func TestMarkdownLinksOnlyHTTPS(t *testing.T) {
	got := string(markdown("see https://example.com/a. and http://example.com/b"))
	if !strings.Contains(got, `<a class="ext" href="https://example.com/a"`) {
		t.Errorf("bare https link should be live:\n%s", got)
	}
	if strings.Contains(got, `href="http://`) {
		t.Errorf("http link must stay words:\n%s", got)
	}
}

func TestMarkdownLabelledLinkShowsWhereItGoes(t *testing.T) {
	got := string(markdown("[Bilance](https://bilance.app/report)"))
	if !strings.Contains(got, "Bilance ") || !strings.Contains(got, ">bilance.app/report</a>") {
		t.Errorf("label and destination should both show:\n%s", got)
	}
	bad := string(markdown("[click](javascript:alert(1))"))
	if strings.Contains(bad, "<a") {
		t.Errorf("non-https destination must not be a link:\n%s", bad)
	}
}

func TestMarkdownNeverFetchesAnImage(t *testing.T) {
	got := string(markdown("![chart](https://example.com/c.png)"))
	if strings.Contains(got, "<img") {
		t.Errorf("image must not be loaded:\n%s", got)
	}
	if !strings.Contains(got, "chart ") || !strings.Contains(got, `href="https://example.com/c.png"`) {
		t.Errorf("image should read as its description and a link:\n%s", got)
	}
}

func TestMarkdownBackslashEscapesResolve(t *testing.T) {
	got := string(markdown(`2 \* 3 &amp; more`))
	if !strings.Contains(got, "2 * 3 &amp; more") {
		t.Errorf("escapes should resolve once:\n%s", got)
	}
}

func TestFormatted(t *testing.T) {
	cases := map[string]bool{
		"":                                false,
		"Boiler model WX-200":             false,
		"two lines\nof a note":            false,
		"see https://example.com":         false,
		"| a | b |\n|---|---|\n| 1 | 2 |": true,
		"- one\n- two":                    true,
		"**bold**":                        true,
		"## heading":                      true,
		"[label](https://example.com)":    true,
	}
	for in, want := range cases {
		if got := formatted(in); got != want {
			t.Errorf("formatted(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestBodyIsUnderTheFirstLine(t *testing.T) {
	if got := body("Spending, Fri 27 Nov\n\n| a |\n|---|\n| 1 |"); got != "| a |\n|---|\n| 1 |" {
		t.Errorf("body = %q", got)
	}
	if got := body("one line"); got != "" {
		t.Errorf("one line has no body, got %q", got)
	}
}
