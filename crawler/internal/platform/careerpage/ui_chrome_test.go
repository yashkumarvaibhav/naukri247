package careerpage

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"github.com/yashkumarvaibhav/naukri247/crawler/internal/platform"
)

func TestApplicationRoutesAndVisitorQuestions(t *testing.T) {
	const inlineFirst = `<h3>Backend Developer</h3><p>Location: Pune</p><p>Posted on: 2024-03-04</p><p>Responsibilities: Build order APIs in Go.</p><button>Apply</button>`
	const linkedSecond = `<article><h3>Frontend Developer</h3><p>Location: Delhi</p><a href="/job?id=61">View details</a></article>`
	const detailSecond = `<main><h1>Frontend Developer</h1><p>Location: Delhi</p><p>Posted on: 2024-03-05</p><h2>Responsibilities</h2><p>Build web interfaces in TypeScript.</p><a href="/apply">Apply now</a></main>`
	const question = `How do I integrate Product X with our ERP system and configure financial modules?`
	details := map[string]string{cardHost + "/job?id=61": detailSecond}

	cleanPage := parse(t, "page", inlineFirst+linkedSecond, details)
	if len(cleanPage.Postings) != 2 || cleanPage.Truncated {
		t.Fatalf("clean page control: %+v", cleanPage)
	}
	// A page-wide apply form still supplies the apply route.
	formList := `<h3>Backend Developer</h3><p>Location: Pune</p><p>Responsibilities: Build order APIs in Go.</p><form class="apply-form"><p>Have a question? Upload your CV.</p><input type="file" name="cv"><button>Submit application</button></form>`
	formRes := parse(t, "page", formList, nil)
	if formRes.Truncated || len(formRes.Postings) != 1 {
		t.Errorf("apply form lost action: %+v", formRes)
	}

	// A links detail with an untagged file-upload form still proves apply.
	linksForm := parse(t, "links", `<a href="/job?id=61">Frontend Developer</a>`, map[string]string{
		cardHost + "/job?id=61": `<h1>Frontend Developer</h1><p>Location: Delhi</p><p>Responsibilities: Build web interfaces.</p><form><label>Enter your question</label><input type="file" name="cv"></form>`,
	})
	if linksForm.Truncated || len(linksForm.Postings) != 1 {
		t.Errorf("links file form lost action: %+v", linksForm)
	}

	// A standalone question to the visitor cannot prove duties on an optional or required detail.
	qDetail := `<h1>Consultant</h1><p>Location: Pune</p><p>` + question + `</p><button>Apply</button>`
	card := actionCard("Consultant", "/job?id=62", "View details")
	qRes := parse(t, "page", card, map[string]string{cardHost + "/job?id=62": qDetail})
	if qRes.Truncated || len(qRes.Postings) != 1 || !qRes.Postings[0].SharedApply || strings.Contains(qRes.Postings[0].DescriptionPlain, "integrate Product X") {
		t.Errorf("question proved optional detail: %+v", qRes)
	}
	_, err := Read(board("links"), func(u string) ([]byte, error) {
		if u == base {
			return []byte(`<a href="/job?id=62">Consultant</a>`), nil
		}
		return []byte(qDetail), nil
	})
	if !errors.Is(err, platform.ErrInvalidPortal) {
		t.Errorf("question proved sole required link detail: err=%v", err)
	}
	qLinks := parse(t, "links", `<a href="/job?id=61">Frontend Developer</a><a href="/job?id=62">Consultant</a>`, map[string]string{
		cardHost + "/job?id=61": detailSecond,
		cardHost + "/job?id=62": qDetail,
	})
	if !qLinks.Truncated || len(qLinks.Postings) != 1 || qLinks.Postings[0].Title != "Frontend Developer" {
		t.Errorf("question proved required link detail: %+v", qLinks)
	}

	// A real job that builds a chat assistant stays completely intact.
	const assistantWork = `Build a chat assistant for support teams using LLMs and REST APIs. Design suggested questions, search box ranking, web forms, and cookie consent handling for enterprise clients.`
	const assistantJob = `<article><h1>Software Engineer</h1><p>Location: Pune</p><h2>Responsibilities</h2><p>` + assistantWork + `</p><button>Apply</button></article>`
	real := parse(t, "page", assistantJob, nil)
	if real.Truncated || len(real.Postings) != 1 || !strings.Contains(real.Postings[0].DescriptionPlain, assistantWork) {
		t.Fatalf("lost chat assistant job description: %+v", real)
	}
	d := filter.ClassifyWithBoilerplate(real.Postings[0].Title, "", real.Postings[0].DescriptionPlain, nil)
	if !d.Keep || d.Unsure {
		t.Errorf("chat assistant job misclassified: %+v", d)
	}
}

