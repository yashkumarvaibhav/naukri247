// naukri247-discover prepares the bounded 02b-lite seed verification batches.
package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/seed"
)

func main() {
	var err error
	switch {
	case len(os.Args) == 3 && os.Args[1] == "links":
		base, parseErr := url.Parse(os.Args[2])
		if parseErr != nil || base.Hostname() == "" {
			err = fmt.Errorf("links requires an HTTPS source URL")
			break
		}
		found := outboundLinks(os.Stdin, base)
		for _, link := range sortedKeys(found) {
			fmt.Printf("%s\t%s\n", found[link], link)
		}
	case len(os.Args) == 5 && os.Args[1] == "harvest":
		err = harvest(os.Args[2], os.Args[3], os.Args[4])
	case len(os.Args) == 5 && os.Args[1] == "career-leads":
		err = careerLeads(os.Args[2], os.Args[3], os.Args[4])
	case (len(os.Args) == 7 || len(os.Args) == 8) && os.Args[1] == "inventory":
		var cap int
		cap, err = strconv.Atoi(os.Args[6])
		if err == nil && cap > 0 && cap <= 3000 {
			var pinned string
			if len(os.Args) == 8 {
				pinned = os.Args[7]
			}
			err = inventory(os.Args[2], os.Args[3], os.Args[4], os.Args[5], cap, pinned)
		} else {
			err = fmt.Errorf("candidate cap must be between 1 and 3000")
		}
	case len(os.Args) == 8 && os.Args[1] == "promote":
		var baseline int
		baseline, err = strconv.Atoi(os.Args[7])
		if err == nil && baseline > 0 && baseline < deadlineSeconds {
			err = promote(os.Args[2], os.Args[3], os.Args[4], os.Args[5], os.Args[6], baseline)
		} else {
			err = fmt.Errorf("scheduled baseline must be a positive duration below the deadline in seconds")
		}
	default:
		err = fmt.Errorf("usage: links BASE | harvest REGISTER SOURCE OUTPUT | inventory SEEDS INDEX_DIR LINKS_DIR OUT_DIR CAP [PINNED_CSV] | career-leads SEEDS INDEX_DIR OUTPUT_CSV | promote SEEDS CANDIDATES RECEIPT_DIR OUT_DIR DATE BASELINE_SECONDS")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type observed struct {
	lead
	sources map[string]string
}

func inventory(seedFile, indexDir, linksDir, outDir string, cap int, pinnedFile string) error {
	known, err := seed.Load(seedFile)
	if err != nil {
		return err
	}
	knownKeys := map[string]bool{}
	for _, b := range known {
		knownKeys[boardKey(b)] = true
	}
	found := map[string]*observed{}
	observe := func(source string, l lead) {
		if l.Key == "" || knownKeys[l.Key] {
			return
		}
		row := found[l.Key]
		if row == nil {
			row = &observed{lead: l, sources: map[string]string{}}
			found[l.Key] = row
		}
		if row.sources[source] == "" {
			row.sources[source] = l.URL
		}
	}

	indexFiles, err := filepath.Glob(filepath.Join(indexDir, "*.cdx"))
	if err != nil {
		return err
	}
	slices.Reverse(indexFiles) // Prefer the latest capture's spelling for case-sensitive requests.
	for _, path := range indexFiles {
		crawl, _, _ := strings.Cut(filepath.Base(path), ".")
		if err := scanFile(path, func(line string) {
			observe(crawl, boardLead(cdxURL(line)))
		}); err != nil {
			return err
		}
	}
	linkFiles, err := filepath.Glob(filepath.Join(linksDir, "*.tsv"))
	if err != nil {
		return err
	}
	for _, path := range linkFiles {
		source := strings.TrimSuffix(filepath.Base(path), ".tsv")
		if err := scanFile(path, func(line string) {
			kind, link, _ := strings.Cut(line, "\t")
			switch kind {
			case "lead":
				observe(source, boardLead(link))
			case "company":
				if u := publicURL(link); u != nil && u.Path == "" && !thirdParty(u.Host) {
					observe(source, lead{System: "company-link", Key: "company-link/" + u.Host, URL: "https://" + u.Host})
				}
			}
		}); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(outDir, 0o750); err != nil { // #nosec G703 -- explicit output directory from the CLI operator.
		return err
	}
	selected, err := keepPinned(found, pinnedFile, cap)
	if err != nil {
		return err
	}
	var boards []seed.Board
	batchKeys := map[string]bool{}
	for _, row := range selected {
		var provenance []string
		for _, source := range sortedKeys(row.sources) {
			provenance = append(provenance, source+" "+row.sources[source])
		}
		row.Board.HowFound = strings.Join(provenance, " | ")
		boards = append(boards, row.Board)
		batchKeys[row.Key] = true
	}
	if err := seed.Write(filepath.Join(outDir, "candidates.csv"), boards); err != nil {
		return err
	}
	// Count-only leads emit aggregate counts. Neither URLs nor tokens are
	// written to the inventory receipt for those systems.
	type counts struct{ candidates, selected int }
	totals := map[string]counts{}
	for _, row := range found {
		sources := append(sortedKeys(row.sources), "all-distinct")
		for _, source := range sources {
			key := source + "," + row.System
			c := totals[key]
			c.candidates++
			if batchKeys[row.Key] {
				c.selected++
			}
			totals[key] = c
		}
	}
	fmt.Printf("eligible=%d selected=%d observed_with_count_only=%d\n", countEligible(found), len(boards), len(found))
	return writeCSV(filepath.Join(outDir, "inventory.csv"), []string{"source", "system", "new_discovered", "queued"}, func(w *csv.Writer) {
		for _, key := range sortedKeys(totals) {
			c := totals[key]
			writeRow(w, append(strings.Split(key, ","), strconv.Itoa(c.candidates), strconv.Itoa(c.selected)))
		}
	})
}

func countEligible(found map[string]*observed) int {
	n := 0
	for _, row := range found {
		if row.Board.Platform != "" {
			n++
		}
	}
	return n
}

// Retain the earlier verification queue when extending the inventory. This
// preserves the cap across the whole session and gives receipts stable spelling.
func keepPinned(found map[string]*observed, pinnedFile string, cap int) ([]*observed, error) {
	remainder := make(map[string]*observed, len(found))
	for key, row := range found {
		remainder[key] = row
	}
	var pinned []*observed
	if pinnedFile != "" {
		prior, err := seed.Load(pinnedFile)
		if err != nil {
			return nil, err
		}
		for _, b := range prior {
			key := boardKey(b)
			row, ok := remainder[key]
			if !ok {
				return nil, fmt.Errorf("pinned board %s is missing from the current inventory", key)
			}
			row.Board = b
			pinned = append(pinned, row)
			delete(remainder, key)
		}
	}
	if len(pinned) > cap {
		return nil, fmt.Errorf("pinned queue exceeds the candidate cap")
	}
	return append(pinned, selectCandidates(remainder, cap-len(pinned))...), nil
}

func selectCandidates(found map[string]*observed, cap int) []*observed {
	groups := map[string][]*observed{}
	for _, key := range sortedKeys(found) {
		row := found[key]
		if row.Board.Platform != "" {
			groups[row.System] = append(groups[row.System], row)
		}
	}
	for _, group := range groups {
		sort.SliceStable(group, func(i, j int) bool {
			return leadScore(group[i]) > leadScore(group[j])
		})
	}
	var selected []*observed
	systems := sortedKeys(groups)
	for i := 0; len(selected) < cap; i++ {
		before := len(selected)
		for _, system := range systems {
			if i < len(groups[system]) {
				selected = append(selected, groups[system][i])
			}
			if len(selected) == cap {
				break
			}
		}
		if before == len(selected) {
			break
		}
	}
	return selected
}

func leadScore(row *observed) int {
	score := len(row.sources)
	for s := range row.sources {
		if !strings.HasPrefix(s, "CC-MAIN-") {
			score += 10
		}
	}
	if strings.Contains(strings.ToLower(row.URL), "india") || strings.HasSuffix(row.Board.Token, ".in") {
		score += 5
	}
	return score
}

func scanFile(path string, handle func(string)) error {
	f, err := os.Open(path) // #nosec G304 G703 -- operator-selected discovery receipt.
	if err != nil {
		return err
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 64<<10), 1<<20)
	for scan.Scan() {
		handle(scan.Text())
	}
	return scan.Err()
}

func writeCSV(path string, header []string, rows func(*csv.Writer)) error {
	f, err := os.Create(path) // #nosec G304 G703 -- operator-selected receipt directory.
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	writeRow(w, header)
	rows(w)
	w.Flush()
	closeErr := f.Close()
	if err := w.Error(); err != nil {
		return err
	}
	return closeErr
}

func writeRow(w *csv.Writer, fields []string) {
	// csv.Writer retains any underlying write error through Flush and Error.
	_ = w.Write(fields)
}

func intString(n int) string { return strconv.Itoa(n) }
