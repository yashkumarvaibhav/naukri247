package extract

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"
)

// Employer names and word prefixes are review metadata only. Matching
// requires a complete normalized clause, regardless of employer or section.
//
//go:embed ignored_clauses.json
var ignoredClauseData []byte

type clauseHash = [sha256.Size]byte

var ignoredClauses = func() map[clauseHash]bool {
	index, err := loadIgnoredClauses(ignoredClauseData)
	if err != nil {
		panic(fmt.Errorf("invalid ignored_clauses.json: %w", err))
	}
	return index
}()

func normalizeClause(text string) string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.Join(words, " ")
}

func reviewedBoilerplate(text string) bool {
	return ignoredClauses[sha256.Sum256([]byte(normalizeClause(text)))]
}

func loadIgnoredClauses(data []byte) (map[clauseHash]bool, error) {
	var entries []struct {
		Hash      string   `json:"hash"`
		Employers []string `json:"employers"`
		First     string   `json:"first"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&entries); err != nil {
		return nil, err
	}
	if len(entries) == 0 || decoder.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("expected one nonempty array")
	}
	index := make(map[clauseHash]bool, len(entries))
	for i, e := range entries {
		raw, err := hex.DecodeString(e.Hash)
		if err != nil || len(raw) != sha256.Size || e.Hash != strings.ToLower(e.Hash) {
			return nil, fmt.Errorf("entry %d: invalid SHA-256", i)
		}
		key := clauseHash(raw)
		if index[key] {
			return nil, fmt.Errorf("entry %d: duplicate digest", i)
		}
		if e.First == "" || e.First != normalizeClause(e.First) || strings.Count(e.First, " ") > 3 {
			return nil, fmt.Errorf("entry %d: invalid prefix", i)
		}
		if strings.Count(e.First, " ") < 3 && sha256.Sum256([]byte(e.First)) != key {
			return nil, fmt.Errorf("entry %d: short clause digest mismatch", i)
		}
		if len(e.Employers) == 0 {
			return nil, fmt.Errorf("entry %d: missing employer", i)
		}
		seen := map[string]bool{}
		for _, name := range e.Employers {
			if name == "" || name != strings.TrimSpace(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 || seen[name] {
				return nil, fmt.Errorf("entry %d: invalid or duplicate employer", i)
			}
			seen[name] = true
		}
		index[key] = true
	}
	return index, nil
}
