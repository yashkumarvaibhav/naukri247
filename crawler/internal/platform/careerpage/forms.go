package careerpage

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// HTML tree construction ignores a second form start tag inside a page
// form. Preserve just those nested boundaries before parsing. Tokenize so
// markup inside comments, attributes and scripts stays untouched.
func preserveNestedForms(body []byte) []byte {
	z := html.NewTokenizer(bytes.NewReader(body))
	depth, offset, start := 0, 0, 0
	var out bytes.Buffer
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		raw := z.Raw()
		offset += len(raw)
		if kind != html.StartTagToken && kind != html.EndTagToken {
			continue
		}
		name, _ := z.TagName()
		if string(name) != "form" {
			continue
		}
		if kind == html.StartTagToken {
			depth++
		}
		if depth > 1 {
			pos := offset - len(raw) + 1
			if kind == html.EndTagToken {
				pos++
			}
			out.Write(body[start:pos])
			out.WriteString("nested-form")
			start = pos + len("form")
		}
		if kind == html.EndTagToken && depth > 0 {
			depth--
		}
	}
	if start == 0 {
		return body
	}
	out.Write(body[start:])
	return out.Bytes()
}

// Classify once, before UI, story, card and date walks. A result form can
// itself be marked role=search or labelled by its filter heading.
func prepareForms(root *html.Node) []*html.Node {
	var containers []*html.Node
	var forms, dialogs []*html.Node
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data == "nested-form" {
			n.Data, n.DataAtom = "form", atom.Form
		}
		if n.Data == "form" {
			forms = append(forms, n)
		}
		if n.Data == "dialog" || strings.EqualFold(attr(n, "role"), "dialog") {
			dialogs = append(dialogs, n)
		}
	}
	for _, n := range dialogs {
		inside := false
		for p := range n.Ancestors() {
			if p.Data == "form" {
				inside = true
				break
			}
		}
		if inside || hasFormField(n) {
			n.Parent.RemoveChild(n)
		}
	}
	for i := len(forms) - 1; i >= 0; i-- {
		f := forms[i]
		if f.Parent == nil || !jobContainer(f) {
			continue
		}
		f.Data, f.DataAtom = "div", atom.Div
		if isHeading(f.Parent) {
			f.Data, f.DataAtom = "span", atom.Span
		}
		f.Attr = nil
		containers = append(containers, f)
	}
	return containers
}

func hasFormField(n *html.Node) bool {
	for v := range n.Descendants() {
		if v.Type == html.ElementNode && (v.Data == "input" || v.Data == "select" || v.Data == "textarea") {
			return true
		}
	}
	return false
}

// A repeated title and a submit button are common in an application.
// Require independent content outside the fields. A title link can also
// submit just a hidden key, with all facts in siblings of its heading.
func jobContainer(f *html.Node) bool {
	var title, link, action, facts, description, fields, personal bool
	walk(f, func(n *html.Node) bool {
		if n == f || n.Type != html.ElementNode {
			return true
		}
		switch n.Data {
		case "label":
			personal = personal || isApplyFormNode(n)
			return false
		case "form", "datalist", "option":
			return false
		case "input", "textarea", "select":
			typ := strings.ToLower(attr(n, "type"))
			switch typ {
			case "hidden", "reset":
				return false
			case "submit", "button", "image":
				action = action || jobInput(n)
				return false
			}
			fields = true
			personal = personal || typ == "file" || typ == "password" || typ == "email" || typ == "tel" || isApplyFormNode(n)
			return false
		case "button":
			action = action || jobButton(n)
			return false
		}
		if ignored(n) {
			return false
		}
		if !heading.MatchString(n.Data) || !simple(n) {
			return true
		}
		text := visible(n)
		if text == "" {
			return true
		}
		isTitle := parseTitle(text).title != ""
		title = title || isTitle
		if n.Data == "a" {
			link = link || isTitle
			action = action || applyButton.MatchString(text) || detailButton.MatchString(text) || pageDetailButton.MatchString(text) || hasAction(n)
		}
		facts = facts || isPurePlace(text) || locationLine.MatchString(text) || experienceCue.MatchString(text) || jobTypeCue.MatchString(text)
		description = description || duties.MatchString(text) || extraDuties.MatchString(text)
		return true
	})
	if !title || personal {
		return false
	}
	if !fields && (link || isHeading(f.Parent)) {
		return true
	}
	return description || facts && (action || link)
}

func jobButton(n *html.Node) bool {
	label := visible(n)
	return !filterClass.MatchString(label) && !nonApplyForm.MatchString(label) && (hasAction(n) || detailButton.MatchString(label) || pageDetailButton.MatchString(label))
}

func jobInput(n *html.Node) bool {
	switch strings.ToLower(attr(n, "type")) {
	case "submit", "button", "image":
		label := attr(n, "value")
		return hasAction(n) && !filterClass.MatchString(label) && !nonApplyForm.MatchString(label)
	}
	return false
}

func stripFields(f *html.Node) {
	refs := map[string]bool{}
	var drop []*html.Node
	walk(f, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		switch n.Data {
		case "form":
			return false
		case "input", "textarea", "select", "datalist", "label", "button":
			if n.Data == "button" && (jobButton(n) || isAccordionNode(n)) {
				return true
			}
			if n.Data == "input" && jobInput(n) {
				return true
			}
			for _, key := range []string{"aria-describedby", "aria-labelledby", "aria-errormessage"} {
				for id := range strings.FieldsSeq(attr(n, key)) {
					refs[id] = true
				}
			}
			if hint := nextSignificant(n.NextSibling); hint != nil && hint.Type == html.ElementNode && hint.Data == "small" && !isPurePlace(visible(hint)) {
				drop = append(drop, hint)
			}
			drop = append(drop, n)
			return false
		}
		return true
	})
	for n := range f.Descendants() {
		if n.Type == html.ElementNode && refs[attr(n, "id")] {
			drop = append(drop, n)
		}
	}
	for _, n := range drop {
		if n.Parent != nil {
			n.Parent.RemoveChild(n)
		}
	}
}

// Only collection forms remain after prepareForms. Preserve their existing
// application signal without letting any descendant prove a title, a date,
// a destination or duties. The assistant check needs the text boxes first.
func collapseForms(root *html.Node) {
	var forms []*html.Node
	walk(root, func(n *html.Node) bool {
		if n.Type == html.ElementNode && n.Data == "form" {
			forms = append(forms, n)
			return false
		}
		return true
	})
	for _, f := range forms {
		if !isNonApplyForm(f) && (hasAction(f) || formHasAction(f)) {
			for f.FirstChild != nil {
				f.RemoveChild(f.FirstChild)
			}
			f.Attr = nil
			continue
		}
		f.Parent.RemoveChild(f)
	}
}
