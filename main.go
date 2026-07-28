// fmtadoc reflows AsciiDoc prose to a target column width without touching
// document structure.
//
//   - Prose paragraphs (including list items and admonition paragraphs) are
//     re-filled to the target width.
//   - link:target[label] and https://...[label] macros, <<xrefs>>, and
//     `code spans` are atomic tokens and never split. A token longer than the
//     width gets its own line.
//   - Listing/literal/table blocks (----, ...., |===), headings, attribute
//     entries, block attribute lines ([source,...]), block titles, open block
//     delimiters (--), list continuations (+), and comments pass through
//     verbatim.
//   - Runs of 2+ blank lines collapse to one (outside verbatim blocks).
//   - Trailing whitespace is trimmed (outside verbatim blocks).
//
// Usage:
//
//	fmtadoc [-w] [-cols N] [file ...]
//
// With no files, reads stdin and writes stdout. With -w, rewrites each file
// in place; otherwise the result goes to stdout.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var tokenRe = regexp.MustCompile(`link:[^\s\[]+\[[^\]]*\]\S*` + // link: macro incl. trailing punctuation
	`|https?://[^\s\[]+\[[^\]]*\]\S*` + // bare URL macro with label
	`|<<[^>]+>>\S*` + // cross reference
	"|`[^`]+`\\S*" + // inline code span
	`|\S+`)

var listMarkerRe = regexp.MustCompile(`^(\*+|\.+|-)\s+`)

var structuralRes = []*regexp.Regexp{
	regexp.MustCompile(`^=+ `),                           // headings
	regexp.MustCompile(`^:[^:\s]+:`),                     // attribute entries
	regexp.MustCompile(`^\[.*\]\s*$`),                    // block attribute lines
	regexp.MustCompile(`^--\s*$`),                        // open block delimiter
	regexp.MustCompile(`^\+\s*$`),                        // list continuation
	regexp.MustCompile(`^//`),                            // comments
	regexp.MustCompile(`^\.[^\s.]`),                      // block titles (.Title — not list items)
	regexp.MustCompile(`^(image|include|video|audio)::`), // block macros
}

var verbatimDelims = map[string]bool{"----": true, "....": true, "|===": true}

func isStructural(line string) bool {
	for _, re := range structuralRes {
		if re.MatchString(line) {
			return true
		}
	}
	return false
}

// fill re-fills one paragraph. A list marker (if any) stays on the first
// line; continuation lines start at column 0.
func fill(par []string, width int) []string {
	marker := ""
	first := par[0]
	if m := listMarkerRe.FindStringSubmatch(first); m != nil {
		marker = m[1] + " "
		first = first[len(m[0]):]
	}
	text := strings.Join(append([]string{first}, par[1:]...), " ")
	words := tokenRe.FindAllString(text, -1)

	var out []string
	cur := ""
	for i, w := range words {
		switch {
		case i == 0:
			cur = marker + w
		case utf8.RuneCountInString(cur)+1+utf8.RuneCountInString(w) <= width:
			cur += " " + w
		default:
			out = append(out, cur)
			cur = w
		}
	}
	if len(words) > 0 {
		out = append(out, cur)
	}
	return out
}

func reflow(src []string, width int) []string {
	out := []string{}
	var par []string
	verbatim := "" // active verbatim block delimiter, or ""

	flush := func() {
		if len(par) > 0 {
			out = append(out, fill(par, width)...)
			par = nil
		}
	}

	for _, raw := range src {
		if verbatim != "" {
			out = append(out, raw)
			if strings.TrimSpace(raw) == verbatim {
				verbatim = ""
			}
			continue
		}
		line := strings.TrimRightFunc(raw, unicode.IsSpace)
		stripped := strings.TrimSpace(line)
		switch {
		case verbatimDelims[stripped]:
			flush()
			out = append(out, line)
			verbatim = stripped
		case stripped == "":
			flush()
			if len(out) > 0 && out[len(out)-1] == "" { // collapse blank runs
				continue
			}
			out = append(out, "")
		case isStructural(line):
			flush()
			out = append(out, line)
		case strings.HasSuffix(line, " +"): // explicit hard line break: keep as-is
			flush()
			out = append(out, line)
		default:
			if listMarkerRe.MatchString(line) { // new list item starts a new paragraph
				flush()
			}
			par = append(par, line)
		}
	}
	flush()
	return out
}

func format(data []byte, width int) []byte {
	lines := strings.Split(string(data), "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1] // drop the empty element from a trailing newline
	}
	return []byte(strings.Join(reflow(lines, width), "\n") + "\n")
}

func main() {
	write := flag.Bool("w", false, "write result back to source files instead of stdout")
	cols := flag.Int("cols", 80, "target column width for prose")
	flag.Parse()

	if flag.NArg() == 0 {
		if *write {
			fmt.Fprintln(os.Stderr, "fmtadoc: -w requires file arguments")
			os.Exit(2)
		}
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fmtadoc: %v\n", err)
			os.Exit(1)
		}
		os.Stdout.Write(format(data, *cols))
		return
	}

	for _, path := range flag.Args() {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fmtadoc: %v\n", err)
			os.Exit(1)
		}
		result := format(data, *cols)
		if *write {
			if err := os.WriteFile(path, result, 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "fmtadoc: %v\n", err)
				os.Exit(1)
			}
		} else {
			os.Stdout.Write(result)
		}
	}
}