func TestBrandAssistantPanel(t *testing.T) {
	const inlineFirst = `<h3>Backend Developer</h3><p>Location: Pune</p><p>Posted on: 2024-03-04</p><p>Responsibilities: Build order APIs in Go.</p><button>Apply</button>`
	const linkedSecond = `<article><h3>Frontend Developer</h3><p>Location: Delhi</p><a href="/job?id=61">View details</a></article>`
	const detailSecond = `<main><h1>Frontend Developer</h1><p>Location: Delhi</p><p>Posted on: 2024-03-05</p><h2>Responsibilities</h2><p>Build web interfaces in TypeScript.</p><a href="/apply">Apply now</a></main>`
	details := map[string]string{cardHost + "/job?id=61": detailSecond}

	cleanPage := parse(t, "page", inlineFirst+linkedSecond, details)
	if len(cleanPage.Postings) != 2 || cleanPage.Truncated {
		t.Fatalf("clean page control: %+v", cleanPage)
	}
	listLinks := `<a href="/job?id=61">Frontend Developer</a>`
	cleanLinks := parse(t, "links", listLinks, details)

	if cleanLinks.Truncated || len(cleanLinks.Postings) != 1 {
		t.Fatal(cleanLinks)
	}

	// A real application form (including a div-based one) with a text box and
	// questions stays intact and keeps supplying the application route.
	const applyDivJob = `<article><h1>Data Engineer</h1><p>Location: Pune</p><h2>Responsibilities</h2><p>Build SQL pipelines.</p><div class="application-step"><h3>Ready to apply?</h3><textarea name="notes" placeholder="Tell us about your work"></textarea><input type="file" name="resume"><button>Do you have work authorization?</button><button>Are you open to hybrid?</button><button>Submit application</button></div></article>`
	appRes := parse(t, "page", applyDivJob, nil)
	if appRes.Truncated || len(appRes.Postings) != 1 || !strings.Contains(appRes.Postings[0].DescriptionPlain, "Build SQL pipelines") || !strings.Contains(appRes.Postings[0].DescriptionPlain, "Submit application") {
		t.Errorf("real div application form removed: %+v", appRes)
	}

	const applyFormJob = `<h3>Data Engineer</h3><p>Location: Pune</p><p>Responsibilities: Build SQL pipelines.</p><form class="apply-form"><h3>Ready to apply?</h3><textarea name="cover"></textarea><input type="file" name="cv"><button>Do you need sponsorship?</button><button>Can you relocate?</button><button type="submit">Apply now</button></form>`
	formRes := parse(t, "page", applyFormJob, nil)
	if formRes.Truncated || len(formRes.Postings) != 1 || !strings.Contains(formRes.Postings[0].DescriptionPlain, "Build SQL pipelines") {
		t.Errorf("real apply form lost job: %+v", formRes)
	}

	// Duties shown in an accordion whose headings are questions stay intact,
	// even when a text box shares the enclosing section.
	const accordionJob = `<section><input type="text" placeholder="Filter roles"><article><h1>Backend Developer</h1><p>Location: Pune</p><div class="accordion"><div class="accordion-item"><h3><button aria-expanded="false" aria-controls="p1">What will you build?</button></h3><div id="p1"><p>Build reliable Go microservices and PostgreSQL schemas across regions.</p></div></div><div class="accordion-item"><h3><button aria-expanded="false" aria-controls="p2">What skills do you need?</button></h3><div id="p2"><p>Hands-on Go, SQL, Docker, and Kubernetes experience.</p></div></div><div class="accordion-item"><h3><button aria-expanded="false" aria-controls="p3">How does our team work?</button></h3><div id="p3"><p>Ship weekly with code reviews and automated testing.</p></div></div></div><button>Apply</button></article></section>`
	accRes := parse(t, "page", accordionJob, nil)
	if accRes.Truncated || len(accRes.Postings) != 1 {
		t.Fatalf("accordion job lost: %+v", accRes)
	}
	desc := accRes.Postings[0].DescriptionPlain
	for _, want := range []string{"Build reliable Go microservices", "Docker, and Kubernetes", "automated testing"} {
		if !strings.Contains(desc, want) {
			t.Errorf("accordion duties lost %q: %q", want, desc)
		}
	}
}

