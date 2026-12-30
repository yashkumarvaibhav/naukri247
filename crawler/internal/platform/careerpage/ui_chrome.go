package careerpage

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/yashkumarvaibhav/naukri247/crawler/internal/filter"
	"golang.org/x/net/html"
)

var (
	uiAttrPattern = regexp.MustCompile(`(?i)\b(?:chatbot|livechat|webchat|intercom (?:container|launcher|frame|messenger|app|widget|bubble)|drift (?:widget|frame|conductor|chat)|z e widget|zendesk (?:widget|chat|launcher)|freshchat (?:widget|frame|container)|tidio chat|crisp client|tawk (?:widget|chat|bubble|min)|hubspot messages|olivia (?:chat|widget)|paradox chat|chat (?:bot|widget|box|window|bubble|launcher|panel|drawer|popup|overlay|assistant|agent|messenger|support|messages?|prompts?|suggestions?|greeting|input|bar|frame|container|modal|dialog|ui|fab|toggle)|(?:site|virtual|career|job|hr|recruiting|talent|help|support|chat|web) assistant|(?:ai|digital) assistant (?:widget|panel|box|window|bubble|launcher|drawer|popup|overlay|chat|ui|bar|container|modal|dialog|button|toggle|fab|prompts?)|assistant (?:widget|panel|box|window|bubble|launcher|drawer|popup|overlay|chat|ui|bar|container|modal|dialog|button|toggle|fab|prompts?|suggestions?|greeting|messages?|input|frame)|ask (?:ai|assistant|bot|chatbot|olivia|copilot)|copilot (?:widget|panel|box|window|bubble|launcher|drawer|popup|overlay|chat)|(?:suggested|recommended|starter|quick|sample|popular|example|follow up|prompt) (?:questions?|prompts?|queries|replies)|prompt (?:suggestions?|chips?|list|cards?|buttons?)|question (?:suggestions?|chips?|pills?|prompts?)|(?:job )?search (?:box|bar|form|widget|input|field|panel|control|controls|overlay|modal|drawer|toggle|toolbar|prompt)|searchbox|searchbar|cookies?|consent (?:banner|notice|bar|popup|modal|dialog|box|manager|preferences|settings|overlay|sdk|wall|prompt|toast|panel|wrapper|container)|(?:gdpr|ccpa|privacy) (?:banner|notice|bar|popup|modal|dialog|consent|preferences|settings|choices|toast)|onetrust|cookiebot|cookieyes|cookielaw|didomi|usercentrics|quantcast choice|osano|iubenda|termly|trustarc|klaro|complianz|privacy choices)\b`)

	uiWidgetHeading = regexp.MustCompile(`(?i)^(?:(?:suggested|recommended|starter|quick|sample|popular|example|try these) (?:questions?|prompts?)|(?:ask|chat with|talk to) (?:our|the|me|a) (?:(?:ai|virtual|site|career|job|hr|recruiting|digital|smart|help|support) )?(?:assistant|bot|chatbot|copilot)|(?:site|virtual|career|job|hr|recruiting|chat) (?:assistant|chatbot|bot)|ask (?:a question|anything) about (?:this (?:job|role|position)|our (?:jobs?|careers?|openings?|company))|how can (?:i|we) help(?: you)?\??|cookie(?:s| notice| banner| policy| consent| preferences| settings)|manage cookie(?:s| preferences| consent)|your privacy choices)[:!]?$`)
	uiSearchHeading = regexp.MustCompile(`(?i)^(?:search (?:for )?(?:jobs?|openings?|positions?|roles?|careers?)|find (?:a |your )?(?:job|role|position|openings?)|job search)[:!]?$`)
	uiNoticeLine    = regexp.MustCompile(`(?i)^(?:(?:we|this (?:site|website)|our (?:site|website)) uses? cookies?\b|by continuing to (?:browse|use) this (?:site|website),? you (?:agree|consent) to (?:our )?(?:use of )?cookies?\b|accept all cookies?\b|reject (?:all|non-essential) cookies?\b|manage (?:your )?cookie (?:preferences|settings)\b|(?:suggested|recommended|sample|quick|starter) (?:questions?|prompts?)\s*:|hi[,!]? i(?:['’]m| am) (?:the |your )?(?:(?:ai|virtual|site|career|job|hr|recruiting|chat) )?(?:assistant|bot|chatbot)\b|ask me anything about (?:jobs?|careers?|openings?|working here|our company)\b)`)

	nonApplyForm        = regexp.MustCompile(`(?i)\b(?:search|filter|chat|chatbot|assistant|newsletter|subscribe|subscription|cookie|cookies|consent|feedback|question|login|sign[- ]?in)\b`)
	questionHeading     = regexp.MustCompile(`(?i)^(?:what you['’]ll (?:actually )?(?:do|bring|need)|who you are|what we['’]re looking for)\s*\?$`)
	dutyQuestionHeading = regexp.MustCompile(`(?i)^(?:what (?:you['’]?ll|you will|will you) (?:actually )?(?:do|bring|need|build|work on|be doing)|what skills (?:do you|will you) need|how (?:does|do) (?:our|the) team work|who (?:can|should) apply|who (?:you are|are you)|why join(?: us)?|what we(?:['’]?re| are) looking for|what (?:do )?we offer|what['’]?s in it for you)\s*\?$`)
	accordionAttr       = regexp.MustCompile(`(?i)\baccordion\b`)
	applyFieldAttr      = regexp.MustCompile(`(?i)\b(?:resume|cv|cover letter|applicant|candidate|sponsorship|relocat\w*|notice period|expected salary|current ctc|linkedin|github|portfolio)\b`)
)

