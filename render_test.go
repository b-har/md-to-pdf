package main

import (
	"strings"
	"testing"
)

func TestRenderHTML(t *testing.T) {
	src := []byte("# Title\n\n```go\nfmt.Println(\"hi\")\n```\n\n| A | B |\n| --- | --- |\n| 1 | 2 |\n")
	doc, err := renderHTML(src, "Title")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<h1", "markdown-body", "<table>", "Println", "<style>"} {
		if !strings.Contains(doc, want) {
			t.Errorf("html missing %q", want)
		}
	}
}

func TestRenderExtras(t *testing.T) {
	src := []byte("---\ntitle: T\n---\n# H\n\n> [!NOTE]\n> alert text\n\n> [!warning]\n>\n> second\n\nfoot[^1]\n\n[^1]: the note\n")
	doc, err := renderHTML(src, "T")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<pre class="frontmatter">title: T</pre>`,
		`<blockquote class="alert alert-note">`,
		`<p class="alert-title">Note</p>` + "\n<p>alert text</p>",
		`<blockquote class="alert alert-warning">`,
		`<p class="alert-title">Warning</p>` + "\n<p>second</p>",
		`class="footnotes"`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("html missing %q", want)
		}
	}
	for _, not := range []string{"[!NOTE]", "[!warning]", "[^1]", "<h2"} {
		if strings.Contains(doc, not) {
			t.Errorf("html still has %q", not)
		}
	}
}

func TestRuleIsNotFrontMatter(t *testing.T) {
	doc, err := renderHTML([]byte("---\n\nText\n\n---\n"), "T")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(doc, "frontmatter\">") || strings.Count(doc, "<hr") != 2 {
		t.Errorf("two rules were taken as front matter")
	}
}

func TestDecodeText(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want string
	}{
		{"utf8", []byte("caf\xc3\xa9"), "caf\u00e9"},
		{"utf8 bom", []byte("\xef\xbb\xbfcaf\xc3\xa9"), "caf\u00e9"},
		{"utf16le bom", []byte("\xff\xfec\x00a\x00f\x00\xe9\x00"), "caf\u00e9"},
		{"utf16be bom", []byte("\xfe\xff\x00c\x00a\x00f\x00\xe9"), "caf\u00e9"},
		{"utf16le no bom", []byte("c\x00a\x00f\x00\xe9\x00"), "caf\u00e9"},
		{"ansi", []byte("caf\xe9 \x93q\x94 \x80"), "caf\u00e9 \u201cq\u201d \u20ac"},
	}
	for _, tc := range cases {
		if got := string(decodeText(tc.in)); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestPascalIsColored(t *testing.T) {
	doc, err := renderHTML([]byte("```pascal\nbegin\n  Writeln(42);\nend;\n```\n"), "T")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(doc, "<span style=\"color:") < 2 {
		t.Errorf("pascal code has no colors")
	}
}
