package platform

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Publication filters placeholder years used by ATS exports. Old, real
// postings have no rolling age cutoff. Do not use this to parse expiry.
func Publication(t time.Time) *time.Time {
	if t.Year() < 1971 || t.Year() >= 2100 {
		return nil
	}
	return &t
}

// PublicationTime accepts complete days and absolute instants. Calendar-only
// inputs stay on that day in UTC. Never guess month/day order or a missing day.
func PublicationTime(raw string) *time.Time {
	s := strings.TrimSpace(raw)
	if len(s) >= 8 && len(s) <= 10 && strings.Count(s, "/") == 2 && strings.IndexByte(s, '/') <= 2 {
		return slashDay(s)
	}
	if t := ParseTime(s); t != nil {
		return Publication(*t)
	}
	if len(s) == 10 || len(s) == 13 {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 0 {
			if len(s) == 13 {
				return Publication(time.UnixMilli(n).UTC())
			}
			return Publication(time.Unix(n, 0).UTC())
		}
	}
	for _, format := range []string{"2006-01-02T15:04:05-0700", "2006-01-02 15:04:05 -0700", "2006-01-02 15:04:05Z07:00", "2006/01/02", "2 Jan 2006", "2 January 2006", "Jan 2, 2006", "January 2, 2006", "2-Jan-2006", "2-January-2006", time.RFC1123Z, time.RFC1123, "Mon, 02 Jan 2006 15:04:05 GMT"} {
		if t, err := time.Parse(format, s); err == nil {
			return Publication(t)
		}
	}
	// A timezone-free ATS datetime establishes its displayed day only.
	for _, format := range []string{"2006-01-02T15:04:05", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(format, s); err == nil {
			return Publication(t.Truncate(24 * time.Hour))
		}
	}
	return nil
}

func creationEvidence(kind string) bool {
	return kind == "createdAt" || kind == "created_at" || strings.HasSuffix(kind, ".createdAt") || strings.HasSuffix(kind, ".created_at")
}

// A job creation stamp is the last posting fallback. Page metadata and an
// unlabelled heading day are weaker than an explicit publication field.
func evidenceRank(kind string) int {
	switch {
	case strings.HasPrefix(kind, "original."):
		return 5
	case creationEvidence(kind):
		return -1
	case strings.HasPrefix(kind, "page."):
		return 0
	case kind == "heading.date":
		return 1
	case kind == "label" || kind == "posted.element":
		return 2
	case strings.HasPrefix(kind, "data-") || strings.HasPrefix(kind, "itemprop.") || strings.HasPrefix(kind, "property.") || strings.HasPrefix(kind, "name."):
		return 3
	default:
		return 4
	}
}

func civilDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (p *Posting) OfferDate(kind, raw string) {
	if raw != "" {
		p.OfferParsedDate(kind, raw, PublicationTime(raw))
	}
}

// OfferParsedDate preserves the reader's locale and format validation.
// Only zoned clocks or epoch fields identify an instant. A calendar day
// or floating ATS clock cannot be made more precise by parsing it.
func (p *Posting) OfferParsedDate(kind, raw string, t *time.Time) {
	s := strings.TrimSpace(raw)
	if t == nil {
		if !creationEvidence(kind) && s != "" {
			p.literalPeriod(kind, s)
			p.relative(kind, strings.TrimPrefix(s, "Posted "))
		}
		return
	}
	precision := "day"
	if colon := strings.IndexByte(s, ':'); colon >= 0 {
		zone := s[colon:]
		if strings.ContainsAny(zone, "Zz+-") || strings.HasSuffix(zone, " UTC") || strings.HasSuffix(zone, " GMT") {
			precision = "instant"
		}
	} else if (len(s) == 10 || len(s) == 13) && strings.Trim(s, "0123456789") == "" {
		precision = "instant"
	}
	p.offer(kind, t, precision)
}

// OfferTime receives a verified instant from a typed timestamp field.
func (p *Posting) OfferTime(kind string, t *time.Time) { p.offer(kind, t, "instant") }

func (p *Posting) offer(kind string, t *time.Time, precision string) {
	if t == nil || p.DateEvidence == "ashby.publishedAt" {
		return
	}
	const suffix = "+reposted"
	incoming := strings.TrimSuffix(kind, suffix)
	current := strings.TrimSuffix(p.DateEvidence, suffix)
	rank, old := evidenceRank(incoming), evidenceRank(current)
	if p.DateConflict {
		if rank <= old {
			return
		}
		p.DateConflict = false
	}
	if p.PostedAt != nil && rank == 0 && old == 0 && !p.PostedAt.Equal(*t) && !civilDay(*t).Equal(civilDay(*p.PostedAt)) {
		p.DateConflict = true
		p.PostedAt = nil
		return
	}
	if p.PostedAt == nil || incoming == "ashby.publishedAt" {
		p.PostedAt, p.DateEvidence, p.datePrecision = t, kind, precision
		return
	}
	// Fallbacks never establish a second publication, even if they are older.
	if rank < 2 || old < 2 {
		if rank > old || rank == old && t.Before(*p.PostedAt) {
			p.PostedAt, p.DateEvidence, p.datePrecision = t, kind, precision
		}
		return
	}
	a, b := civilDay(*t), civilDay(*p.PostedAt)
	repost := incoming != kind || current != p.DateEvidence
	if !a.Equal(b) && !t.Equal(*p.PostedAt) {
		repost = true
		if a.Before(b) {
			p.PostedAt, current, p.datePrecision = t, incoming, precision
		}
	} else if rank > old || rank == old && t.Before(*p.PostedAt) {
		p.PostedAt, current, p.datePrecision = t, incoming, precision
	}
	if repost {
		current += suffix
	}
	p.DateEvidence = current
}