// Normalize camelCase, hyphens and underscores into spaces so markers such as
// cookieConsent, chatWidget and job-search-box match one pattern.
func normalizeAttr(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 8)
	var prev rune
	for _, r := range s {
		switch r {
		case '-', '_', '/', ':':
			b.WriteByte(' ')
			prev = ' '
			continue
		}
		if unicode.IsUpper(r) && (unicode.IsLower(prev) || unicode.IsDigit(prev)) {
			b.WriteByte(' ')
		}
		b.WriteRune(unicode.ToLower(r))
		prev = r
	}
	return b.String()
}

func isUIChrome(n *html.Node) bool {
	if n == nil || n.Type != html.ElementNode {
		return false
	}
	switch n.Data {
	case "html", "body", "main":
		return false
	case "search":
		return true
	}
	roleAttr := strings.ToLower(attr(n, "role"))
	if roleAttr == "search" || roleAttr == "searchbox" {
		return true
	}
	combined := normalizeAttr(strings.Join([]string{
		attr(n, "class"),
		attr(n, "id"),
		attr(n, "aria-label"),
		attr(n, "data-testid"),
		attr(n, "data-widget"),
		attr(n, "data-component"),
	}, " "))
	return uiAttrPattern.MatchString(combined)
}

func isNonApplyForm(n *html.Node) bool {
	attrs := normalizeAttr(strings.Join([]string{
		attr(n, "class"),
		attr(n, "id"),
		attr(n, "name"),
		attr(n, "action"),
		attr(n, "aria-label"),
	}, " "))
	return nonApplyForm.MatchString(attrs)
}

func formHasAction(form *html.Node) bool {
	found := false
	walk(form, func(v *html.Node) bool {
		if found || v == form {
			return !found
		}
		if v.Type != html.ElementNode {
			return true
		}
		if hasAction(v) {
			found = true
			return false
		}
		return true
	})
	return found
}

// Keep standalone duty headings ending in "?" (e.g. "What You'll Do?") while
// stripping visitor questions before checking duties or prose evidence.
func dutyText(text string) string {
	if !strings.ContainsRune(text, '?') {
		return text
	}
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		trimmed := clean(line)
		if questionHeading.MatchString(trimmed) {
			lines = append(lines, trimmed)
			continue
		}
		if kept := filter.StripQuestions(line); strings.TrimSpace(kept) != "" {
			lines = append(lines, kept)
		}
	}
	return strings.Join(lines, "\n")
}

type uiSignals struct {
	widget, search, vacancy, action, jobLink, hasRole bool
}

// Remove marked and unmarked site assistants, search boxes, suggested-question
// panels and cookie notices before card discovery, grouping and detail proof.
// Keep genuine job descriptions intact, including roles that build assistants.
func stripUI(root *html.Node) {
	byID := map[string]*html.Node{}
	for n := range root.Descendants() {
		if n.Type == html.ElementNode {
			if id := attr(n, "id"); id != "" {
				byID[id] = n
			}
		}
	}
	var labelled []*html.Node
	for n := range root.Descendants() {
		if n.Type != html.ElementNode || n.Data == "html" || n.Data == "body" || n.Data == "main" {
			continue
		}
		ref := attr(n, "aria-labelledby")
		if ref == "" {
			continue
		}
		var label strings.Builder
		for id := range strings.FieldsSeq(ref) {
			if target := byID[id]; target != nil {
				label.WriteString(visible(target))
				label.WriteByte(' ')
			}
		}
		text := clean(label.String())
		if uiWidgetHeading.MatchString(text) || uiSearchHeading.MatchString(text) || uiAttrPattern.MatchString(normalizeAttr(text)) {
			labelled = append(labelled, n)
		}
	}
	for _, n := range labelled {
		if n.Parent != nil {
			n.Parent.RemoveChild(n)
		}
	}
	stripUnmarkedUI(root)
	stripBrandAssistantPanels(root, false, false)
}

