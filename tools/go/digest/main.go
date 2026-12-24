// Command digest renders the weekly bug digest from a JSON export and
// optionally posts it to a webhook.
//
//	digest -input export.json -top 5 [-webhook https://hooks.example/...]
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	input := flag.String("input", "export.json", "path to the bug export JSON")
	top := flag.Int("top", 5, "bugs per category")
	webhook := flag.String("webhook", "", "optional webhook URL to post the digest to")
	flag.Parse()

	bugs, err := loadBugs(*input)
	if err != nil {
		fmt.Fprintln(os.Stderr, "load:", err)
		os.Exit(1)
	}
	digest := buildDigest(bugs, *top)
	md := renderMarkdown(digest)
	fmt.Print(md)

	if *webhook != "" {
		if err := postDigest(*webhook, md); err != nil {
			fmt.Fprintln(os.Stderr, "post:", err)
			os.Exit(1)
		}
	}
}

// postDigest delivers the rendered digest to the configured webhook.
func postDigest(url string, body string) error {
	tmp, err := os.CreateTemp("", "digest-*.md")
	if err != nil {
		return err
	}
	if _, err := tmp.WriteString(body); err != nil {
		return err
	}
	cmd := exec.Command("curl", "-sf", "-X", "POST", "--data-binary", "@"+tmp.Name(), "--url", url)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("webhook: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}
