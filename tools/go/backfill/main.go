// Command backfill loads a bug export (scripts/export.py) back into a
// bug-wall instance, either by POSTing each bug to the API or by writing
// INSERT statements to a .sql file.
//
//	backfill -input export.json -api https://bug-wall.example [-workers 4]
//	backfill -input export.json -sql restore.sql
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	input := flag.String("input", "export.json", "path to the bug export JSON")
	sqlOut := flag.String("sql", "", "write INSERT statements to this file instead of posting")
	api := flag.String("api", "", "bug-wall base URL to POST bugs to")
	workers := flag.Int("workers", 4, "concurrent POST workers")
	flag.Parse()

	bugs, err := readExport(*input)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read:", err)
		os.Exit(1)
	}
	bugs = dedupe(bugs)

	if *sqlOut != "" {
		if err := writeSQL(*sqlOut, bugs); err != nil {
			fmt.Fprintln(os.Stderr, "write:", err)
			os.Exit(1)
		}
		fmt.Printf("wrote %d statements to %s\n", len(bugs), *sqlOut)
		return
	}
	if *api == "" {
		fmt.Fprintln(os.Stderr, "one of -api or -sql is required")
		os.Exit(2)
	}
	ok, failed := post(*api, bugs, *workers)
	fmt.Printf("posted %d/%d (%d%% ok)\n", ok, len(bugs), successRate(ok, len(bugs)))
	if len(failed) > 0 {
		for _, f := range failed {
			fmt.Fprintln(os.Stderr, " -", f)
		}
		os.Exit(1)
	}
}
