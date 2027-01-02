package careerpage

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// The fallback is local to a labelled panel. Never loosen parseTitle for
// ordinary headings, skills, navigation or content inside a description.
func panelTitleOK(value string) bool {
	return len(value) >= 3 && len(value) <= 110 && len(strings.Fields(value)) <= 13 &&
		!genericHeading.MatchString(value) && !isNonJobTitle(value) && parseTitle(value).title == ""
}

func (src Source) labelledPanels(root *html.Node, entries map[*html.Node]jobCard) {
	dialogs := map[string]*html.Node{}
	var buttons []*html.Node
	walk(root, func(n *html.Node) bool {
		if ignored(n) || src.expanded && (n.Data == "form" || filterControl(n)) {
			return false
		}
		if n.Type != html.ElementNode {
			return true
		}
		if src.expanded && isHeading(n) {
			profileEntry(n, entries)
		}
		if src.expanded && (n.Data == "details" || n.Data == "div" || n.Data == "article") {
			vacancyEntry(n, entries)
		}
		if attr(n, "role") == "dialog" && attr(n, "id") != "" {
			key := "#" + attr(n, "id")
			if _, dup := dialogs[key]; dup {
				dialogs[key] = nil
			} else {
				dialogs[key] = n
			}
		}
		if n.Data == "button" && attr(n, "data-job-title") != "" && hasAction(n) {
			buttons = append(buttons, n)
		}
		if n.Data == "a" && n.Parent != nil && isHeading(n.Parent) && strings.HasPrefix(attr(n, "href"), "#") && len(attr(n, "href")) > 1 {
			addRolePanel(n, entries)
		}
		return true
	})
	for _, button := range buttons {
		value := clean(attr(button, "data-job-title"))
		if !panelTitleOK(value) && (!src.expanded || parseTitle(value).title != value) {
			continue
		}
		// Ascend only as far as the first card containing a heading.
		for parent := button.Parent; parent != nil && parent.Data != "body" && parent.Data != "main"; parent = parent.Parent {
			var heading, dialog *html.Node
			ambiguous := false
			for v := range parent.Descendants() {
				if v.Type != html.ElementNode {
					continue
				}
				if isHeading(v) {
					if heading != nil {
						ambiguous = true
						break
					}
					heading = v
				}
				if v.Data == "button" && detailButton.MatchString(visible(v)) {
					if src.expanded && dialog != nil {
						ambiguous = true
						break
					}
					dialog = dialogs[attr(v, "data-target")]
				}
			}
			if heading == nil {
				continue
			}
			if !ambiguous && visible(heading) == value && dialog != nil {
				for v := range dialog.Descendants() {
					if v.Type == html.ElementNode && v.Data == "p" {
						if visible(v) == value && duties.MatchString(visible(dialog)) {
							if !src.expanded {
								entries[dialog] = jobCard{root: dialog, heading: v, info: titleInfo{title: value}, bounded: true, labelled: true}
								break
							}
							// The bounded detail cannot participate in joinPanels. Bind
							// the labelled preview before section splitting instead.
							info := titleInfo{title: value}
							for field := range parent.Descendants() {
								if field.Data == "p" && labelledYears.MatchString(visible(field)) {
									info.exp = sectionExperience(visible(field))
									break
								}
							}
							if info.exp != "" && !actionDuties(visible(parent)) && !cardClosed(visible(parent), value) && !inactiveList(heading) {
								entries[parent] = jobCard{root: parent, previewOnly: true}
							} else if !panelTitleOK(value) {
								break
							}
							entries[dialog] = jobCard{root: dialog, heading: v, info: info, bounded: true, labelled: true}
						}
						break
					}
				}
			}
			break
		}
	}
}

func addRolePanel(a *html.Node, entries map[*html.Node]jobCard) {
	for panel := a.Parent.Parent; panel != nil && panel.Data != "body" && panel.Data != "main"; panel = panel.Parent {
		if attr(panel, "id") != attr(a, "href")[1:] {
			continue
		}
		value := visible(a)
		if !panelTitleOK(value) || visible(a.Parent) != value {
			return
		}
		text := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(visible(panel), value)))
		if !strings.HasPrefix(text, "job role:") {
			return
		}
		action := false
		bullets := 0
		for v := range panel.Descendants() {
			if v.Type != html.ElementNode {
				continue
			}
			if isHeading(v) && v != a.Parent {
				return
			}
			if v.Data == "li" && len(strings.Fields(visible(v))) >= 2 {
				bullets++
			}
			if v.Data == "a" && applyButton.MatchString(visible(v)) {
				action = true
			}
		}
		repeated := strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(text, "job role:"))+" ", strings.ToLower(value)+" ")
		education := strings.Contains(text, "required experience: "+strings.ToLower(value)+" education:") && strings.Contains(text, "location:")
		if action && (duties.MatchString(text) || repeated && bullets >= 3 || (education || experienceCue.MatchString(text)) && hasKnownPlace(text)) {
			entries[panel] = jobCard{root: panel, heading: a.Parent, info: titleInfo{title: value}, bounded: true, labelled: true}
		}
		return
	}
}

var (
	listUnavailable = regexp.MustCompile(`(?i)^nothing on this list is open at the moment\b`)
	noVacancies     = regexp.MustCompile(`(?i)\bwe currently (?:do not|don['’]t) have any active job openings\b`)
	displayNone     = regexp.MustCompile(`(?i)(?:^|;)\s*display\s*:\s*none\s*(?:;|$)`)
)

func disabledLayout(n *html.Node) bool {
	var desktop, tablet, mobile bool
	for class := range strings.FieldsSeq(attr(n, "class")) {
		switch class {
		case "elementor-hidden-desktop":
			desktop = true
		case "elementor-hidden-tablet":
			tablet = true
		case "elementor-hidden-mobile":
			mobile = true
		}
	}
	return desktop && tablet && mobile
}

func adjacentElement(n *html.Node, forward bool) *html.Node {
	for {
		if forward {
			n = n.NextSibling
		} else {
			n = n.PrevSibling
		}
		if n == nil || n.Type == html.ElementNode {
			return n
		}
		if n.Type == html.TextNode && strings.TrimSpace(n.Data) != "" {
			return nil
		}
	}
}

// Hidden rows and collapsed panels routinely contain real jobs. Require
// a notice tied to this list or a separate active layout next to a static
// section explicitly disabled on desktop, tablet AND mobile.
func inactiveList(h *html.Node) bool {
	for n := h.Parent; n != nil && n.Data != "body" && n.Data != "main"; n = n.Parent {
		if n.Data == "table" {
			if next := adjacentElement(n, true); next != nil && next.Data == "p" && listUnavailable.MatchString(visible(next)) {
				return true
			}
		}
		if displayNone.MatchString(attr(n, "style")) {
			if prev := adjacentElement(n, false); prev != nil && noVacancies.MatchString(visible(prev)) {
				return true
			}
		}
		if n.Data == "section" && disabledLayout(n) && attr(n, "id") == "" && attr(n, "role") == "" {
			for peer := n.Parent.FirstChild; peer != nil; peer = peer.NextSibling {
				if peer.Type == html.ElementNode && peer.Data == "section" && !disabledLayout(peer) && apply.MatchString(visible(peer)) {
					for v := range peer.Descendants() {
						if v.Type == html.ElementNode && isHeading(v) && title(visible(v)) != "" {
							return true
						}
					}
				}
			}
		}
	}
	return false
}
