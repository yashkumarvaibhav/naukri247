// Package greenhouse fetches the public Greenhouse job board API.
package greenhouse

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/normalize"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

// Source is the Greenhouse connector.
type Source struct{}

// Fetch lists jobs without description content.
func (Source) Fetch(ctx context.Context, c *httpclient.Client, b platform.Board) (platform.Result, error) {
	if !b.Valid(platform.Greenhouse) {
		return platform.Result{}, fmt.Errorf("invalid greenhouse token")
	}
	u := platform.BaseURL(ctx, "https://boards-api.greenhouse.io") + "/v1/boards/" + b.Token + "/jobs"
	h := map[string]string{}
	if b.ETag != "" {
		h["If-None-Match"] = b.ETag
	}
	res, err := c.Get(ctx, u, h)
	if err != nil {
		return platform.Result{}, err
	}
	if res.Status == http.StatusNotModified {
		return platform.Result{NotModified: true, ETag: firstNonEmpty(res.ETag, b.ETag)}, nil
	}
	if res.Status != http.StatusOK {
		return platform.Result{}, &httpclient.StatusError{Status: res.Status, Path: "/v1/boards/" + b.Token + "/jobs"}
	}
	var body struct {
		Jobs []ghJob `json:"jobs"`
	}
	if err := json.Unmarshal(res.Body, &body); err != nil {
		return platform.Result{}, err
	}
	if b.AdmissionIssue != nil {
		var declared struct {
			Meta struct {
				Total *int `json:"total"`
			} `json:"meta"`
		}
		if err := json.Unmarshal(res.Body, &declared); err != nil ||
			declared.Meta.Total != nil && *declared.Meta.Total != len(body.Jobs) {
			b.AdmissionIssue("incomplete_list")
		}
	}
	out := make([]platform.Posting, 0, len(body.Jobs))
	for _, j := range body.Jobs {
		out = append(out, j.posting())
	}
	return platform.Result{Postings: out, ETag: res.ETag}, nil
}

// Detail loads the description for one job.
func (Source) Detail(ctx context.Context, c *httpclient.Client, b platform.Board, p *platform.Posting) error {
	if !b.Valid(platform.Greenhouse) || p.SourceJobID == "" {
		return fmt.Errorf("invalid greenhouse detail request")
	}
	u := platform.BaseURL(ctx, "https://boards-api.greenhouse.io") + "/v1/boards/" + b.Token + "/jobs/" + p.SourceJobID
	res, err := c.Get(ctx, u, nil)
	if err != nil {
		return err
	}
	if res.Status != http.StatusOK {
		return &httpclient.StatusError{Status: res.Status, Path: "/jobs/" + p.SourceJobID}
	}
	var j ghJob
	if err := json.Unmarshal(res.Body, &j); err != nil {
		return err
	}
	filled := j.posting()
	if b.AdmissionIssue != nil && (filled.SourceJobID != p.SourceJobID ||
		filled.Title != "" && filled.Title != p.Title ||
		p.RequisitionID != "" && filled.RequisitionID != "" && p.RequisitionID != filled.RequisitionID) {
		b.AdmissionIssue("conflicting_detail")
	}
	// Only full verification needs detail destinations. Keep the list URL
	// for ordinary crawls. The verifier compares the resulting URL across IDs.
	if b.AdmissionIssue != nil && strings.TrimSpace(filled.ApplyURL) != "" {
		detail := normalize.ApplyURL(filled.ApplyURL)
		if detail == "" || strings.TrimSpace(p.ApplyURL) != "" && normalize.ApplyURL(p.ApplyURL) != detail {
			b.AdmissionIssue("conflicting_detail")
		} else {
			p.ApplyURL = filled.ApplyURL
		}
	}
	p.DescriptionHTML = filled.DescriptionHTML
	p.DescriptionPlain = filled.DescriptionPlain
	if filled.Department != "" {
		p.Department = filled.Department
	}
	if filled.SourceJobID == p.SourceJobID {
		p.MergeDate(filled)
	}
	if filled.Team != "" {
		p.Team = filled.Team
	}
	if filled.Employment != "" {
		p.Employment = filled.Employment
	}
	if p.RequisitionID == "" {
		p.RequisitionID = filled.RequisitionID
	}
	if len(filled.Locations) > 0 {
		p.Locations = filled.Locations
		p.Workplace = filled.Workplace
	}
	p.NeedsDetail = p.DescriptionHTML == "" && p.DescriptionPlain == ""
	return nil
}