// MergeDate keeps the winning instant, including its original UTC offset.
func (p *Posting) MergeDate(other Posting) {
	p.offerPeriod(other.period)
	p.periodConflict = p.periodConflict || other.periodConflict
	p.offerAge(other.age)
	p.ageConflict = p.ageConflict || other.ageConflict
	if other.DateConflict {
		if p.PostedAt == nil || evidenceRank(p.DateEvidence) < 2 {
			p.PostedAt, p.DateEvidence, p.DateConflict = nil, other.DateEvidence, true
		}
		return
	}
	p.offer(other.DateEvidence, other.PostedAt, other.datePrecision)
}

// A unique valid order, or two identical interpretations, is safe without
// a locale. Ambiguous text supplies no independent vote. Another bound
// absolute date can still establish the day.
func slashDay(raw string) *time.Time {
	dmy, de := time.Parse("2/1/2006", raw)
	mdy, me := time.Parse("1/2/2006", raw)
	switch {
	case de == nil && (me != nil || dmy.Equal(mdy)):
		return Publication(dmy)
	case me == nil && de != nil:
		return Publication(mdy)
	}
	return nil
}

const calendarPattern = `(?:\d{4}-\d{2}-\d{2}|\d{1,2}/\d{1,2}/\d{4}|\d{1,2}[ -][a-z]{3,9}[ -]\d{4}|[a-z]{3,9} \d{1,2}, \d{4})`
const publicationLabel = `(?:job )?(originally |first )?(?:post date|posting date|posted date|date posted|posted(?: on)?|published(?: on)?|publication date|advertised on|date published|published date)`

var labelledValue = regexp.MustCompile(`(?i)^` + publicationLabel + `(?:\s*[:–—-]\s*|\s+)(.+)$`)
var labelOnly = regexp.MustCompile(`(?i)^` + publicationLabel + `\s*[:–—-]?$`)

const labelledCalendar = `(?i)^` + publicationLabel + `(?:\s*[:–—-]\s*|\s+)(` + calendarPattern + `)`

var labelledDay = regexp.MustCompile(labelledCalendar + `(?:$|[ |·•,])`)
var markedDay = regexp.MustCompile(labelledCalendar + `$`)
var calendarMarker = regexp.MustCompile(`^[📅📆🗓]\x{FE0F}? *`)

// LabelledDates takes job-local lines, never the flattened text of a board.
func (p *Posting) LabelledDates(text string) {
	var labels Posting
	labels.labelLines(text, "label")
	p.mergeCareerLabels(labels)
}

func (p *Posting) labelLines(text, source string) {
	p.localLabels(text, source, p, true)
}

// ListingLabels preserves the original set of dates used in career-page
// row admission and inline duplicate keys. New text evidence is only for
// a job that has already been identified.
func (p *Posting) ListingLabels(text string) {
	p.localLabels(text, "label", p, false)
}

// ListingDates uses the listing grammar within one JSON job. Keep the
// unfiltered admission vote separate so boundaries cannot drop a row.
func (p *Posting) ListingDates(text string) {
	var labels Posting
	labels.scanLabels(text, "label", &labels, false, true)
	p.mergeCareerLabels(labels)
}

// A marked fact must occupy the entire line. A document reader can hold
// these separately until it has verified the job heading and boundaries.
func (p *Posting) localLabels(text, source string, marked *Posting, exact bool) {
	p.scanLabels(text, source, marked, exact, exact)
}

func (p *Posting) scanLabels(text, source string, marked *Posting, exact, scoped bool) {
	var pending string
	var seenID bool
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			continue
		}
		if scoped {
			if unrelatedSection.MatchString(line) {
				break
			}
			if jobIDLine.MatchString(line) {
				if seenID {
					break
				}
				seenID = true
			}
		}
		if otherJobs.MatchString(line) {
			if source != "label" || scoped {
				break
			}
			marked = nil
		}
		target, pattern := p, labelledDay
		if prefix := calendarMarker.FindString(line); prefix != "" {
			if marked == nil {
				continue
			}
			line, target, pattern = line[len(prefix):], marked, markedDay
		}
		if m := pattern.FindStringSubmatch(line); m != nil {
			kind := labelKind(source, m[1])
			if exact && marked != nil && strings.HasSuffix(line, m[2]) {
				target.offer(kind, PublicationDay(m[2]), "day")
			} else {
				target.OfferDate(kind, m[2])
			}
			pending = ""
			continue
		}
		if exact && marked != nil {
			pending = marked.exactLabel(line, source, pending)
		}
		if m := labelledValue.FindStringSubmatch(line); m != nil {
			target.relative(source, m[2])
		}
	}
}

// MergeRepeatedDate is only for readers already coalescing duplicate keys.
// A key reused for a different title or requisition cannot supply evidence.
func (p *Posting) MergeRepeatedDate(other Posting) {
	if p.SourceJobID == "" || p.SourceJobID != other.SourceJobID || !strings.EqualFold(strings.TrimSpace(p.Title), strings.TrimSpace(other.Title)) {
		return
	}
	if p.RequisitionID != "" && other.RequisitionID != "" && p.RequisitionID != other.RequisitionID {
		return
	}
	p.MergeDate(other)
}
