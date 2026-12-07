// Command naukri247-receipt-review reconciles saved qualifying receipts.
// It reads local files only.
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/receiptreview"
)

func main() {
	ledger := flag.String("ledger", "", "registry ledger CSV")
	registry := flag.String("registry", "", "02c-17 reconciliation CSV")
	live := flag.String("live-seed", "", "installed roster seed CSV")
	archive := flag.String("archive", "", "checkpoint archive")
	pilot := flag.String("pilot", "", "02c-16 live checkpoint JSONL")
	outDir := flag.String("out", "", "directory for the shortlist and summary")
	var staged, robots, samples, identities, manifests []string
	var recruiteeSummary, recruiteeJSONL string
	flag.Func("staged", "staged seed CSV (repeatable)", func(v string) error {
		staged = append(staged, v)
		return nil
	})
	flag.Func("manifest", "staged dry-run manifest JSON (repeatable)", func(v string) error {
		manifests = append(manifests, v)
		return nil
	})
	flag.Func("robots", "robots result JSON (repeatable, in replay order)", func(v string) error {
		robots = append(robots, v)
		return nil
	})
	flag.Func("sample", "listing-location JSON (repeatable)", func(v string) error {
		samples = append(samples, v)
		return nil
	})
	flag.Func("identity", "identity CSV (repeatable; later files win)", func(v string) error {
		identities = append(identities, v)
		return nil
	})
	flag.StringVar(&recruiteeSummary, "recruitee-summary", "", "saved Recruitee role summary JSON")
	flag.StringVar(&recruiteeJSONL, "recruitee-jsonl", "", "saved Recruitee role JSONL")
	flag.Parse()
	if *ledger == "" || *live == "" || *outDir == "" {
		fmt.Fprintln(os.Stderr, "ledger, live-seed, and out are required")
		os.Exit(2)
	}
	if err := run(*ledger, *registry, *live, *archive, *pilot, *outDir, staged, manifests, robots, samples, identities, recruiteeSummary, recruiteeJSONL); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ledger, registry, live, archive, pilot, outDir string, staged, manifests, robots, samples, identities []string, recruiteeSummary, recruiteeJSONL string) error {
	receipts, err := receiptreview.LoadQualified(ledger)
	if err != nil {
		return err
	}
	liveBoards, err := receiptreview.LoadSeed(live)
	if err != nil {
		return err
	}
	liveByKey := map[string]receiptreview.Board{}
	var aliasBoards []receiptreview.NamedBoard
	for _, board := range liveBoards {
		if _, ok := liveByKey[board.Key]; !ok {
			liveByKey[board.Key] = board
		}
		aliasBoards = append(aliasBoards, receiptreview.NamedBoard{
			Key: board.Key, Name: board.Company, Domain: board.Domain, Where: "installed roster",
		})
	}
	stagedByKey := map[string]string{}
	for _, path := range staged {
		boards, err := receiptreview.LoadSeed(path)
		if err != nil {
			return err
		}
		label := filepath.Base(path)
		for _, board := range boards {
			if _, ok := stagedByKey[board.Key]; !ok {
				stagedByKey[board.Key] = label
			}
			aliasBoards = append(aliasBoards, receiptreview.NamedBoard{
				Key: board.Key, Name: board.Company, Domain: board.Domain, Where: "staged seed candidates",
			})
		}
	}
	for _, path := range manifests {
		boards, err := receiptreview.LoadManifestBoards(path)
		if err != nil {
			return err
		}
		label := filepath.Base(path)
		for _, board := range boards {
			if _, ok := stagedByKey[board.Key]; !ok {
				stagedByKey[board.Key] = label
			}
			aliasBoards = append(aliasBoards, receiptreview.NamedBoard{
				Key: board.Key, Name: board.Company, Domain: board.Domain, Where: "staged seed candidates",
			})
		}
	}
	idents := map[string]receiptreview.Identity{}
	identityFile := map[string]string{}
	for _, path := range identities {
		fileIDs, err := receiptreview.LoadIdentityFile(path)
		if err != nil {
			return err
		}
		for key, id := range fileIDs {
			idents[key] = id
			identityFile[key] = filepath.Base(path)
		}
	}
	locations := map[string][]string{}
	locationFile := map[string][]string{}
	addLoc := func(name string, found map[string][]string) {
		for key, texts := range found {
			locations[key] = append(locations[key], texts...)
			locationFile[key] = append(locationFile[key], name)
		}
	}
	for _, path := range samples {
		blob, err := os.ReadFile(path) // #nosec G304 -- local saved evidence, not a request URL.
		if err != nil {
			return err
		}
		found, err := receiptreview.SampleLocations(blob)
		if err != nil {
			return err
		}
		addLoc(filepath.Base(path), found)
	}
	if recruiteeSummary != "" {
		blob, err := os.ReadFile(recruiteeSummary) // #nosec G304 -- local saved evidence, not a request URL.
		if err != nil {
			return err
		}
		found, err := receiptreview.RecruiteeRoleLocations(blob, false)
		if err != nil {
			return err
		}
		addLoc(filepath.Base(recruiteeSummary), found)
	}
	if recruiteeJSONL != "" {
		blob, err := os.ReadFile(recruiteeJSONL) // #nosec G304 -- local saved evidence, not a request URL.
		if err != nil {
			return err
		}
		found, err := receiptreview.RecruiteeRoleLocations(blob, true)
		if err != nil {
			return err
		}
		addLoc(filepath.Base(recruiteeJSONL), found)
	}

	replayMatch := true
	var missing, extra []string
	if registry != "" && archive != "" {
		reg, err := receiptreview.LoadRegistry(registry)
		if err != nil {
			return err
		}
		var pilotBlob []byte
		if pilot != "" {
			pilotBlob, err = os.ReadFile(pilot) // #nosec G304 -- local checkpoint, not a request URL.
			if err != nil {
				return err
			}
		}
		var robotBlobs [][]byte
		for _, path := range robots {
			blob, err := os.ReadFile(path) // #nosec G304 -- local robots receipt, not a request URL.
			if err != nil {
				return err
			}
			robotBlobs = append(robotBlobs, blob)
		}
		outcomes, err := receiptreview.Replay(reg, pilotBlob, archive,
			[]string{"run", "full-run"},
			[]string{
				"non-workday-resume-2026-12-07/run",
				"non-workable-recovery-2026-12-07/run",
				"workable-slow-2026-12-07/run",
				"recruitee-slow-2026-12-07/run",
			},
			robotBlobs,
		)
		if err != nil {
			return err
		}
		replayed := receiptreview.QualifyingKeys(outcomes)
		ledgerKeys := map[string]bool{}
		for _, receipt := range receipts {
			ledgerKeys[receipt.Key] = true
			if !replayed[receipt.Key] {
				missing = append(missing, receipt.Key)
			}
		}
		for key := range replayed {
			if !ledgerKeys[key] {
				extra = append(extra, key)
			}
		}
		sort.Strings(missing)
		sort.Strings(extra)
		replayMatch = len(missing) == 0 && len(extra) == 0
	}

	for _, receipt := range receipts {
		id := idents[receipt.Key]
		name := id.Employer
		if name == "" {
			name = receiptreview.UsableEmployer(receipt.Employer, receipt.Key)
		}
		aliasBoards = append(aliasBoards, receiptreview.NamedBoard{
			Key: receipt.Key, Name: name, Domain: id.Domain, Where: "qualifying receipts",
		})
	}

	rows := make([]shortRow, 0, len(receipts))
	byStatus := map[string]int{}
	byLocation := map[string]int{}
	byPlatform := map[string]map[string]int{}
	for _, receipt := range receipts {
		id := idents[receipt.Key]
		identity := id.Status
		if identity == "" {
			identity = receiptreview.IdentityAbsent
		}
		name := id.Employer
		if name == "" {
			name = receiptreview.UsableEmployer(receipt.Employer, receipt.Key)
		}
		alias, ok := receiptreview.FindAlias(receipt.Key, name, id.Domain, aliasBoards)
		aliasKey, aliasWhere := "", ""
		if ok {
			aliasKey, aliasWhere = alias.Key, alias.Where
		}
		liveBoard, onLive := liveByKey[receipt.Key]
		_, onStaged := stagedByKey[receipt.Key]
		loc := receiptreview.ClassifyLocations(locations[receipt.Key])
		decision := receiptreview.Classify(receiptreview.Input{
			OnLive: onLive, LiveInactive: onLive && liveBoard.Inactive != "",
			OnStaged: onStaged, AliasKey: aliasKey, AliasWhere: aliasWhere,
			Identity: identity, IdentityReason: id.Reason, Location: loc.Review,
		})
		locFiles := "counts-only"
		if len(locationFile[receipt.Key]) > 0 {
			locFiles = strings.Join(unique(locationFile[receipt.Key]), ",")
		}
		idFile := "none"
		if name := identityFile[receipt.Key]; name != "" {
			idFile = name
		}
		roster := "none"
		switch decision.Status {
		case receiptreview.StatusLive:
			roster = "installed-roster"
		case receiptreview.StatusStaged:
			roster = stagedByKey[receipt.Key]
		}
		rows = append(rows, shortRow{
			Key: receipt.Key, Platform: receipt.Platform, Status: decision.Status,
			Reason: decision.Reason,
			Evidence: "registry-ledger.csv#" + receipt.Key + "; receipt=" + receipt.Source +
				"; location=" + locFiles + "; identity=" + idFile + "; roster=" + roster,
			LocationReview: decision.LocationReview, Identity: identity, IdentityCode: id.Code,
			AliasOf: aliasKey, ReceiptSource: receipt.Source,
			India: receipt.India, Total: receipt.Total, Tech: receipt.Tech,
		})
		byStatus[decision.Status]++
		byLocation[decision.LocationReview]++
		if byPlatform[receipt.Platform] == nil {
			byPlatform[receipt.Platform] = map[string]int{}
		}
		byPlatform[receipt.Platform][decision.Status]++
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Status != rows[j].Status {
			return statusRank(rows[i].Status) < statusRank(rows[j].Status)
		}
		return rows[i].Key < rows[j].Key
	})
	if err := os.MkdirAll(outDir, 0o700); err != nil {
		return err
	}
	if err := writeShortlist(filepath.Join(outDir, "shortlist.csv"), rows); err != nil {
		return err
	}
	summary := map[string]any{
		"qualified": len(receipts), "by_status": byStatus, "by_location": byLocation,
		"by_platform": byPlatform, "replay_match": replayMatch,
		"replay_missing": capList(missing), "replay_extra": capList(extra),
		"replay_missing_count": len(missing), "replay_extra_count": len(extra),
	}
	blob, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "summary.json"), append(blob, '\n'), 0o600); err != nil {
		return err
	}
	fmt.Println(string(blob))
	if !replayMatch {
		return fmt.Errorf("checkpoint replay does not match the ledger (%d missing, %d extra)", len(missing), len(extra))
	}
	return nil
}

