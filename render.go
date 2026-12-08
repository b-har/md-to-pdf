package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

//go:embed preview.css
var previewCSS string

// The highlighter knows Pascal only as "objectpascal". Code is more often
// marked as pascal or delphi.
func init() {
	if l := lexers.Get("objectpascal"); l != nil {
		cfg := l.Config()
		cfg.Aliases = append(cfg.Aliases, "pascal", "delphi")
		lexers.Register(l)
	}
}

func renderHTML(source []byte, title string) (string, error) {
	markdown := decodeText(source)
	front, markdown := splitFrontMatter(markdown)

	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			highlighting.NewHighlighting(
				highlighting.WithStyle("github"),
			),
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			// Raw HTML in the markdown is kept. Scripts in it do not run:
			// the page is served with a policy that forbids them.
			gmhtml.WithUnsafe(),
		),
	)

	var body bytes.Buffer
	if err := md.Convert(markdown, &body); err != nil {
		return "", fmt.Errorf("render markdown: %w", err)
	}

	var doc strings.Builder
	doc.WriteString("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n<title>")
	doc.WriteString(html.EscapeString(title))
	doc.WriteString("</title>\n<style>\n")
	doc.WriteString(previewCSS)
	doc.WriteString("\n</style>\n</head>\n<body>\n<article class=\"markdown-body\">\n")
	if front != "" {
		doc.WriteString("<pre class=\"frontmatter\">")
		doc.WriteString(html.EscapeString(front))
		doc.WriteString("</pre>\n")
	}
	doc.WriteString(markAlerts(body.String()))
	doc.WriteString("\n</article>\n</body>\n</html>\n")
	return doc.String(), nil
}

// splitFrontMatter takes a block of settings off the top of the file: a first
// line of ---, then lines that start with a key and a colon, up to a line of
// --- or ... . It returns the block without its two marker lines, and the
// rest of the file. A file that only starts with a rule is left as it is.
func splitFrontMatter(src []byte) (string, []byte) {
	lines := strings.SplitAfter(string(src), "\n")
	if len(lines) < 3 || strings.TrimRight(lines[0], " \t\r\n") != "---" {
		return "", src
	}
	if !frontKey.MatchString(lines[1]) {
		return "", src
	}
	for i := 1; i < len(lines); i++ {
		switch strings.TrimRight(lines[i], " \t\r\n") {
		case "---", "...":
			front := strings.TrimRight(strings.Join(lines[1:i], ""), "\r\n")
			return strings.ReplaceAll(front, "\r\n", "\n"), []byte(strings.Join(lines[i+1:], ""))
		}
	}
	return "", src
}

var frontKey = regexp.MustCompile(`^[A-Za-z0-9_-]+[ \t]*:`)

// A quote whose first line is [!NOTE], [!TIP], [!IMPORTANT], [!WARNING] or
// [!CAUTION] is an alert, as on GitHub. The renderer writes it as a plain
// quote that starts with that marker; this gives the quote a class and a
// title in place of the marker.
var alertStart = regexp.MustCompile(`(?i)<blockquote>\n<p>\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\][ \t]*(</p>\n|<br ?/?>\n|\n)`)

func markAlerts(body string) string {
	return alertStart.ReplaceAllStringFunc(body, func(m string) string {
		parts := alertStart.FindStringSubmatch(m)
		kind := strings.ToLower(parts[1])
		title := strings.ToUpper(kind[:1]) + kind[1:]
		out := `<blockquote class="alert alert-` + kind + "\">\n<p class=\"alert-title\">" + title + "</p>\n"
		if parts[2] != "</p>\n" {
			out += "<p>"
		}
		return out
	})
}
