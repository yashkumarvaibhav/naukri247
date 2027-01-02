package store

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Keep level numbers and seniority. A change in word order alone is harmless.
func titleKey(title string) string {
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '+' && r != '#' })
	slices.Sort(words)
	return strings.Join(words, " ")
}

type identity struct {
	board, job          int64
	id, title, req, url string
	locations           []string
	absent              bool
}

func identify(board, job int64, p Posting) identity {
	return identity{board: board, job: job, id: p.SourceJobID, title: titleKey(p.Title), req: p.RequisitionID, url: p.ApplyNorm, locations: p.Locations}
}

func (a identity) strong(b identity) bool {
	return a.req != "" && a.req == b.req || a.url != "" && a.url == b.url
}

func (a identity) compatible(b identity) bool {
	return a.board != b.board || a.title != "" && a.title == b.title
}

type storedEntry struct {
	identity
	canonical, link, label string
	posted                 *time.Time
	fact                   *platform.DateFact
	first                  time.Time
}

const entryBaseSQL = `SELECT j.company_id,c.name,j.id,j.title,j.apply_url,s.board_id,s.source_job_id,
 COALESCE(s.source_title,''),s.requisition_id,s.apply_url,s.apply_url_norm,COALESCE(s.source_locations,CASE WHEN j.details->>'city_source' IN ('text','title') THEN '{}'::text[] ELSE j.locations END),
 s.source_posted_at,coalesce(s.date_fact,ls.fact),s.first_seen_at,s.missed_runs>0
 FROM jobs.jobs j JOIN jobs.companies c ON c.id=j.company_id `

const entrySQL = entryBaseSQL + `JOIN jobs.job_sources s ON s.job_id=j.id ` + legacySourceJoin

// Keep every sibling but bind the source lookup to each employer job.
// OFFSET 0 prevents flattening into a full source scan for large employers.
const catalogSQL = entryBaseSQL + `
 CROSS JOIN LATERAL (SELECT * FROM jobs.job_sources WHERE job_id=j.id OFFSET 0) s ` + legacySourceJoin + `
 WHERE j.company_id=$1 ORDER BY j.id,s.first_seen_at,s.id`

func readEntry(rows pgx.Rows) (int64, string, storedEntry, error) {
	var e storedEntry
	var company int64
	var name, storedNorm string
	err := rows.Scan(&company, &name, &e.job, &e.canonical, &e.link, &e.board, &e.id, &e.label, &e.req, &e.url, &storedNorm, &e.locations, &e.posted, &e.fact, &e.first, &e.absent)
	// An empty identity marks a shared destination. It supplies neither
	// duplicate evidence nor a canonical-link tie breaker.
	if storedNorm == "" {
		e.url, e.link = "", ""
	} else {
		// Refresh nonempty identities written before job parameters were retained.
		e.url = normalize.ApplyURL(e.url)
		e.link = normalize.ApplyURL(e.link)
	}
	e.title = titleKey(e.label)
	if e.label == "" {
		e.title = titleKey(e.canonical)
	}
	return company, name, e, err
}

// Prefer the title the user saw, then the link, then the oldest source.
// The input is ordered by first observation and row ID.
func affinity(e storedEntry) int {
	n := 0
	if e.title == titleKey(e.canonical) {
		n += 8
		if e.label == e.canonical {
			n += 4
		}
		if e.label != "" {
			n++
		}
	}
	if e.url != "" && e.url == e.link {
		n += 2
	}
	return n
}

// A shared requisition from a third board must not bridge two titles on
// the same board. Check every member before admitting another source.
func partition(group []storedEntry) [][]storedEntry {
	slices.SortStableFunc(group, func(a, b storedEntry) int { return affinity(b) - affinity(a) })
	var parts [][]storedEntry
	for _, e := range group {
		selected := -1
		for i, part := range parts {
			if belongs(e, part[0]) && !slices.ContainsFunc(part, func(other storedEntry) bool { return !e.compatible(other.identity) }) {
				selected = i
				break
			}
		}
		if selected < 0 {
			parts = append(parts, []storedEntry{e})
		} else {
			parts[selected] = append(parts[selected], e)
		}
	}
	return parts
}

type catalog struct {
	byKey   map[string][]identity
	members map[int64][]identity
	moved   map[string]storedEntry
	repair  map[int64]storedEntry
}

func (c *catalog) add(a identity) {
	c.members[a.job] = append(c.members[a.job], a)
	for prefix, key := range map[string]string{"r": a.req, "u": a.url, "t": a.title} {
		if key != "" {
			c.byKey[prefix+key] = append(c.byKey[prefix+key], a)
		}
	}
}

