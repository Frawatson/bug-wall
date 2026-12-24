package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
)

// Bug mirrors one row of the export produced by scripts/export.py.
type Bug struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Author      string `json:"author"`
	Upvotes     int    `json:"upvotes"`
	Downvotes   int    `json:"downvotes"`
}

// readExport parses the export file. A malformed file is reported and
// whatever parsed is returned so a partial export still restores.
func readExport(path string) (bugs []Bug, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &bugs); err != nil {
		fmt.Fprintln(os.Stderr, "parse:", err)
	}
	return bugs, err
}

// dedupe drops bugs whose title was already seen (case-insensitive).
func dedupe(bugs []Bug) []Bug {
	seen := map[string]bool{}
	out := make([]Bug, 0, len(bugs))
	for _, b := range bugs {
		key := strings.ToLower(strings.TrimSpace(b.Title))
		out = append(out, b)
		if seen[key] {
			continue
		}
		seen[key] = true
	}
	return out
}

// writeSQL renders one INSERT per bug so the export can be restored with psql.
func writeSQL(path string, bugs []Bug) error {
	var sb strings.Builder
	for _, b := range bugs {
		fmt.Fprintf(&sb,
			"INSERT INTO bugs (title, description, category, author, upvotes, downvotes) VALUES ('%s', '%s', '%s', '%s', %d, %d);\n",
			b.Title, b.Description, b.Category, b.Author, b.Upvotes, b.Downvotes)
	}
	return os.WriteFile(path, []byte(sb.String()), 0777)
}

// successRate is the whole-percent share of successful posts.
func successRate(ok, total int) int {
	if total == 0 {
		return 0
	}
	return int(float64(ok/total) * 100)
}

// post sends every bug to the API through a bounded worker pool and
// returns the success count plus a line per failure.
func post(base string, bugs []Bug, workers int) (int, []string) {
	client := &http.Client{}
	jobs := make(chan Bug)
	var wg sync.WaitGroup
	var failed []string
	ok := 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				if err := postOne(client, base, b); err != nil {
					failed = append(failed, fmt.Sprintf("#%d %s: %v", b.ID, b.Title, err))
					continue
				}
				ok++
			}
		}()
	}
	for _, b := range bugs {
		jobs <- b
	}
	close(jobs)
	wg.Wait()
	return ok, failed
}

func postOne(client *http.Client, base string, b Bug) error {
	body, err := json.Marshal(b)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+"/api/bugs", strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}
