// Package adoc reflows AsciiDoc prose to a target column width without
// touching document structure.
//
// The rules are the ones fmtadoc has always applied:
//
//   - Prose paragraphs (including list items and admonition paragraphs) are
//     re-filled to the target width.
//   - link:target[label] and https://...[label] macros, <<xrefs>>, and
//     `code spans` are atomic tokens and never split. A token longer than the
//     width gets its own line.
//   - Listing/literal/table blocks (----, ...., |===), indented literal
//     paragraphs, quote and sidebar delimiters, headings, attribute entries,
//     block attribute lines ([source,...]), block titles, open block
//     delimiters (--), list continuations (+), and comments pass through
//     verbatim.
//   - Runs of 2+ blank lines collapse to one (outside verbatim blocks).
//   - Trailing whitespace is trimmed (outside verbatim blocks).
package adoc

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Options controls reflow.
type Options struct {
	// Columns is the target width for prose. Zero means 80.
	Columns int
}

// TokenRe matches the atomic units of a prose line.
var TokenRe = regexp.MustCompile(`link:[^\s\[]+\[[^\]]*\]\S*` + // link: macro incl. trailing punctuation
	`|https?://[^\s\[]+\[[^\]]*\]\S*` + // bare URL macro with label
	`|<<[^>]+>>\S*` + // cross reference
	"|`[^`]+`\\S*" + // inline code span
	`|\S+`)

// ListMarkerRe matches a leading list marker.
var ListMarkerRe = regexp.MustCompile(`^(\*+|\.+|-)\s+`)

var structuralRes = []*regexp.Regexp{
	regexp.MustCompile(`^=+ `),                           // headings
	regexp.MustCompile(`^:[^:\s]+:`),                     // attribute entries
	regexp.MustCompile(`^\[.*\]\s*$`),                    // block attribute lines
	regexp.MustCompile(`^--\s*$`),                        // open block delimiter
	regexp.MustCompile(`^\+\s*$`),                        // list continuation
	regexp.MustCompile(`^//`),                            // comments
	regexp.MustCompile(`^\.[^\s.]`),                      // block titles (.Title — not list items)
	regexp.MustCompile(`^(image|include|video|audio)::`), // block macros
	regexp.MustCompile(`^(____+|\*\*\*\*+|====+)\s*$`),   // quote, sidebar, example delimiters
}

var verbatimDelims = map[string]bool{"----": true, "....": true, "|===": true}

// IsStructural reports whether a line passes through reflow untouched.
func IsStructural(line string) bool {
	for _, re := range structuralRes {
		if re.MatchString(line) {
			return true
		}
	}
	return false
}

// IsVerbatimDelim reports whether a trimmed line opens or closes a verbatim
// block.
func IsVerbatimDelim(trimmed string) bool { return verbatimDelims[trimmed] }

// Tokenize splits prose into atomic reflow tokens.
func Tokenize(text string) []string { return TokenRe.FindAllString(text, -1) }

// Reflow re-fills the prose paragraphs in src.
func Reflow(src []byte, opt Options) []byte {
	lines := strings.Split(string(src), "\n")
	trailing := ""
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1] // drop the empty element from a trailing newline
		trailing = "\n"
	}
	return []byte(strings.Join(ReflowLines(lines, opt), "\n") + trailing)
}

// ReflowLines re-fills the prose paragraphs in a slice of lines.
func ReflowLines(src []string, opt Options) []string {
	width := opt.Columns
	if width <= 0 {
		width = 80
	}
	out := []string{}
	var par []string
	verbatim := ""   // active verbatim block delimiter, or ""
	literal := false // inside an indented literal paragraph
	atBlockStart := true

	flush := func() {
		if len(par) > 0 {
			out = append(out, fill(par, width)...)
			par = nil
		}
	}

	for _, raw := range src {
		if literal {
			if strings.TrimSpace(raw) == "" {
				literal, atBlockStart = false, true
				out = append(out, "")
				continue
			}
			out = append(out, strings.TrimRightFunc(raw, unicode.IsSpace))
			continue
		}
		// An indented line that opens a block is a literal paragraph: shell
		// transcripts and the like must survive reflow untouched.
		if atBlockStart && len(par) == 0 && strings.TrimSpace(raw) != "" && (raw[0] == ' ' || raw[0] == '\t') {
			literal, atBlockStart = true, false
			out = append(out, strings.TrimRightFunc(raw, unicode.IsSpace))
			continue
		}
		if verbatim != "" {
			out = append(out, raw)
			if strings.TrimSpace(raw) == verbatim {
				verbatim = ""
				atBlockStart = true
			}
			continue
		}
		line := strings.TrimRightFunc(raw, unicode.IsSpace)
		stripped := strings.TrimSpace(line)
		atBlockStart = false
		switch {
		case verbatimDelims[stripped]:
			flush()
			out = append(out, line)
			verbatim = stripped
		case stripped == "":
			flush()
			atBlockStart = true
			if len(out) > 0 && out[len(out)-1] == "" { // collapse blank runs
				continue
			}
			out = append(out, "")
		case IsStructural(line):
			flush()
			out = append(out, line)
			atBlockStart = true
		case strings.HasSuffix(line, " +"): // explicit hard line break: keep as-is
			flush()
			out = append(out, line)
		default:
			if ListMarkerRe.MatchString(line) { // new list item starts a new paragraph
				flush()
			}
			par = append(par, line)
		}
	}
	flush()
	return out
}

// fill re-fills one paragraph. A list marker (if any) stays on the first
// line; continuation lines start at column 0.
func fill(par []string, width int) []string {
	marker := ""
	first := par[0]
	if m := ListMarkerRe.FindStringSubmatch(first); m != nil {
		marker = m[1] + " "
		first = first[len(m[0]):]
	}
	text := strings.Join(append([]string{first}, par[1:]...), " ")
	words := Tokenize(text)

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
