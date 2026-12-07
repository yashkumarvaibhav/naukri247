package receiptreview

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Board is one saved seed row.
type Board struct {
	Company  string
	Domain   string
	Platform string
	Token    string
	Tenant   string
	Site     string
	WD       string
	Inactive string
	Key      string
}

// Receipt is one qualifying ledger row.
type Receipt struct {
	Key      string
	Platform string
	Employer string
	Source   string
	India    string
	Total    string
	Tech     string
}

// LoadSeed reads a seed CSV and derives canonical keys.
func LoadSeed(path string) ([]Board, error) {
	rows, err := readCSV(path)
	if err != nil {
		return nil, err
	}
	out := make([]Board, 0, len(rows))
	for _, row := range rows {
		board := Board{
			Company:  row["company"],
			Domain:   row["domain"],
			Platform: row["platform"],
			Token:    row["token"],
			Tenant:   row["tenant"],
			Site:     row["site"],
			WD:       row["wd"],
			Inactive: row["inactive_reason"],
		}
		board.Key = CanonicalKey(board.Platform, board.Token, board.Tenant, board.Site, board.WD)
		if board.Key == "" {
			return nil, fmt.Errorf("seed row %q has no canonical key", board.Company)
		}
		out = append(out, board)
	}
	return out, nil
}

// LoadQualified reads qualifying rows from the registry ledger.
func LoadQualified(path string) ([]Receipt, error) {
	rows, err := readCSV(path)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []Receipt
	for _, row := range rows {
		if row["category"] != "qualified" && row["outcome"] != "confirmed_eligible_witness" {
			continue
		}
		if row["category"] != "" && row["category"] != "qualified" {
			continue
		}
		key := row["canonical_key"]
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, Receipt{
			Key:      key,
			Platform: row["platform"],
			Employer: row["employer"],
			Source:   row["source"],
			India:    row["india"],
			Total:    row["total"],
			Tech:     row["tech"],
		})
	}
	return out, nil
}

