package crawl

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/extract"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/jd"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/parse"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/enterprise"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform/phenom"
)

// AdmissionVersion 2 requires both location decisions and available Greenhouse
// application destinations. Version 1 counts cannot establish those checks.
const AdmissionVersion = 2

// AdmissionSample is emitted only by --count-tech. Complete is set after the
// last distinct posting, never by decoding historical totals or witness data.
type AdmissionSample struct {
	Version            int
	RulesVersion       string
	StartedUnix        int64
	Complete           bool
	Distinct           int
	Duplicates         int
	OutsideIndia       int
	UnresolvedLocation int
	Unsure             int
	Other              int // eligible but excluded from the confident technical count
	Issue              string
}

// AdmissionReason returns the first reason to hold a board for review.
// A pass still requires the discovery tool's identity and budget checks.
func (line VerifyLine) AdmissionReason(now time.Time) string {
	s := line.Sample
	switch {
	case line.Board.InactiveReason != "":
		return "inactive_board"
	case line.Board.Platform == platform.Workday || line.Board.Platform == platform.SmartRecruiters:
		return "platform_hold"
	case line.Truncated:
		return "truncated"
	case s == nil:
		return "missing_full_count"
	case s.Version != AdmissionVersion || s.RulesVersion != filter.RulesVersion:
		return "obsolete_evidence"
	case s.StartedUnix <= 0 || s.StartedUnix > now.Unix():
		return "invalid_time"
	case s.StartedUnix < now.Add(-24*time.Hour).Unix():
		return "stale"
	case s.Issue != "":
		return s.Issue
	case s.UnresolvedLocation != 0:
		return "ambiguous_location"
	case !s.Complete:
		return "incomplete"
	case line.Status != "ok" || line.RetryAtUnix != 0 || line.Detail != "":
		return "unsuccessful"
	case !line.consistentCounts():
		return "inconsistent_counts"
	case line.India < 5:
		return "too_few_eligible"
	case line.Tech == line.India-line.Tech:
		return "tie"
	case line.Tech < line.India-line.Tech:
		return "minority"
	}
	return ""
}

func (line VerifyLine) consistentCounts() bool {
	s := line.Sample
	// Subtract bounded counts so even malformed operator input cannot wrap.
	if line.Total < 0 || s.Duplicates < 0 || s.Distinct < 0 || line.Total-s.Duplicates != s.Distinct ||
		s.OutsideIndia < 0 || line.India < 0 || s.Distinct-s.OutsideIndia != line.India ||
		line.Tech < 1 || line.Tech > line.India || s.Unsure < 0 || s.Other < 0 ||
		line.India-line.Tech-s.Unsure != s.Other ||
		line.Requests < 1 || line.Requests > 86400 || line.DurationMillis < 0 || line.DurationMillis > (24*time.Hour).Milliseconds() {
		return false
	}
	left := line.Tech
	for key, n := range line.JobTypes {
		switch key {
		case "full-time", "internship", "contract", "part-time", "apprenticeship", "unknown":
		default:
			return false
		}
		if n <= 0 || n > left {
			return false
		}
		left -= n
	}
	return left == 0
}

func (s *AdmissionSample) flag(reason string) {
	if s.Issue == "" {
		s.Issue = reason
	}
}

// admissionPlace checks the list and any replacement detail independently.
// An unspecified remote scope can become a keep solely through the employer
// fallback, even when LocationUnknown is false. Probe that fallback without
// using it as evidence of eligibility or changing the crawler's decision.
func (s *AdmissionSample) admissionPlace(p platform.Posting, indiaBased bool) (filter.Place, bool) {
	locs := toLocs(p.Locations)
	place := filter.DecidePosting(p.Title, locs, indiaBased)
	ambiguous := place.LocationUnknown || place.Reason == "remote_india_company"
	if !indiaBased && !place.Keep && place.Reason == "drop_location" {
		ambiguous = filter.DecidePosting(p.Title, locs, true).Keep
	}
	switch {
	case ambiguous:
		s.UnresolvedLocation++
		s.flag("ambiguous_location")
		return place, false
	case !place.Keep:
		s.OutsideIndia++
		return place, false
	default:
		return place, true
	}
}