func stripUnmarkedUI(n *html.Node) uiSignals {
	var s uiSignals
	if n == nil || ignored(n) || n.Type == html.ElementNode && n.Data == "form" {
		return s
	}
	if n.Type == html.TextNode {
		line := clean(n.Data)
		s.vacancy = vacancyText.MatchString(line)
		return s
	}
	var flagged []*html.Node
	for child := n.FirstChild; child != nil; {
		next := child.NextSibling
		c := stripUnmarkedUI(child)
		if c.widget || c.search {
			flagged = append(flagged, child)
		}
		s.widget = s.widget || c.widget
		s.search = s.search || c.search
		s.vacancy = s.vacancy || c.vacancy
		s.action = s.action || c.action
		s.jobLink = s.jobLink || c.jobLink
		s.hasRole = s.hasRole || c.hasRole
		child = next
	}
	if n.Type != html.ElementNode || n.Parent == nil {
		return s
	}
	if n.Data == "html" || n.Data == "body" || n.Data == "main" {
		for _, child := range flagged {
			if child.Parent == n {
				n.RemoveChild(child)
			}
		}
		return uiSignals{}
	}
	label := visible(n)
	isLeaf := n.Data == "p" || n.Data == "li" || n.Data == "span" || n.Data == "button" || n.Data == "div"
	if isLeaf && !s.vacancy && !s.action && !s.jobLink && !s.hasRole {
		if uiNoticeLine.MatchString(label) && (n.Data != "div" || len(strings.Fields(label)) <= 30) {
			s.widget = true
		}
	}
	if isHeading(n) || n.Data == "p" || n.Data == "span" || n.Data == "strong" || n.Data == "b" || n.Data == "label" || n.Data == "summary" || n.Data == "legend" {
		if uiWidgetHeading.MatchString(label) {
			s.widget = true
		} else if uiSearchHeading.MatchString(label) {
			s.search = true
		} else if !strings.HasSuffix(label, "?") && role.MatchString(label) && parseTitle(label).title != "" {
			s.hasRole = true
		}
	}
	if n.Data == "button" || n.Data == "a" {
		if applyButton.MatchString(label) {
			s.action = true
		}
		if n.Data == "a" && attr(n, "href") != "" && (detailButton.MatchString(label) || pageDetailButton.MatchString(label) || !strings.HasSuffix(label, "?") && parseTitle(label).title != "") {
			s.jobLink = true
		}
	}
	// If this container holds genuine job evidence, drop only its unmarked
	// widget children; otherwise keep propagating to remove the whole widget.
	if (s.widget || s.search) && (s.vacancy || s.action || s.jobLink || s.hasRole) {
		for _, child := range flagged {
			if child.Parent == n {
				n.RemoveChild(child)
			}
		}
		s.widget, s.search = false, false
	}
	return s
}

func isTextBox(n *html.Node) bool {
	if n == nil || n.Type != html.ElementNode {
		return false
	}
	if n.Data == "textarea" || strings.EqualFold(attr(n, "contenteditable"), "true") {
		return true
	}
	roleAttr := strings.ToLower(attr(n, "role"))
	if roleAttr == "textbox" || roleAttr == "combobox" {
		return true
	}
	if n.Data != "input" {
		return false
	}
	switch strings.ToLower(attr(n, "type")) {
	case "", "text", "search":
		return true
	}
	return false
}

func isAccordionNode(n *html.Node) bool {
	if n == nil || n.Type != html.ElementNode {
		return false
	}
	if attr(n, "aria-expanded") != "" {
		return true
	}
	attrs := normalizeAttr(strings.Join([]string{
		attr(n, "class"),
		attr(n, "id"),
		attr(n, "data-testid"),
		attr(n, "data-component"),
	}, " "))
	return accordionAttr.MatchString(attrs)
}

func isApplyFormNode(n *html.Node) bool {
	if n == nil || n.Type != html.ElementNode {
		return false
	}
	if n.Data == "input" && strings.EqualFold(attr(n, "type"), "file") {
		return true
	}
	if n.Data == "form" && !isNonApplyForm(n) && (hasAction(n) || formHasAction(n)) {
		return true
	}
	containerAttrs := normalizeAttr(strings.Join([]string{
		attr(n, "class"),
		attr(n, "id"),
		attr(n, "name"),
		attr(n, "action"),
		attr(n, "aria-label"),
	}, " "))
	if applyForm.MatchString(containerAttrs) && !strings.Contains(containerAttrs, "search") && !strings.Contains(containerAttrs, "filter") {
		return true
	}
	if n.Data == "input" || n.Data == "textarea" || n.Data == "select" {
		fieldAttrs := normalizeAttr(strings.Join([]string{
			attr(n, "name"),
			attr(n, "id"),
			attr(n, "aria-label"),
		}, " "))
		return applyFieldAttr.MatchString(fieldAttrs)
	}
	return false
}

