// fmtadoc reflows AsciiDoc prose to a target column width without touching
// document structure. The reflow rules live in the adoc package, which clippy
// imports so the two tools cannot drift.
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

	"github.com/bwagner5/fmtadoc/adoc"
)

func main() {
	write := flag.Bool("w", false, "write result back to source files instead of stdout")
	cols := flag.Int("cols", 80, "target column width for prose")
	flag.Parse()

	opt := adoc.Options{Columns: *cols}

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
		os.Stdout.Write(adoc.Reflow(data, opt))
		return
	}

	for _, path := range flag.Args() {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fmtadoc: %v\n", err)
			os.Exit(1)
		}
		result := adoc.Reflow(data, opt)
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
