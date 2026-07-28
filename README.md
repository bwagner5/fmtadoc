# fmtadoc

`gofmt` for AsciiDoc prose. It reflows paragraphs to a target width (80 by
default) while leaving document structure — headings, code blocks, tables,
links, attributes — untouched. Handy for keeping `.adoc` files tidy and diffs
clean without hand-wrapping lines.

## Install

```sh
go install github.com/bwagner5/fmtadoc@latest
```

## Usage

```sh
fmtadoc doc.adoc          # print formatted output to stdout
fmtadoc -w doc.adoc       # rewrite the file in place
fmtadoc -cols 100 < in    # read stdin, wrap at 100 columns
```
