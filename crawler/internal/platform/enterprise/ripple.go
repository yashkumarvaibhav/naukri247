package enterprise

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/htmltext"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

var jobNumber = regexp.MustCompile(`^[0-9]+$`)

type rippleJob struct {
	platform.PublicationAliases
	JobSeq, JobCode, JobMinExp, JobMaxExp                                           platform.FlexID
	JobTitle, Locations, JobLocation, JobReqExp, JobPostingDate, JobSkills, JobDesc string
}

func (j rippleJob) fields(p *platform.Posting) {
	if j.JobTitle != "" {
		p.Title = strings.TrimSpace(j.JobTitle)
	}
	if j.JobCode != "" {
		p.RequisitionID = string(j.JobCode)
	}
	for _, raw := range []string{j.Locations, j.JobLocation} {
		// RippleHire also separates independent towns with commas. Keep
		// IN with its town, subdivision and postal evidence before splitting.
		parts := strings.Split(raw, ",")
		for i := 0; i < len(parts); i++ {
			start := i
			if i+2 < len(parts) && filter.IndiaRegionCode(parts[i+1]) && strings.EqualFold(strings.TrimSpace(parts[i+2]), "IN") {
				i++
			}
			if i+1 < len(parts) && strings.EqualFold(strings.TrimSpace(parts[i+1]), "IN") {
				i++
			}
			if strings.EqualFold(strings.TrimSpace(parts[i]), "IN") {
				if i+1 < len(parts) && (usCountry(parts[i+1]) || filter.IndiaRegionCode(parts[i+1])) {
					i++
				}
				if i+1 < len(parts) && jobNumber.MatchString(strings.TrimSpace(parts[i+1])) {
					i++
				}
			}
			modernPlaces(p, strings.Join(parts[start:i+1], ","))
		}
	}
	j.ApplyDates(p)
	p.OfferParsedDate("ripplehire.jobPostingDate", j.JobPostingDate, date(j.JobPostingDate))
	exp := strings.TrimSpace(j.JobReqExp)
	if exp == "" {
		switch {
		case j.JobMinExp != "" && j.JobMaxExp != "":
			exp = string(j.JobMinExp) + " - " + string(j.JobMaxExp) + " Years"
		case j.JobMinExp != "" && j.JobMinExp != "0":
			exp = string(j.JobMinExp) + "+ Years"
		case j.JobMaxExp != "" && j.JobMaxExp != "0":
			exp = "Up to " + string(j.JobMaxExp) + " Years"
		}
	}
	if exp != "" && !strings.EqualFold(strings.ReplaceAll(exp, " ", ""), "0-0Years") {
		p.Experience = exp
	}
}

func ripplePage(b platform.Board, data []byte) (page, error) {
	var result struct {
		TotalJobCount *int
		JobVoList     []rippleJob
		ErrorStatus   string
	}
	if json.Unmarshal(data, &result) != nil || result.TotalJobCount == nil || *result.TotalJobCount < 0 || result.JobVoList == nil || result.ErrorStatus != "" && !strings.EqualFold(result.ErrorStatus, "success") {
		return page{}, errInvalid
	}
	out := page{total: *result.TotalJobCount}
	for _, j := range result.JobVoList {
		id := string(j.JobSeq)
		if !jobNumber.MatchString(id) || strings.TrimSpace(j.JobTitle) == "" {
			return page{}, errInvalid
		}
		p := platform.Posting{SourceJobID: id, SharedApply: true, ApplyURL: "https://" + b.Token + "/candidate/?token=" + b.Site + "&source=CAREERSITE#detail/job/" + id}
		j.fields(&p)
		sign(&p, j.JobSkills)
		out.rows = append(out.rows, p)
	}
	return out, nil
}

type rippleQuery struct {
	Page     int    `json:"page"`
	Search   string `json:"search"`
	Token    string `json:"token"`
	Source   string `json:"source"`
	PageSize int    `json:"pagesize"`
}

func rippleList(b platform.Board, read request, size int) (platform.Result, error) {
	fetch := func(n int) (page, error) {
		params, err := json.Marshal(rippleQuery{n, "*:*", b.Site, "CAREERSITE", size})
		if err != nil {
			return page{}, err
		}
		form := url.Values{"careerSiteUrlParams": {string(params)}, "lang": {"en"}}
		data, err := read("https://"+b.Token+"/candidate/candidatejobsearch", []byte(form.Encode()))
		if err != nil {
			return page{}, err
		}
		return ripplePage(b, data)
	}
	first, err := fetch(0)
	if err != nil {
		return platform.Result{}, err
	}
	width := max(1, len(first.rows))
	if len(first.rows) == 0 && first.total > 0 {
		return platform.Result{}, errInvalid
	}
	initial := true
	return pages(width, b.PageCap, func(offset int) (page, error) {
		if initial {
			initial = false
			return first, nil
		}
		return fetch(offset / width)
	})
}

func rippleDetail(b platform.Board, p *platform.Posting, read request) error {
	if !jobNumber.MatchString(p.SourceJobID) {
		return errInvalid
	}
	data, err := read("https://"+b.Token+"/candidate/candidatejobdetail?token="+b.Site+"&jobSeq="+p.SourceJobID+"&source=CAREERSITE&lang=en", nil)
	if err != nil {
		return err
	}
	// Never decode company settings or propagate an unmarshal error containing response data.
	var result struct{ JobVO rippleJob }
	if json.Unmarshal(data, &result) != nil || string(result.JobVO.JobSeq) != p.SourceJobID {
		return errInvalid
	}
	j := result.JobVO
	if htmltext.ToText(j.JobDesc) == "" {
		return errInvalid
	}
	j.fields(p)
	p.DescriptionHTML = j.JobDesc
	if j.JobSkills != "" {
		p.DescriptionHTML += "<br>" + j.JobSkills
	}
	p.DescriptionPlain = htmltext.ToText(p.DescriptionHTML)
	p.NeedsDetail = false
	return nil
}
