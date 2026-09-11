package adoc

import (
	"strings"
	"testing"
)

func TestReflowWrapsProse(t *testing.T) {
	src := []byte("A paragraph that is long enough to need wrapping because it keeps going past the target width.\nSecond source line of the same paragraph.\n")
	got := string(Reflow(src, Options{Columns: 40}))
	for _, line := range strings.Split(strings.TrimSuffix(got, "\n"), "\n") {
		if len(line) > 40 {
			t.Errorf("line exceeds 40 columns: %q", line)
		}
	}
	if !strings.Contains(got, "paragraph") || !strings.Contains(got, "Second source line") {
		t.Errorf("content was lost:\n%s", got)
	}
}

func TestReflowPreservesVerbatimAndStructure(t *testing.T) {
	src := []byte(`:state: published

= Heading

----
listing   content   stays
----

 $ indented literal paragraph stays

____
A quote delimiter must not merge into this paragraph.
____

* a list item that is long enough that it will be wrapped by the formatter here
`)
	got := string(Reflow(src, Options{Columns: 60}))
	for _, want := range []string{":state: published", "= Heading", "listing   content   stays", " $ indented literal paragraph stays", "____"} {
		if !strings.Contains(got, want) {
			t.Errorf("reflow lost %q:\n%s", want, got)
		}
	}
	if !strings.Contains(got, "* a list item") {
		t.Errorf("list marker lost:\n%s", got)
	}
}

func TestReflowIsIdempotent(t *testing.T) {
	src := []byte("Some prose that will wrap at a narrow width and then must not change again.\n\n\n\nTrailing blanks collapse.   \n")
	once := Reflow(src, Options{Columns: 30})
	twice := Reflow(once, Options{Columns: 30})
	if string(once) != string(twice) {
		t.Errorf("not idempotent:\n%q\n%q", once, twice)
	}
	if strings.Contains(string(once), "\n\n\n") {
		t.Errorf("blank runs were not collapsed:\n%q", once)
	}
	if strings.Contains(string(once), "   \n") {
		t.Errorf("trailing whitespace survived:\n%q", once)
	}
}

func TestAtomicTokens(t *testing.T) {
	src := []byte("See https://en.wikipedia.org/wiki/Request_for_Comments[IETF Request for Comments] and <<rfd9,networking>> now.\n")
	got := string(Reflow(src, Options{Columns: 40}))
	for _, want := range []string{"https://en.wikipedia.org/wiki/Request_for_Comments[IETF Request for Comments]", "<<rfd9,networking>>"} {
		if !strings.Contains(got, want) {
			t.Errorf("atomic token was split:\n%s", got)
		}
	}
}

func TestIsStructural(t *testing.T) {
	for _, line := range []string{"== Heading", ":state: published", "[source,rust]", "// comment", ".Block title", "image::x.png[]", "____"} {
		if !IsStructural(line) {
			t.Errorf("%q should be structural", line)
		}
	}
	for _, line := range []string{"ordinary prose", "* list item"} {
		if IsStructural(line) {
			t.Errorf("%q should not be structural", line)
		}
	}
}
