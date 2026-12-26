// Package seed reads and writes data/seed_boards.csv.
package seed

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/zohorecruit"
)

// Board is one row of the seed list.
type Board struct {
	Company        string
	Domain         string
	Platform       string
	Token          string
	Tenant         string
	Site           string
	WD             string
	IndiaBased     bool
	HowFound       string
	InactiveReason string `json:",omitempty"`
}

// Load reads a seed CSV. The header is required.
func Load(path string) ([]Board, error) {
	f, err := os.Open(path) // #nosec G304 G703 -- path is SEED_PATH or a CLI flag, not a request URL.
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.TrimSpace(strings.ToLower(h))] = i
	}
	for _, name := range []string{"company", "domain", "platform", "how_found"} {
		if _, ok := col[name]; !ok {
			return nil, fmt.Errorf("seed csv missing column %s", name)
		}
	}
	var out []Board
	line := 1
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		line++
		b := Board{
			Company:        field(rec, col, "company"),
			Domain:         field(rec, col, "domain"),
			Platform:       strings.ToLower(field(rec, col, "platform")),
			Token:          field(rec, col, "token"),
			Tenant:         field(rec, col, "tenant"),
			Site:           field(rec, col, "site"),
			WD:             field(rec, col, "wd"),
			IndiaBased:     truth(field(rec, col, "india_based")),
			HowFound:       field(rec, col, "how_found"),
			InactiveReason: field(rec, col, "inactive_reason"),
		}
		if b.Company == "" && b.Platform == "" {
			continue
		}
		if err := b.Valid(); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		out = append(out, b)
	}
	return out, nil
}

// Write saves boards with the standard header.
func Write(path string, boards []Board) error {
	f, err := os.Create(path) // #nosec G304 G703 -- path is an explicit CLI output path.
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.Write([]string{"company", "domain", "platform", "token", "tenant", "site", "wd", "india_based", "how_found", "inactive_reason"}); err != nil {
		return err
	}
	for _, b := range boards {
		india := "false"
		if b.IndiaBased {
			india = "true"
		}
		if err := w.Write([]string{b.Company, b.Domain, b.Platform, b.Token, b.Tenant, b.Site, b.WD, india, b.HowFound, b.InactiveReason}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// Valid checks identifiers that would be placed in a URL.
func (b Board) Valid() error {
	switch b.Platform {
	case platform.Greenhouse, platform.Lever, platform.Ashby, platform.SmartRecruiters, platform.Workday, platform.Workable, platform.JSONLD, platform.Keka, platform.ZohoRecruit, platform.Eightfold, platform.Oracle, platform.SuccessFactors, platform.RippleHire, platform.BambooHR, platform.Breezy, platform.Kula, platform.Radancy, platform.Phenom, platform.Freshteam, platform.Recruitee, platform.Teamtailor, platform.CareerPage:
	default:
		return fmt.Errorf("unknown platform %q", b.Platform)
	}
	if b.Company == "" || b.Domain == "" {
		return fmt.Errorf("company and domain are required")
	}
	pb := platform.Board{Token: b.Token, Tenant: b.Tenant, Site: b.Site, WD: b.WD}
	if !pb.Valid(b.Platform) {
		return fmt.Errorf("invalid board id for %s", b.Platform)
	}
	return nil
}

// Key is the identity used by --board.
func (b Board) Key() string {
	if b.Platform == platform.Workday {
		return b.Tenant
	}
	return b.Token
}

func field(rec []string, col map[string]int, name string) string {
	i, ok := col[name]
	if !ok || i >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[i])
}

func truth(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "y":
		return true
	default:
		return false
	}
}

// ReportBoard is the platform-qualified identity used in scheduled receipts.
type ReportBoard struct {
	Platform string
	Key      string
}

// ReportBoard distinguishes sites within Workday tenants and Zoho accounts.
func (b Board) ReportBoard() ReportBoard {
	key := b.Key()
	switch b.Platform {
	case platform.Workday, platform.Oracle, platform.RippleHire, platform.Kula, platform.Radancy:
		key += "/" + b.Site
	case platform.ZohoRecruit:
		portal := b.Site
		if portal == "" {
			portal = zohorecruit.DefaultPortal
		}
		key += "/" + portal
	}
	return ReportBoard{Platform: b.Platform, Key: key}
}
