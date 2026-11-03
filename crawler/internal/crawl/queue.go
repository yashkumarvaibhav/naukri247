package crawl

import (
	"context"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/store"
)

// classifyEnqueuer is implemented by the jobs store. Test fakes can omit it.
type classifyEnqueuer interface {
	EnqueueClassify(ctx context.Context, in store.ClassifyBatch) error
}

// classifyResolver is implemented by the jobs store. A hit is applied before
// the posting is written, so a warm crawl does not store rule labels and then
// overwrite them.
type classifyResolver interface {
	CachedClassify(ctx context.Context, model, title, department, plain string) (filter.Answer, bool, error)
}

func toQueueItem(p platform.Posting, place filter.Place, d filter.Decision, plain string, hasPlain, rescue bool) store.ClassifyItem {
	req, resp := filter.SectionText(plain)
	item := store.ClassifyItem{
		SourceJobID:      p.SourceJobID,
		Title:            p.Title,
		Department:       platform.JoinFields(p.Department, p.Team),
		Plain:            plain,
		Requirements:     req,
		Responsibilities: resp,
		Purpose:          filter.Route(d),
		RulesKeep:        d.Keep,
		RulesDomains:     append([]string(nil), d.Domains...),
		RulesSubdomains:  append([]string(nil), d.Subdomains...),
		RulesUnsure:      d.Unsure,
		RulesStage:       d.Stage,
		RulesReason:      d.DropReason,
	}
	if rescue {
		row := toStore(p, place, d, hasPlain)
		item.Rescue = &row
	}
	return item
}