func TestQuoteFirstAndGroupedStories(t *testing.T) {
	const realInline = `<h3>Data Engineer</h3><p>Location: Mumbai</p><p>Posted on: 2024-04-02</p><p>Responsibilities: Build batch pipelines.</p><button>Apply</button>`
	const realLinked = `<article><h3>Platform Engineer</h3><p>Location: Kochi</p><a href="/job?id=71">View details</a></article>`
	const realDetail = `<main><h1>Platform Engineer</h1><p>Location: Kochi</p><p>Posted on: 2024-04-03</p><h2>Responsibilities</h2><p>Operate Kubernetes clusters.</p><a href="/apply">Apply now</a></main>`
	details := map[string]string{cardHost + "/job?id=71": realDetail}

	want := parse(t, "page", realInline+realLinked, details)
	if len(want.Postings) != 2 || want.Truncated {
		t.Fatalf("control: %+v", want)
	}

	const storyQuote1 = `<blockquote>I began as a junior analyst and grew into a backend lead over five years.</blockquote><p>Asha Rao</p><h3>Backend Developer</h3><p>Location: Pune</p><p>Posted on: 2021-01-10</p>`
	const storyQuote2 = `<blockquote>I started out in support and moved into QA engineering.</blockquote><p>Rohan Verma</p><h3>QA Engineer</h3><p>Location: Delhi</p>`
	const storyFigure = `<figure><blockquote>I came in as a trainee and now lead the mobile team.</blockquote><figcaption>Meera Nair · Mobile Developer</figcaption></figure>`
	const storyParagraphs = `<p>My career started in operations and I've spent four years here building cloud tools.</p><p>Dev Patel</p><p>Cloud Engineer</p>`

	for name, body := range map[string]string{
		"began as before name":       storyQuote1 + realInline + realLinked,
		"started out after real":     realInline + realLinked + storyQuote2,
		"figure quote before name":   realInline + storyFigure + realLinked,
		"paragraph quote group":      realInline + `<div>` + storyParagraphs + storyQuote2 + `</div>` + realLinked,
		"two before real":            `<div>` + storyQuote1 + storyQuote2 + `</div>` + realInline + realLinked,
		"two after real":             realInline + realLinked + `<div>` + storyQuote1 + storyQuote2 + `</div>`,
		"two split around real flat": `<section>` + storyQuote1 + realInline + realLinked + storyQuote2 + `</section>`,
		"two split wrapped no label": `<section><article>` + storyQuote1 + `</article>` + realInline + realLinked + `<article>` + storyQuote2 + `</article></section>`,
		"two inside one group div":   `<section><div>` + storyQuote1 + storyQuote2 + `</div>` + realInline + realLinked + `</section>`,
		"with story action":          realInline + storyQuote1 + `<a href="/journal/asha">Read her story</a>` + realLinked,
		"beginning as phrase":        realInline + `<article><blockquote>Beginning as an intern, I progressed to lead architect.</blockquote><p>Kabir</p><h3>Lead Architect</h3><p>Pune</p></article>` + realLinked,
		"grew from phrase":           realInline + `<article><p>I grew from a graduate trainee into a senior developer.</p><h3>Senior Developer</h3><p>Noida</p></article>` + realLinked,
	} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			got, err := Read(board("page"), func(u string) ([]byte, error) {
				if u == base {
					return []byte(body), nil
				}
				calls++
				return []byte(details[u]), nil
			})
			if err != nil || got.Truncated || calls != 1 || !reflect.DeepEqual(got.Postings, want.Postings) {
				t.Errorf("err=%v truncated=%v calls=%d got=%+v want=%+v", err, got.Truncated, calls, got.Postings, want.Postings)
			}
		})
	}

	// A story count must not mask a truly incomplete list.
	if r := parse(t, "page", `<p>3 openings</p>`+storyQuote1+storyQuote2+realInline+realLinked, details); !r.Truncated || len(r.Postings) != 2 {
		t.Errorf("incomplete list lost truncated flag: %+v", r)
	}
	if r := parse(t, "page", storyQuote1+realInline+realLinked+`<button>Load more</button>`, details); !r.Truncated || len(r.Postings) != 2 {
		t.Errorf("load more list lost truncated flag: %+v", r)
	}
	if _, err := Read(board("page"), func(string) ([]byte, error) { return []byte(`<div>` + storyQuote1 + storyQuote2 + `</div>`), nil }); err == nil {
		t.Error("stories alone certified a complete list")
	}

	// A quote inside a real opening must not steal the opening's heading or text.
	const realWithQuote = `<article><blockquote>I began as a trainee and grew into a senior role here.</blockquote><h3>Data Engineer</h3><p>Location: Mumbai</p><p>Responsibilities: Build batch pipelines.</p><button>Apply</button></article>`
	kept := parse(t, "page", realWithQuote, nil)
	if kept.Truncated || len(kept.Postings) != 1 || kept.Postings[0].Title != "Data Engineer" || !strings.Contains(kept.Postings[0].DescriptionPlain, "batch pipelines") {
		t.Errorf("lost real opening after quote: %+v", kept)
	}
}