func readCSV(path string) ([]map[string]string, error) {
	file, err := os.Open(path) // #nosec G304 -- local saved evidence path, not a request URL.
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, name := range header {
		col[strings.TrimSpace(name)] = i
	}
	var rows []map[string]string
	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		row := map[string]string{}
		for name, i := range col {
			if i < len(rec) {
				row[name] = strings.TrimSpace(rec[i])
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// SampleLocations reads inspection JSON whose objects carry a key and a
// locations map or titles_and_locations rows.
func SampleLocations(data []byte) (map[string][]string, error) {
	var rows []map[string]any
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, row := range rows {
		collectSample(row, out)
		if nested, ok := row["feed_inspection"].(map[string]any); ok {
			collectSample(nested, out)
		}
	}
	return out, nil
}

func collectSample(row map[string]any, out map[string][]string) {
	key, _ := row["key"].(string)
	if key == "" {
		return
	}
	if locs, ok := row["locations"].(map[string]any); ok {
		for place := range locs {
			out[key] = append(out[key], place)
		}
	}
	pairs, ok := row["titles_and_locations"].([]any)
	if !ok {
		return
	}
	for _, pair := range pairs {
		cols, ok := pair.([]any)
		if !ok {
			continue
		}
		for _, col := range cols {
			text, _ := col.(string)
			out[key] = append(out[key], text)
		}
	}
}

// RecruiteeRoleLocations reads the public-result summary or JSONL.
// Only role location strings are kept. Offer URLs are not copied.
func RecruiteeRoleLocations(data []byte, jsonl bool) (map[string][]string, error) {
	out := map[string][]string{}
	if jsonl {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var row map[string]any
			if err := json.Unmarshal([]byte(line), &row); err != nil {
				return nil, err
			}
			addRecruitee(row, out)
		}
		return out, nil
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	boards, _ := doc["job_evidence_boards"].([]any)
	for _, item := range boards {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		key, _ := row["board"].(string)
		roles, _ := row["roles"].([]any)
		for _, role := range roles {
			addRole(key, role, out)
		}
	}
	return out, nil
}

func addRecruitee(row map[string]any, out map[string][]string) {
	key, _ := row["key"].(string)
	feeds, _ := row["feeds"].([]any)
	for _, feed := range feeds {
		obj, ok := feed.(map[string]any)
		if !ok {
			continue
		}
		roles, _ := obj["india"].([]any)
		for _, role := range roles {
			addRole(key, role, out)
		}
	}
}

func addRole(key string, role any, out map[string][]string) {
	obj, ok := role.(map[string]any)
	if !ok || key == "" {
		return
	}
	locs, _ := obj["locations"].([]any)
	for _, loc := range locs {
		text, _ := loc.(string)
		out[key] = append(out[key], text)
	}
}

// RegistryRow is the pre-verification class used to replay checkpoints.
type RegistryRow struct {
	Key   string
	Class string
}

// LoadRegistry keeps unchecked and unknown registry rows.
func LoadRegistry(path string) (map[string]RegistryRow, error) {
	rows, err := readCSV(path)
	if err != nil {
		return nil, err
	}
	out := map[string]RegistryRow{}
	for _, row := range rows {
		eligibility := row["listing_eligibility"]
		if eligibility != "unchecked" && eligibility != "unknown" {
			continue
		}
		key := row["canonical_key"]
		if key == "" {
			continue
		}
		out[key] = RegistryRow{Key: key, Class: row["class"]}
	}
	return out, nil
}

type replayRow struct {
	Outcome   string
	TotalSet  bool
	Admission string
}

var replayPlaceholders = map[string]bool{
	"not_started": true, "deferred_after_block": true, "deferred_cap": true, "deferred_slot": true,
}

// Replay is the ordered ledger replay. before and after are archive path
// prefixes. Robot receipts are applied between those two groups.
func Replay(registry map[string]RegistryRow, pilot []byte, archivePath string, before, after []string, robots [][]byte) (map[string]string, error) {
	state := map[string]replayRow{}
	for key := range registry {
		state[key] = replayRow{Outcome: "not_started"}
	}
	if len(pilot) > 0 {
		if err := mergePilot(state, registry, pilot); err != nil {
			return nil, err
		}
	}
	if err := mergeArchiveRoots(state, archivePath, before); err != nil {
		return nil, err
	}
	for _, blob := range robots {
		if err := mergeRobots(state, blob); err != nil {
			return nil, err
		}
	}
	if err := mergeArchiveRoots(state, archivePath, after); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for key, row := range state {
		out[key] = row.Outcome
	}
	return out, nil
}

func mergePilot(state map[string]replayRow, registry map[string]RegistryRow, pilot []byte) error {
	return forJSONL(pilot, func(row map[string]any) {
		key, _ := row["canonical_key"].(string)
		reg, ok := registry[key]
		if !ok {
			return
		}
		if reg.Class != "reused_receipt" && reg.Class != "carried_deferred" {
			return
		}
		if row["admission_mode"] != "live" {
			return
		}
		if _, ok := row["pilot_outcome"].(string); !ok {
			return
		}
		applyReplay(state, key, row)
	})
}

func mergeArchiveRoots(state map[string]replayRow, archivePath string, roots []string) error {
	if archivePath == "" || len(roots) == 0 {
		return nil
	}
	file, err := os.Open(archivePath) // #nosec G304 -- local checkpoint archive, not a request URL.
	if err != nil {
		return err
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	type member struct {
		name string
		body []byte
	}
	var members []member
	for {
		hdr, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		body, err := io.ReadAll(reader)
		if err != nil {
			return err
		}
		members = append(members, member{name: hdr.Name, body: body})
	}
	sort.Slice(members, func(i, j int) bool { return members[i].name < members[j].name })
	for _, root := range roots {
		for _, member := range members {
			if member.name != root+"/checkpoint.jsonl" && !strings.HasPrefix(member.name, root+"/") {
				continue
			}
			latest := map[string]map[string]any{}
			if err := forJSONL(member.body, func(row map[string]any) {
				key, _ := row["canonical_key"].(string)
				if key == "" {
					return
				}
				if _, ok := row["pilot_outcome"].(string); !ok {
					return
				}
				latest[key] = row
			}); err != nil {
				return err
			}
			source := strings.TrimSuffix(member.name, "/checkpoint.jsonl")
			for key, row := range latest {
				row["source"] = source
				applyReplay(state, key, row)
			}
		}
	}
	return nil
}

func mergeRobots(state map[string]replayRow, data []byte) error {
	if len(data) == 0 {
		return nil
	}
	var rows []map[string]any
	if err := json.Unmarshal(data, &rows); err != nil {
		return err
	}
	for _, row := range rows {
		board, _ := row["Board"].(map[string]any)
		how, _ := board["HowFound"].(string)
		_, key, ok := strings.Cut(how, "|")
		if !ok || key == "" {
			continue
		}
		status, _ := row["Status"].(string)
		detail, _ := row["Detail"].(string)
		tech, _ := numberInt(row["Tech"])
		truncated, _ := row["Truncated"].(bool)
		outcome := "deferred_inconclusive"
		switch {
		case status == "ok" && tech > 0:
			outcome = "confirmed_eligible_witness"
		case status == "empty" && !truncated && !strings.Contains(detail, "capped"):
			outcome = "complete_empty"
		case status == "empty":
			outcome = "deferred_capped"
		case status == "http_404" || strings.Contains(detail, "http_404"):
			outcome = "board_absent"
		case strings.HasPrefix(status, "robots") || status == "forbidden" || status == "challenged":
			outcome = "disallowed_access"
		}
		india, indiaSet := numberInt(row["India"])
		total, totalSet := numberInt(row["Total"])
		applyReplay(state, key, map[string]any{
			"pilot_outcome": outcome,
			"india":         india,
			"india_set":     indiaSet,
			"total":         total,
			"total_set":     totalSet,
			"tech":          tech,
		})
	}
	return nil
}

func applyReplay(state map[string]replayRow, key string, row map[string]any) {
	current, ok := state[key]
	if !ok {
		return
	}
	outcome, _ := row["pilot_outcome"].(string)
	if outcome == "" {
		return
	}
	if replayPlaceholders[outcome] && !replayPlaceholders[current.Outcome] {
		return
	}
	totalSet := false
	if _, ok := row["total"]; ok {
		_, totalSet = numberInt(row["total"])
	} else if set, ok := row["total_set"].(bool); ok {
		totalSet = set
	}
	if row["admission_mode"] == "cached_reuse" && current.Outcome == outcome && current.TotalSet {
		return
	}
	current.TotalSet = totalSet
	current.Outcome = outcome
	current.Admission, _ = row["admission_mode"].(string)
	state[key] = current
}

func forJSONL(data []byte, fn func(map[string]any)) error {
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var row map[string]any
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			return err
		}
		fn(row)
	}
	return scanner.Err()
}

func numberInt(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case json.Number:
		i, err := n.Int64()
		return int(i), err == nil
	case string:
		if n == "" {
			return 0, false
		}
		var i int
		_, err := fmt.Sscan(n, &i)
		return i, err == nil
	default:
		return 0, false
	}
}

// Identity is a saved employer review for one canonical key.
type Identity struct {
	Status   string
	Reason   string
	Code     string
	Employer string
	Domain   string
}

// LoadIdentityFile reads a verified, held, or pending identity CSV.
func LoadIdentityFile(path string) (map[string]Identity, error) {
	rows, err := readCSV(path)
	if err != nil {
		return nil, err
	}
	out := map[string]Identity{}
	for _, row := range rows {
		key := row["canonical_key"]
		if key == "" {
			continue
		}
		id := Identity{Employer: row["employer"], Domain: row["domain"]}
		switch {
		case row["identity_status"] != "":
			id.Status = row["identity_status"]
			id.Reason = row["reason"]
			if id.Status == IdentityHeld {
				id.Code = IdentityHeld
			}
		case row["hold"] != "":
			id.Status = IdentityHeld
			id.Code = row["hold"]
			id.Reason = row["hold"]
		case row["identity_review"] != "":
			id.Status = IdentityPending
			id.Code = row["identity_review"]
			id.Reason = row["identity_review"]
		default:
			continue
		}
		if id.Status != IdentityVerified && id.Status != IdentityHeld && id.Status != IdentityPending {
			id.Status = IdentityPending
			if id.Code == "" {
				id.Code = row["identity_status"]
			}
		}
		out[key] = id
	}
	return out, nil
}

// LoadManifestBoards reads staged candidate members from a dry-run manifest.
func LoadManifestBoards(path string) ([]Board, error) {
	file, err := os.ReadFile(path) // #nosec G304 -- local manifest path, not a request URL.
	if err != nil {
		return nil, err
	}
	var doc struct {
		Members []struct {
			CanonicalKey string `json:"canonical_key"`
			Employer     string `json:"employer"`
			Domain       string `json:"domain"`
			Platform     string `json:"platform"`
			Token        string `json:"token"`
			Tenant       string `json:"tenant"`
			Site         string `json:"site"`
			WD           string `json:"wd"`
		} `json:"members"`
	}
	if err := json.Unmarshal(file, &doc); err != nil {
		return nil, err
	}
	out := make([]Board, 0, len(doc.Members))
	for _, member := range doc.Members {
		key := member.CanonicalKey
		if key == "" {
			key = CanonicalKey(member.Platform, member.Token, member.Tenant, member.Site, member.WD)
		}
		out = append(out, Board{
			Company: member.Employer, Domain: member.Domain, Platform: member.Platform,
			Token: member.Token, Tenant: member.Tenant, Site: member.Site, WD: member.WD, Key: key,
		})
	}
	return out, nil
}

// QualifyingKeys returns keys replayed as a positive witness.
func QualifyingKeys(outcomes map[string]string) map[string]bool {
	out := map[string]bool{}
	for key, outcome := range outcomes {
		if outcome == "confirmed_eligible_witness" {
			out[key] = true
		}
	}
	return out
}
