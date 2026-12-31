package crawl

import (
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// The board rules version advances only on a complete list. Keep successful
// detail proofs during partial upgrades alongside the existing exclusion keys.
// A retry is tied to the source ID, including before its first public row.
const (
	checkedPrefix = "marks-checked:" + filter.RulesVersion + ":"
	retryPrefix   = "marks-retry:"
)

func (h sourceHistory) upgrading() bool {
	return h.rules != "" && h.rules != filter.RulesVersion
}

func (h sourceHistory) retry(id string) bool { return h.excluded[retryPrefix+id] }

func (h sourceHistory) refresh(id, sig string) bool {
	if h.retry(id) {
		return true
	}
	// Existing exclusions already have their own reuse and recheck paths.
	if h.excluded[sig] || h.excluded["location:"+sig] {
		return false
	}
	info := h.sources[id]
	return h.upgrading() && info.Stored && sig != "" && baseSig(info.ListSignature) == sig && !h.excluded[checkedPrefix+sig]
}

// Separate transient evidence from permanent list exclusions. Do not
// consume a retry until a fresh, proved detail actually resolves it.
func (h sourceHistory) saveMarks(excluded []string, pending map[string]bool, kept []store.Posting, partial bool) []string {
	for key := range h.excluded {
		if id, ok := strings.CutPrefix(key, retryPrefix); ok {
			if _, handled := pending[id]; !handled && partial {
				pending[id] = true
			}
		}
		if partial && h.upgrading() && strings.HasPrefix(key, checkedPrefix) {
			excluded = append(excluded, key)
		}
	}
	for id, wait := range pending {
		if wait {
			excluded = append(excluded, retryPrefix+id)
		}
	}
	if partial && h.upgrading() {
		for _, row := range kept {
			if row.HasPlain && row.ListSignature != "" {
				excluded = append(excluded, checkedPrefix+baseSig(row.ListSignature))
			}
		}
	}
	return excluded
}