type ghJob struct {
	platform.PublicationAliases
	ID             platform.FlexID `json:"id"`
	Title          string          `json:"title"`
	AbsoluteURL    string          `json:"absolute_url"`
	UpdatedAt      string          `json:"updated_at"`
	FirstPublished string          `json:"first_published"`
	PublishedAt    string          `json:"published_at"`
	RequisitionID  string          `json:"requisition_id"`
	Content        string          `json:"content"`
	Location       struct {
		Name string `json:"name"`
	} `json:"location"`
	Departments []struct {
		Name string `json:"name"`
	} `json:"departments"`
	Offices []struct {
		Name     string `json:"name"`
		Location string `json:"location"`
	} `json:"offices"`
	Metadata []ghMeta `json:"metadata"`
}

type ghMeta struct {
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

func (j ghJob) posting() platform.Posting {
	p := platform.Posting{
		SourceJobID:   string(j.ID),
		RequisitionID: j.RequisitionID,
		Title:         j.Title,
		ApplyURL:      j.AbsoluteURL,

		DescriptionHTML:  j.Content,
		DescriptionPlain: htmltext.Normalize(j.Content),
		NeedsDetail:      strings.TrimSpace(j.Content) == "",
	}
	p.LegacyDate = platform.ParseTime(j.UpdatedAt)
	p.OfferDate("published_at", j.PublishedAt)
	p.OfferDate("original.first_published", j.FirstPublished)
	p.OfferDate("original.first_published_at", firstMeta(j.Metadata, "first published", "original posting date"))
	if len(j.Departments) > 0 {
		p.Department = strings.TrimSpace(j.Departments[0].Name)
	}
	if p.Department == "" {
		p.Department = firstMeta(j.Metadata, "department", "department (job board)")
	}
	p.Team = firstMeta(j.Metadata, "team")
	if p.Team == "" {
		p.Team = firstMeta(j.Metadata, "job family", "org (job board)")
	}
	p.Employment = greenhouseEmployment(j.Metadata)
	if places, mode := j.postingPlaces(); len(places) > 0 {
		p.Workplace = mode
		remote := mode == "remote"
		for _, place := range places {
			p.Locations = append(p.Locations, platform.Location{Text: place, Remote: &remote})
		}
	} else if j.Location.Name != "" {
		p.Locations = append(p.Locations, platform.Location{Text: j.Location.Name})
	}
	for _, o := range j.Offices {
		text := o.Name
		if o.Location != "" {
			text = o.Location
		}
		if text != "" {
			p.Locations = append(p.Locations, platform.Location{Text: text, City: o.Name})
		}
	}
	j.ApplyDates(&p)
	return p
}

// Some boards put only work modes in location.name and list places separately.
func (j ghJob) postingPlaces() ([]string, string) {
	mode := "onsite"
	for _, part := range strings.Split(j.Location.Name, ";") {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "remote", "distributed":
			mode = "remote"
		case "hybrid":
			if mode != "remote" {
				mode = "hybrid"
			}
		case "in-office":
		default:
			return nil, ""
		}
	}
	for _, m := range j.Metadata {
		if !strings.EqualFold(strings.TrimSpace(m.Name), "Job Posting Location") {
			continue
		}
		var places []string
		if json.Unmarshal(m.Value, &places) != nil {
			return nil, ""
		}
		for i, place := range places {
			places[i] = strings.TrimSpace(place)
			if places[i] == "" {
				return nil, ""
			}
		}
		return places, mode
	}
	return nil, ""
}

func greenhouseEmployment(metas []ghMeta) string {
	vals := map[string]string{}
	for _, m := range metas {
		name := strings.ToLower(strings.TrimSpace(m.Name))
		val := metaString(m.Value)
		if name == "" || val == "" {
			continue
		}
		vals[name] = val
	}
	for _, key := range []string{"worker sub-type", "worker subtype", "employee type"} {
		if v := vals[key]; strings.Contains(strings.ToLower(v), "intern") && !strings.Contains(strings.ToLower(v), "international") {
			return v
		}
	}
	for _, key := range []string{"time type", "employment type", "employee type", "job type", "commitment", "position type", "worker sub-type", "worker subtype"} {
		if v := vals[key]; v != "" {
			return v
		}
	}
	return ""
}

func firstMeta(metas []ghMeta, names ...string) string {
	vals := metaValues(metas, names...)
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}

func metaValues(metas []ghMeta, names ...string) []string {
	want := map[string]struct{}{}
	for _, n := range names {
		want[n] = struct{}{}
	}
	var out []string
	seen := map[string]struct{}{}
	for _, m := range metas {
		if _, ok := want[strings.ToLower(strings.TrimSpace(m.Name))]; !ok {
			continue
		}
		val := metaString(m.Value)
		if val == "" {
			continue
		}
		if _, ok := seen[val]; ok {
			continue
		}
		seen[val] = struct{}{}
		out = append(out, val)
	}
	return out
}

func metaString(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return ""
	}
	return strings.TrimSpace(s)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