func loadCatalog(ctx context.Context, tx pgx.Tx, in ApplyInput) (*catalog, error) {
	rows, err := tx.Query(ctx, catalogSQL, in.CompanyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	current := map[string]Posting{}
	for _, p := range in.Postings {
		if _, ok := current[p.SourceJobID]; !ok {
			current[p.SourceJobID] = p
		}
	}
	present := map[string]bool{}
	for _, id := range in.PresentSourceIDs {
		present[id] = true
	}
	c := &catalog{
		byKey: map[string][]identity{}, members: map[int64][]identity{},
		moved: map[string]storedEntry{}, repair: map[int64]storedEntry{},
	}
	var group []storedEntry
	for rows.Next() {
		_, _, e, err := readEntry(rows)
		if err != nil {
			return nil, err
		}
		if len(group) > 0 && group[0].job != e.job {
			c.plan(group, in.BoardID, current)
			group = group[:0]
		}
		if e.board == in.BoardID {
			if p, ok := current[e.id]; ok {
				e.identity = identify(in.BoardID, e.job, p)
				e.label = p.Title
				if p.PostedAt != nil || p.DateFact != nil {
					e.posted, e.fact = p.PostedAt, p.DateFact
				}
			} else if !in.Truncated {
				e.absent = !present[e.id]
			}
		}
		group = append(group, e)
	}
	if len(group) > 0 {
		c.plan(group, in.BoardID, current)
	}
	return c, rows.Err()
}

// A missing predecessor may coexist for one more successful observation.
// Do not split it from the source that replaced it.
func belongs(e, anchor storedEntry) bool {
	if !e.compatible(anchor.identity) {
		return false
	}
	if e.strong(anchor.identity) {
		return true
	}
	if e.title != anchor.title {
		return false
	}
	if e.board != anchor.board || e.absent || anchor.absent {
		return true
	}
	if e.req != "" && anchor.req != "" && e.req != anchor.req {
		return false
	}
	return len(e.locations) > 0 && len(anchor.locations) > 0 && !sameSet(e.locations, anchor.locations)
}

func (c *catalog) plan(group []storedEntry, board int64, current map[string]Posting) {
	if len(group) == 1 {
		c.add(group[0].identity)
		return
	}
	parts := partition(group)
	for i, part := range parts {
		for _, e := range part {
			if _, seen := current[e.id]; i != 0 && e.board == board && seen {
				c.moved[e.id] = e
				c.repair[e.job] = parts[0][0]
				continue
			}
			c.add(e.identity)
		}
	}
}

// Compare word trigrams only for plausible city copies, replacements or
// alternate boards. Short generic snippets cannot establish identity.
func similarBody(a, b string) bool {
	if len(a) < 120 || len(b) < 120 {
		return false
	}
	if a == b {
		return true
	}
	shingles := func(s string) map[string]bool {
		w := strings.Fields(strings.ToLower(s))
		set := map[string]bool{}
		for i := 2; i < len(w); i++ {
			set[strings.Join(w[i-2:i+1], " ")] = true
		}
		return set
	}
	x, y := shingles(a), shingles(b)
	overlap := 0
	for k := range x {
		if y[k] {
			overlap++
		}
	}
	return overlap >= 20 && 10*overlap >= 9*(len(x)+len(y)-overlap)
}

func (c *catalog) findDup(ctx context.Context, tx pgx.Tx, board int64, p Posting) (int64, error) {
	a := identify(board, 0, p)
	// Prefer an agreeing title when the same requisition is reused.
	for _, key := range []string{"t" + a.title, "r" + a.req, "u" + a.url} {
		for _, b := range c.byKey[key] {
			if a.strong(b) && c.accepts(a, b.job) {
				return b.job, nil
			}
		}
	}
	if len(p.Plain) < 120 || !p.HasPlain {
		return 0, nil
	}
	checked := map[int64]bool{}
	for _, b := range c.byKey["t"+a.title] {
		if checked[b.job] {
			continue
		}
		if a.req != "" && b.req != "" && a.req != b.req {
			continue
		}
		if board == b.board && !b.absent && (len(a.locations) == 0 || len(b.locations) == 0 || sameSet(a.locations, b.locations)) {
			continue
		}
		checked[b.job] = true
		if !c.accepts(a, b.job) {
			continue
		}
		var desc []byte
		if err := tx.QueryRow(ctx, "SELECT description FROM jobs.jobs WHERE id=$1", b.job).Scan(&desc); err != nil {
			return 0, err
		}
		if similarBody(p.Plain, gunzipText(desc)) {
			return b.job, nil
		}
	}
	return 0, nil
}

func (c *catalog) accepts(a identity, job int64) bool {
	for _, b := range c.members[job] {
		if !a.compatible(b) {
			return false
		}
	}
	return true
}

// Restore the dates of the retained job as well as the new rows. The source
// timestamps predate the split and remain attached to the original source IDs.
func (c *catalog) restore(ctx context.Context, tx pgx.Tx) error {
	for job, anchor := range c.repair {
		if _, err := tx.Exec(ctx, `UPDATE jobs.jobs SET first_seen_at=(
    SELECT min(first_seen_at) FROM jobs.job_sources WHERE job_id=$1
  ) WHERE id=$1`, job); err != nil {
			return err
		}
		if anchor.posted != nil || anchor.fact != nil {
			if err := writePublicationDate(ctx, tx, job, anchor.posted, anchor.fact); err != nil {
				return err
			}
		}
		changed, err := reconcileJob(ctx, tx, job)
		if err != nil {
			return err
		}
		if changed {
			if _, err := bumpHoldRevision(ctx, tx); err != nil {
				return err
			}
		}
	}
	return nil
}
