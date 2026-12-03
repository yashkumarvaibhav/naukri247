package crawl

// catalogRefresh reports whether an unfiltered pass completed at least half of
// its scheduled boards. Both a non-truncated success and a 304 count, even when
// the pass added no jobs.
func catalogRefresh(opt Options, scheduled int, sum Summary) bool {
	if scheduled == 0 || opt.Platform != "" || opt.Board != "" || opt.Limit > 0 {
		return false
	}
	completed := sum.BoardsOK - sum.BoardsTruncated + sum.BoardsNotModified
	return completed >= scheduled-scheduled/2
}
