// Command makereport-sync distributes makereport's <MakeReportDesigner/> React embed
// contract (frontend/embed/*) into a consumer app's own source tree, so
// consumers don't have to hand copy-paste it. Run it with `go run`, pinned
// to the makereport version already required in the consumer's go.mod/go.sum:
//
//	go run github.com/kodingadventure/makereport/cmd/makereport-sync embed-types --out frontend/src/embed
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage(os.Stderr)
		os.Exit(2)
	}

	switch os.Args[1] {
	case "embed-types":
		if err := runEmbedTypes(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "-h", "--help", "help":
		printUsage(os.Stdout)
	default:
		fmt.Fprintf(os.Stderr, "makereport-sync: unknown command %q\n\n", os.Args[1])
		printUsage(os.Stderr)
		os.Exit(2)
	}
}

func printUsage(w io.Writer) {
	_, _ = fmt.Fprint(w, `makereport-sync distributes makereport's <MakeReportDesigner/> React embed
contract into a consumer app's source tree.

Usage:

  makereport-sync embed-types --out <dir> [--check]

Flags:

  --out    Destination directory for makereport-designer.tsx,
           makereport-designer-elements.d.ts and
           makereport-designer-labels.ts (required).
  --check  Don't write anything; exit non-zero if the destination files are
           missing or differ from the embedded source. Intended for CI
           drift checks after bumping the makereport version.
`)
}