func insideHeading(n *html.Node) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Type == html.ElementNode && (isHeading(p) || p.Data == "summary") {
			return true
		}
	}
	return false
}

func hasNestedButton(n *html.Node) bool {
	for d := range n.Descendants() {
		if d != n && d.Type == html.ElementNode && (d.Data == "button" || strings.EqualFold(attr(d, "role"), "button")) {
			return true
		}
	}
	return false
}

type panelSignals struct {
	textBox         bool
	questionHeading bool
	questionButtons int
	apply           bool
	accordion       bool
	vacancy         bool
	jobLink         bool
	hasRole         bool
}

// Recognize brand-named site assistant panels by structure rather than keywords:
// outside any application form, containing a text box, a short question heading,
// and two or more question buttons (possibly with a hidden verification block).
func stripBrandAssistantPanels(n *html.Node, inApplyForm, inAccordion bool) panelSignals {
	var s panelSignals
	if n == nil || ignored(n) {
		return s
	}
	if n.Type == html.TextNode {
		s.vacancy = vacancyText.MatchString(clean(n.Data))
		return s
	}
	childInApply := inApplyForm || isApplyFormNode(n)
	childInAccordion := inAccordion || isAccordionNode(n)
	for child := n.FirstChild; child != nil; {
		next := child.NextSibling
		c := stripBrandAssistantPanels(child, childInApply, childInAccordion)
		s.textBox = s.textBox || c.textBox
		s.questionHeading = s.questionHeading || c.questionHeading
		s.questionButtons += c.questionButtons
		s.apply = s.apply || c.apply
		s.accordion = s.accordion || c.accordion
		s.vacancy = s.vacancy || c.vacancy
		s.jobLink = s.jobLink || c.jobLink
		s.hasRole = s.hasRole || c.hasRole
		child = next
	}
	if n.Type != html.ElementNode || n.Parent == nil || n.Data == "html" || n.Data == "body" || n.Data == "main" || inApplyForm {
		return s
	}
	if isTextBox(n) {
		s.textBox = true
	}
	if isApplyFormNode(n) {
		s.apply = true
	}
	if isAccordionNode(n) {
		s.accordion = true
	}
	label := clean(visible(n))
	if n.Data == "button" || strings.EqualFold(attr(n, "role"), "button") {
		trimmed := strings.TrimRight(label, " →›»↗")
		if !strings.HasSuffix(trimmed, "?") && apply.MatchString(label) {
			s.apply = true
		} else if !inAccordion && attr(n, "aria-expanded") == "" && !insideHeading(n) &&
			!applyButton.MatchString(label) && !detailButton.MatchString(label) && !pageDetailButton.MatchString(label) &&
			strings.HasSuffix(trimmed, "?") && !hasNestedButton(n) {
			if words := len(strings.Fields(trimmed)); words >= 2 && words <= 25 {
				s.questionButtons++
			}
		}
	}
	if n.Data == "a" && attr(n, "href") != "" {
		if !strings.HasSuffix(label, "?") && applyButton.MatchString(label) {
			s.apply = true
		}
		if !strings.HasSuffix(label, "?") && (detailButton.MatchString(label) || pageDetailButton.MatchString(label) || parseTitle(label).title != "") {
			s.jobLink = true
		}
	}
	if isHeading(n) || n.Data == "p" || n.Data == "strong" || n.Data == "b" || n.Data == "span" || n.Data == "label" || (n.Data == "div" && simple(n)) {
		if label != "" && strings.HasSuffix(label, "?") && len(strings.Fields(label)) <= 12 &&
			!dutyQuestionHeading.MatchString(label) && !questionHeading.MatchString(label) {
			s.questionHeading = true
		} else if label != "" && !strings.HasSuffix(label, "?") && role.MatchString(label) && parseTitle(label).title != "" {
			s.hasRole = true
		}
	}
	// Remove the smallest panel matching the assistant shape while protecting
	// application forms, duty accordions and real job containers.
	if n.Data != "form" && !s.apply && !s.accordion && !s.vacancy && !s.jobLink && !s.hasRole &&
		s.textBox && s.questionHeading && s.questionButtons >= 2 {
		n.Parent.RemoveChild(n)
		return panelSignals{}
	}
	return s
}
