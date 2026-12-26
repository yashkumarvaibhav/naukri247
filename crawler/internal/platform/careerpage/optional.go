package careerpage

import (
	"bytes"
	"context"
	"errors"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

// The card is already a usable inline job. Probe a copy so unproved
// content, dates and locations never replace the original listing.
func (s Source) optionalDetail(inline *platform.Posting, card jobCard, get loader, attempts *int) error {
	candidate := *inline
	candidate.ApplyURL, candidate.SharedApply, candidate.DescriptionPlain = card.link, false, ""
	candidate.ListSignature = digest("optional", card.link, inline.SourceJobID, visible(card.root), inline.DescriptionPlain)
	formSig := digest("inline", candidate.ListSignature)
	if s.Known != nil {
		form := *inline
		form.ListSignature = formSig
		if s.Known(&form) {
			inline.ListSignature = formSig
			return nil
		}
		if s.Known(&candidate) {
			candidate.NeedsDetail = true
			*inline = candidate
			return nil
		}
	}
	retain := func() {
		if s.Retain != nil && s.Retain(inline) {
			inline.NeedsDetail = true
		}
	}
	if !s.reserve(attempts) {
		retain()
		return nil
	}
	body, err := get(card.link)
	if err != nil {
		if stopOptional(err) {
			return err
		}
		retain()
		return nil
	}
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		retain()
		return nil
	}
	// A form's prompts ("requirements", "experience", etc.) cannot
	// establish duties. A job may have a genuine description above it.
	var forms []*html.Node
	walk(root, func(n *html.Node) bool {
		if n.Type == html.ElementNode && n.Data == "form" {
			forms = append(forms, n)
			return false
		}
		return true
	})
	for _, form := range forms {
		form.Parent.RemoveChild(form)
	}
	candidate.CareerDates(card.root)
	if proveDocument(&candidate, root, string(body), true, true) {
		*inline = candidate
		return nil
	}
	// Only remember positive evidence of a non-detail response. A missing,
	// mismatched or temporarily unavailable detail should be retried.
	if !actionDuties(visible(root)) && (len(forms) > 0 || strings.EqualFold(detailTitleInfo(root, inline.Title).title, inline.Title)) {
		inline.ListSignature = formSig
	} else {
		retain()
	}
	return nil
}

func stopOptional(err error) bool {
	var status *httpclient.StatusError
	var challenge *httpclient.ChallengeError
	var cooldown *httpclient.FamilyCooldownError
	return errors.Is(err, context.Canceled) || errors.Is(err, httpclient.ErrRobotsDisallowed) ||
		errors.Is(err, httpclient.ErrRobotsUnavailable) || errors.Is(err, httpclient.ErrForbidden) ||
		errors.Is(err, httpclient.ErrRetryAfterTooLong) || errors.Is(err, httpclient.ErrRetriesExhausted) ||
		errors.As(err, &challenge) || errors.As(err, &cooldown) ||
		errors.As(err, &status) && (status.Status == 403 || status.Status == 429)
}

// An empty section heading above an application form is not a description.
func actionDuties(text string) bool {
	match := duties.FindStringIndex(text)
	if match == nil {
		return false
	}
	tail := strings.Trim(clean(text[match[1]:]), " :.-–—")
	return tail != "" && !applyButton.MatchString(tail)
}
