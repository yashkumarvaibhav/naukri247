package careerpage

import (
	"context"
	"errors"
	"net"
	"strings"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/httpclient"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"golang.org/x/net/html"
)

// Keep the listing intact until all responses are known. A generic page
// sometimes displays the same vacancy at every URL, including its own.
func (s Source) enrichCards(ctx context.Context, out *platform.Result, cards []jobCard, list *html.Node, get loader) error {
	rows := out.Postings
	type proof struct {
		row         int
		detail      platform.Posting
		fingerprint string
	}
	var proved []proof
	owners := map[string]string{}
	listFingerprint := responseFingerprint(list)
	if s.Budget == nil {
		s.Budget = new(DetailBudget)
	}
	attempts := 0
	var uses map[string]int
	for _, i := range s.requestOrder(rows, cards) {
		card := cards[i]
		if err := ctx.Err(); err != nil {
			return err
		}
		if card.link == "" {
			continue
		}
		inline := &rows[i]
		candidate := *inline
		candidate.ApplyURL, candidate.SharedApply, candidate.DescriptionPlain = card.link, false, ""
		// Older decisions can include a location exclusion based on a
		// label fragment. Re-prove them within the usual employer budget.
		kind := "card-v2"
		if card.optional {
			kind = "optional-v2"
		}
		if card.linkOnly {
			kind = "link-only-v1"
		}
		candidate.ListSignature = decisionSignature(kind, card.link, inline.SourceJobID, visible(card.root), inline.DescriptionPlain)
		fallback := *inline
		fallback.ListSignature = digest("inline", candidate.ListSignature)
		if s.Known != nil {
			if s.Known(&fallback) {
				inline.ListSignature = fallback.ListSignature
				continue
			}
			if s.Known(&candidate) {
				candidate.NeedsDetail = true
				*inline = candidate
				continue
			}
		}
		body, err := s.readCard(ctx, out, &candidate, inline.ApplyURL, get, &attempts)
		if boardErr := ctx.Err(); boardErr != nil {
			return boardErr
		}
		if err != nil {
			var redirect *cardRedirect
			unavailable := !errors.As(err, &redirect) && (!errors.Is(err, errDeferred) || out.DetailStop != nil)
			// A temporary transport failure supplies no detail fields.
			// Require independent list evidence before exposing the address.
			address := card.whole
			if !address && candidate.ApplyURL == card.link && (serverError(err) || requestTimedOut(err)) {
				if uses == nil {
					uses = addressUses(list, inline.ApplyURL)
				}
				address = exactAddress(card, *inline, uses)
			}
			s.retainCard(inline, card, unavailable && address)
			continue
		}
		root, err := parseCareerHTML(body)
		if err != nil {
			s.retainCard(inline, card, false)
			continue
		}
		removeForms(root)
		fingerprint := responseFingerprint(root)
		title := cardTitleKey(inline.Title)
		if previous, ok := owners[fingerprint]; ok && previous != title {
			owners[fingerprint] = ""
		} else {
			owners[fingerprint] = title
		}
		// A completed negative probe can reuse the list. A transport failure
		// or a deferred read has no such proof and remains retryable.
		inline.ListSignature = fallback.ListSignature
		candidate.CareerDates(card.root)
		if fingerprint != listFingerprint && proveDocument(&candidate, root, string(body), true, true) {
			if len(inline.DescriptionPlain) > len(candidate.DescriptionPlain) && actionDuties(inline.DescriptionPlain) {
				candidate.DescriptionPlain = inline.DescriptionPlain
			}
			if card.linkOnly {
				link, sig := candidate.ApplyURL, candidate.ListSignature
				candidate = *inline
				candidate.ApplyURL, candidate.SharedApply, candidate.ListSignature = link, false, sig
			}
			proved = append(proved, proof{i, candidate, fingerprint})
		}
	}
	for _, p := range proved {
		if owners[p.fingerprint] != "" {
			rows[p.row] = p.detail
		}
	}
	return nil
}

func (s Source) retainCard(inline *platform.Posting, card jobCard, useAddress bool) {
	if s.Retain != nil {
		old := *inline
		if s.Retain(&old) && cardURLKey(old.ApplyURL) == cardURLKey(card.link) {
			old.NeedsDetail = true
			*inline = old
			return
		}
	}
	if useAddress {
		inline.ApplyURL, inline.SharedApply = card.link, false
	}
}

// A form's prompts cannot establish duties. A job may have a genuine
// description above it.
func removeForms(root *html.Node) {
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
}

func requestTimedOut(err error) bool {
	var timeout net.Error
	return errors.Is(err, context.DeadlineExceeded) || errors.As(err, &timeout) && timeout.Timeout()
}

func stopOptional(err error) bool {
	var status *httpclient.StatusError
	var challenge *httpclient.ChallengeError
	var cooldown *httpclient.FamilyCooldownError
	return errors.Is(err, httpclient.ErrRobotsDisallowed) ||
		errors.Is(err, httpclient.ErrRobotsUnavailable) || errors.Is(err, httpclient.ErrForbidden) ||
		errors.Is(err, httpclient.ErrRetryAfterTooLong) || errors.Is(err, httpclient.ErrRetriesExhausted) ||
		errors.As(err, &challenge) || errors.As(err, &cooldown) ||
		errors.As(err, &status) && (status.Status == 403 || status.Status == 429)
}

// An empty section heading above an application form is not a description.
func actionDuties(text string) bool {
	text = dutyText(text)
	match := duties.FindStringIndex(text)
	if match == nil {
		return false
	}
	return dutyContent(text[match[1]:])
}

func dutyContent(text string) bool {
	tail := strings.Trim(clean(text), " :.-–—")
	return tail != "" && !applyButton.MatchString(tail)
}
