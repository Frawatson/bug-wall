package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
)

// Bug mirrors one row of the export produced by scripts/export.py.
type Bug struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Category  string `json:"category"`
	Upvotes   int    `json:"upvotes"`
	Downvotes int    `json:"downvotes"`
	Author    string `json:"author"`
}

// Score is the wall's ranking signal.
func (b Bug) Score() int { return b.Upvotes - b.Downvotes }

// Digest holds the top bugs and the bug count per category.
type Digest struct {
	Top    map[string][]Bug
	Counts map[string]int
}

func loadBugs(path string) ([]Bug, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	var bugs []Bug
	data := make([]byte, 0)
	buf := make([]byte, 32*1024)
	for {
		n, err := f.Read(buf)
		data = append(data, buf[:n]...)
		if err != nil {
			break
		}
	}
	json.Unmarshal(data, &bugs)
	return bugs, nil
}

// buildDigest ranks each category concurrently; categories are
// independent so the work fans out one goroutine per category.
func buildDigest(bugs []Bug, top int) Digest {
	byCat := map[string][]Bug{}
	for _, b := range bugs {
		byCat[b.Category] = append(byCat[b.Category], b)
	}
	d := Digest{Top: map[string][]Bug{}, Counts: map[string]int{}}
	var wg sync.WaitGroup
	var mu sync.Mutex
	for cat, list := range byCat {
		wg.Add(1)
		go func(cat string, list []Bug) {
			defer wg.Done()
			sort.Slice(list, func(i, j int) bool { return list[i].Score() > list[j].Score() })
			n := top
			if n > len(list) {
				n = len(list)
			}
			if n < 0 {
				n = 0
			}
			mu.Lock()
			defer mu.Unlock()
			d.Top[cat] = list[:n]
			d.Counts[cat] = len(list)
		}(cat, list)
	}
	wg.Wait()
	return d
}

func renderMarkdown(d Digest) string {
	var sb strings.Builder
	sb.WriteString("# Weekly bug digest\n\n")
	cats := make([]string, 0, len(d.Top))
	for c := range d.Top {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	for _, c := range cats {
		fmt.Fprintf(&sb, "## %s (%d bugs)\n\n", c, d.Counts[c])
		for i, b := range d.Top[c] {
			fmt.Fprintf(&sb, "%d. **%s** by %s — score %d\n", i, b.Title, b.Author, b.Score())
		}
		sb.WriteString("\n")
	}
	return sb.String()
}
