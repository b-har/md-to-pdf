package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const helpText = `md-to-pdf writes a PDF next to a Markdown file, using the styled preview a viewer shows.

Usage:
  md-to-pdf <file.md>
  md-to-pdf -h
  md-to-pdf --license

The PDF keeps the source name and changes the extension to .pdf. An existing
file at that path is replaced. The markdown file is left as it is. A relative
path is taken from the current directory. Images are read from the markdown
file's directory.

The file can be UTF-8, UTF-16, or Windows-1252 (ANSI).

Chrome or Edge has to be installed. The program asks one of them to lay out
the page. Headings, tables, quotes, lists, code, task lists, footnotes,
GitHub alert boxes and front matter use that preview styling. The page is
Letter size. Scripts in the markdown do not run.

-h, --help
	Show this help.

--license
	Show the third-party license notices.
`

const hintText = "md-to-pdf: pass the path of a markdown file.\nRun md-to-pdf -h for help.\n"

func main() {
	action, path, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprint(os.Stderr, hintText)
		os.Exit(2)
	}
	switch action {
	case actionHint:
		fmt.Fprint(os.Stderr, hintText)
		os.Exit(2)
	case actionHelp:
		fmt.Fprint(os.Stdout, helpText)
	case actionLicense:
		fmt.Fprint(os.Stdout, licenseText)
	case actionConvert:
		out, err := convert(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "md-to-pdf:", err)
			os.Exit(1)
		}
		fmt.Println(out)
	}
}

type action int

const (
	actionHint action = iota
	actionHelp
	actionLicense
	actionConvert
)

func parseArgs(args []string) (action, string, error) {
	var license bool
	fs := flag.NewFlagSet("md-to-pdf", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	fs.BoolVar(&license, "license", false, "show third-party license notices")
	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return actionHelp, "", nil
	}
	if err != nil {
		return 0, "", fmt.Errorf("md-to-pdf: %w", err)
	}
	if license {
		return actionLicense, "", nil
	}
	rest := fs.Args()
	switch len(rest) {
	case 0:
		return actionHint, "", nil
	case 1:
		return actionConvert, rest[0], nil
	default:
		return 0, "", fmt.Errorf("md-to-pdf: takes one markdown file")
	}
}

func convert(mdPath string) (string, error) {
	path, err := filepath.Abs(mdPath)
	if err != nil {
		return "", err
	}
	st, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("file not found: %s", path)
	}
	if st.IsDir() {
		return "", fmt.Errorf("%s is a directory", path)
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	title := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	doc, err := renderHTML(src, title)
	if err != nil {
		return "", err
	}
	dest := strings.TrimSuffix(path, filepath.Ext(path)) + ".pdf"
	if err := writePDF(doc, filepath.Dir(path), dest); err != nil {
		return "", err
	}
	return dest, nil
}