// countSample uses exactly the same detail opportunities as witness checking,
// once per distinct source ID. A second in-memory pass discounts employer text
// repeated across postings without consulting stored jobs or fetching again.
func (line *VerifyLine) countSample(ctx context.Context, c *httpclient.Client, src platform.Source, pb platform.Board, res platform.Result) error {
	s := line.Sample
	if res.NotModified || res.ListedTotal != nil && *res.ListedTotal != len(res.Postings) {
		s.flag("incomplete_list")
	}
	seen := make(map[string]int)
	aliases := make(map[string]bool)
	checkAlias := func(kind, key string) {
		if key == "" {
			return
		}
		if aliases[kind+key] {
			s.flag("ambiguous_identity")
		}
		aliases[kind+key] = true
	}
	type observation struct {
		post  platform.Posting
		plain string
	}
	var pending []observation
	var detailErr error
	boilerplate := jd.Boilerplate{}
	for i, p := range res.Postings {
		if p.Closed {
			continue
		}
		id := strings.TrimSpace(p.SourceJobID)
		if id == "" {
			s.flag("missing_id")
			continue
		}
		if prev, ok := seen[id]; ok {
			s.Duplicates++
			pb.CheckDuplicate(res.Postings[prev], p, false)
			continue
		}
		seen[id] = i
		s.Distinct++
		sitemapRow := p.Title == "" && p.NeedsDetail
		if id != p.SourceJobID || (!sitemapRow && strings.TrimSpace(p.Title) == "") {
			s.flag("ambiguous_posting")
			continue
		}
		var place filter.Place
		var initial filter.Decision
		fetch := p.NeedsDetail
		if !sitemapRow {
			if line.Board.Platform != platform.Radancy {
				var eligible bool
				place, eligible = s.admissionPlace(p, line.Board.IndiaBased)
				if !eligible {
					continue
				}
			}
			initial = filter.ClassifyListing(p.Title, platform.JoinFields(p.Department, p.Team))
			fetch = (initial.Keep || initial.NeedsJD) && p.NeedsDetail
		}
		if fetch {
			if pb.AllowDetail != nil && !pb.AllowDetail() {
				line.Truncated = true
				s.flag("detail_limit")
				break
			}
			if detailErr = src.Detail(ctx, c, pb, &p); detailErr != nil {
				if sitemapRow && errors.Is(detailErr, enterprise.ErrJobGone) {
					s.OutsideIndia++
					detailErr = nil
					continue
				}
				if errors.Is(detailErr, phenom.ErrDeferred) || line.Board.Platform == platform.SuccessFactors && ctx.Err() == nil && enterprise.SFPageIssue(detailErr) != "" {
					s.flag("incomplete_detail")
					detailErr = nil
					continue
				}
				s.flag("detail_failed")
				break // Still classify the observed prefix for diagnostics.
			}
		}
		plain := plainOf(p)
		if fetch && (p.NeedsDetail || (plain == "" && !enterpriseBoard(line.Board)) || p.SourceJobID != id || strings.TrimSpace(p.Title) == "") {
			s.flag("incomplete_detail")
			continue
		}
		if line.Board.Platform == platform.Radancy && !hasIndianAddress(p) {
			s.OutsideIndia++
			continue
		}
		if fetch {
			var eligible bool
			place, eligible = s.admissionPlace(p, line.Board.IndiaBased)
			if !eligible {
				continue
			}
			if sitemapRow {
				initial = filter.ClassifyListing(p.Title, platform.JoinFields(p.Department, p.Team))
			}
		}
		if confirmedWorksite(place, p, plain) || !filter.GateOverseas(place, plain).Keep {
			s.OutsideIndia++
			continue
		}
		// Different IDs sharing a canonical identity cannot prove distinct jobs.
		checkAlias("req:", strings.TrimSpace(p.RequisitionID))
		checkAlias("url:", applyIdentity(p))
		line.India++
		if !initial.Keep && !initial.NeedsJD {
			s.Other++
			continue
		}
		boilerplate.Observe(plain)
		pending = append(pending, observation{p, plain})
	}
	for _, item := range pending {
		p, plain := item.post, item.plain
		d := filter.ClassifyWithBoilerplate(p.Title, platform.JoinFields(p.Department, p.Team), plain, boilerplate)
		switch {
		case extract.ExplicitInternalOnly(p.Title, plain):
			s.Other++
		case d.Unsure || d.NeedsJD || d.Keep && d.EvidenceStrength != "strong" && d.EvidenceStrength != "corroborated":
			s.Unsure++
		case !d.Keep:
			s.Other++
		default:
			line.Tech++
			if line.JobTypes == nil {
				line.JobTypes = make(map[string]int)
			}
			line.JobTypes[parse.JobType(p.Employment, p.Title, plain)]++
		}
	}
	if detailErr != nil {
		return detailErr
	}
	s.Complete = s.Issue == "" && !line.Truncated && ctx.Err() == nil
	return ctx.Err()
}
