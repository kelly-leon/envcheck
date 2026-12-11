package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kelly-leon/envcheck/internal/dotenv"
	"github.com/kelly-leon/envcheck/internal/report"
	"github.com/kelly-leon/envcheck/internal/scanner"
)

func main() {
	root := flag.String("root", ".", "project root to scan")
	example := flag.String("example", ".env.example", "example env file")
	real := flag.String("env", ".env", "real env file (optional)")
	ci := flag.Bool("ci", false, "exit non-zero on drift")
	flag.Parse()

	exampleKeys, err := dotenv.Parse(filepath.Join(*root, *example))
	if err != nil {
		fmt.Fprintf(os.Stderr, "envcheck: cannot read %s: %v\n", *example, err)
		os.Exit(1)
	}

	codeKeys, err := scanner.Scan(*root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "envcheck: scan failed: %v\n", err)
		os.Exit(1)
	}

	codeSet := map[string]struct{}{}
	for _, k := range codeKeys {
		codeSet[k] = struct{}{}
	}

	var missing, unused []string
	for k := range codeSet {
		if _, ok := exampleKeys[k]; !ok {
			missing = append(missing, k)
		}
	}
	for k := range exampleKeys {
		if _, ok := codeSet[k]; !ok {
			unused = append(unused, k)
		}
	}

	var undocumented []string
	realPath := filepath.Join(*root, *real)
	if _, err := os.Stat(realPath); err == nil {
		if realKeys, err := dotenv.Parse(realPath); err == nil {
			for k := range realKeys {
				if _, ok := exampleKeys[k]; !ok {
					undocumented = append(undocumented, k)
				}
			}
		}
	}

	report.Print(missing, unused, undocumented)

	if *ci && (len(missing) > 0 || len(undocumented) > 0) {
		os.Exit(1)
	}
}
