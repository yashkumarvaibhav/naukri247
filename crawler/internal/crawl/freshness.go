package crawl

// CatalogRefresh is the explicit freshness decision for one finished invocation.
// Stored crawl_runs columns cannot make it: the writer leaves platform and board
// empty for every invocation, boards_ok counts truncated boards, and finished_at
// is set for failed, empty-of-success, and scoped runs as well.
//
// A qualifying refresh matches the scheduled crawl: no platform, board, or
// positive limit. It also has at least one complete observation, which is a
// non-truncated ok board or a not-modified board. A pass that stores no new
// listings still qualifies. Board failures and truncated boards do not erase a
// pass that still has a complete observation, and they do not qualify a pass
// that has none. An empty pass, a run-level error, and a platform, board, or
// limit invocation do not qualify.
func CatalogRefresh(platform, board string, limit, boardsOK, boardsTruncated, boardsNotModified int, runErr string) bool {
	if platform != "" || board != "" || limit > 0 || runErr != "" {
		return false
	}
	if boardsOK < boardsTruncated || boardsTruncated < 0 || boardsNotModified < 0 {
		return false
	}
	return boardsOK - boardsTruncated + boardsNotModified > 0
}