func statusRank(status string) int {
	switch status {
	case receiptreview.StatusLive:
		return 0
	case receiptreview.StatusStaged:
		return 1
	case receiptreview.StatusEligible:
		return 2
	default:
		return 3
	}
}

func unique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range in {
		if seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

func capList(in []string) []string {
	if len(in) > 30 {
		return in[:30]
	}
	return in
}

type shortRow struct {
	Key            string `json:"canonical_key"`
	Platform       string `json:"platform"`
	Status         string `json:"status"`
	Reason         string `json:"reason"`
	Evidence       string `json:"evidence_pointer"`
	LocationReview string `json:"location_review"`
	Identity       string `json:"identity_status"`
	IdentityCode   string `json:"identity_code"`
	AliasOf        string `json:"alias_of"`
	ReceiptSource  string `json:"receipt_source"`
	India          string `json:"india"`
	Total          string `json:"total"`
	Tech           string `json:"tech"`
}

func writeShortlist(path string, rows []shortRow) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600) // #nosec G304 -- output path chosen by the operator.
	if err != nil {
		return err
	}
	defer file.Close()
	w := csv.NewWriter(file)
	header := []string{
		"canonical_key", "platform", "status", "reason", "evidence_pointer", "location_review",
		"identity_status", "identity_code", "alias_of", "receipt_source", "india", "total", "tech",
	}
	if err := w.Write(header); err != nil {
		return err
	}
	for _, row := range rows {
		if err := w.Write([]string{
			row.Key, row.Platform, row.Status, row.Reason, row.Evidence, row.LocationReview,
			row.Identity, row.IdentityCode, row.AliasOf, row.ReceiptSource, row.India, row.Total, row.Tech,
		}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
