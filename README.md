# md-to-pdf

`md-to-pdf` is a small command-line program that turns one Markdown file into a PDF. The PDF is the styled preview a Markdown viewer shows: headings, tables, quotes, lists, code, images, and task lists.

The program reads the file, renders it to HTML, and asks Chrome or Edge to print that page. One of those browsers has to be installed. The browser is not included with this program.

The PDF is written next to the Markdown file. `notes.md` becomes `notes.pdf`. The Markdown file is left unchanged.

How to run it is in [usage.md](usage.md). Third-party license notices are printed by `md-to-pdf --license`.



# Usage

Convert a file:

```text
md-to-pdf C:\notes\timetracker.md
```

That writes `C:\notes\timetracker.pdf`.

A relative path works too. From the directory that contains the file:

```text
md-to-pdf timetracker.md
```

Show help:

```text
md-to-pdf -h
```

Show license notices:

```text
md-to-pdf --license
```

With no path, the program prints a one-line hint and tells you to run `md-to-pdf -h`.

<mark>Chrome or Edge has to be installed.</mark>
