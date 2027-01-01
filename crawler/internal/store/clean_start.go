package store

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type wordSpan struct {
	t    string
	a, b int
}

var protectedCue = regexp.MustCompile(`(?:(?:(?:work|job|office|base|role)\s+)?(?:locations?|place|city|role|exp(?:erience)?(?:\s+required)?|work\s+experience|salary|pay|compensation|package|shifts?|posted(?:\s+date)?|closing\s+date|last\s+date)\s*[:–-]|\b(?:job|ref(?:erence)?\.?|req(?:uisition)?\.?)\s*(?:id\b|no(?:\.|\b)|number\b|#)|\b(?:ctc|stipend|walk[\s-]?in|posted\s+(?:on|date)|date\s+posted|closing\s+date|last\s+date|apply\s+(?:by|before|until|via|through)|valid\s+(?:through|until)|(?:day|night|rotational|flexible|morning|evening|general|us|uk)\s+shifts?|company\s+overview|about\s+(?:the|our)\s+company|outage|scheduled\s+maintenance|under\s+maintenance|temporarily\s+(?:unavailable|down)|technical\s+(?:difficulties|issues)|service\s+disruption|portal\s+is\s+(?:currently\s+)?down|how\s+to\s+apply|before\s+applying|when\s+applying|applications?\s+(?:are|will\s+be|close|deadline)|(?:send|email|mail|share|submit)\s+(?:your\s+)?(?:cv|résumé|resume|application)\s+(?:to|at|by|before)|\d+\s*(?:\+|[-–—]\s*\d+\+?)?[-\s]+(?:years?|yrs?))\b|\bto\s+apply[,:])`)
var referenceCode = regexp.MustCompile(`\bref\b[.:#\s-]+[a-z0-9_-]*[0-9][a-z0-9_-]*\b|\b[a-z]{1,6}-[0-9]{1,6}\s*$`)
var sentenceSep = regexp.MustCompile(`[.!?]+\s+`)

func splitWords(s string) []wordSpan {
	out := make([]wordSpan, 0, len(s)/6+1)
	for i, st := 0, -1; i <= len(s); {
		ok, sz := false, 1
		if i < len(s) && s[i] < 128 {
			ok = s[i] >= 'a' && s[i] <= 'z' || s[i] >= 'A' && s[i] <= 'Z' || s[i] >= '0' && s[i] <= '9'
		} else if i < len(s) {
			r, n := utf8.DecodeRuneInString(s[i:])
			ok, sz = unicode.IsLetter(r) || unicode.IsDigit(r), n
		}
		if ok && st < 0 {
			st = i
		} else if !ok && st >= 0 {
			out, st = append(out, wordSpan{strings.ToLower(s[st:i]), st, i}), -1
		}
		i += sz
	}
	return out
}

func commonPrefix(a, b []wordSpan) int {
	for i := range min(len(a), len(b)) {
		if a[i].t != b[i].t {
			return i
		}
	}
	return min(len(a), len(b))
}

func hasWords(hay, needle []wordSpan) bool {
	for i := 0; len(needle) > 0 && i <= len(hay)-len(needle); i++ {
		if commonPrefix(hay[i:], needle) == len(needle) {
			return true
		}
	}
	return false
}

func sharedStartCuts(texts, titles []string, places [][]string, company string) []int {
	n, cuts := len(texts), make([]int, len(texts))
	if n < 3 {
		return cuts
	}
	docs, tws, order, adj := make([][]wordSpan, n), make([][]wordSpan, n), make([]int, n), make([]int, n)
	for i := range n {
		docs[i], tws[i], order[i] = splitWords(texts[i][:min(len(texts[i]), 9000)]), splitWords(titles[i]), i
	}
	slices.SortFunc(order, func(a, b int) int {
		if k := commonPrefix(docs[a], docs[b]); k < min(len(docs[a]), len(docs[b])) {
			return strings.Compare(docs[a][k].t, docs[b][k].t)
		}
		return len(docs[a]) - len(docs[b])
	})
	for k := 1; k < n; k++ {
		adj[k] = commonPrefix(docs[order[k-1]], docs[order[k]])
	}
	cw, memo := splitWords(company), map[[2]string]int{}
	for pos, idx := range order {
		ws, tw, hi1, hi2, cut, text := docs[idx], tws[idx], 0, 0, -1, texts[idx]
		for _, dir := range [2]int{-1, 1} {
			for q, cur, got := pos+dir, len(ws), 0; len(tw) > 0 && q >= 0 && q < n && got < 2; q += dir {
				if cur = min(cur, adj[q-min(0, dir)]); cur < 3 {
					break
				}
				if tq := tws[order[q]]; len(tq) > 0 && (len(tq) != len(tw) || commonPrefix(tq, tw) != len(tw)) {
					hi1, hi2, got = max(hi1, cur), max(hi2, min(hi1, cur)), got+1
				}
			}
		}
		for p, hi := max(0, hi2-len(tw)), min(len(ws)-len(tw), hi2+12); hi2 >= 3 && p <= hi && cut < 0; p++ {
			if commonPrefix(ws[p:], tw) == len(tw) && !strings.Contains(text[ws[p].a:ws[p+len(tw)-1].b], "\n") {
				ls := strings.LastIndexByte(text[:ws[p].a], '\n') + 1
				if after, _, _ := strings.Cut(text[ws[p+len(tw)-1].b:], "\n"); len(splitWords(text[ls:ws[p].a])) == 0 && len(splitWords(after)) <= 4 {
					cut = ls
				}
			}
		}
		if cut > 0 {
			pl := ""
			if idx < len(places) {
				pl = strings.Join(places[idx], "\x00")
			}
			key := [2]string{text[:cut], pl}
			if c, ok := memo[key]; ok {
				cut = c
			} else {
				for off, end := 0, cut; off < end; {
					line, _, _ := strings.Cut(text[off:end], "\n")
					low := strings.ToLower(line)
					k := strings.Index(low, "notice")
					if strings.TrimSpace(line) != "" && (referenceCode.MatchString(low) || protectedCue.MatchString(low) || k >= 0 && (strings.Contains(low[k:min(len(low), k+55)], "apply") || strings.Contains(low[k:min(len(low), k+55)], "application")) ||
						pl != "" && slices.ContainsFunc(strings.Split(pl, "\x00"), func(p string) bool { return hasWords(splitWords(low), splitWords(p)) }) ||
						slices.ContainsFunc(sentenceSep.Split(low, -1), func(p string) bool {
							sw := splitWords(p)
							return len(sw) >= 12 && (sw[0].t == "at" || sw[0].t == "we" && sw[1].t == "are" || hasWords(sw, cw))
						})) {
						cut = off
						break
					}
					off += len(line) + 1
				}
				memo[key] = cut
			}
		}
		if cut > 0 && utf8.RuneCountInString(strings.TrimSpace(text[:cut])) >= 15 && utf8.RuneCountInString(strings.TrimSpace(text[cut:])) >= 200 {
			cuts[idx] = cut
		}
	}
	return cuts
}

func boardStartCuts(in ApplyInput, existing map[string]existingSource) (map[string]int, bool) {
	seen, partial, out := map[string]bool{}, in.Truncated, map[string]int{}
	var ids, texts, titles []string
	var places [][]string
	for _, p := range in.Postings {
		if _, dup := seen[p.SourceJobID]; p.SourceJobID != "" && !dup {
			if seen[p.SourceJobID] = p.HasPlain; p.HasPlain {
				ids, texts, titles, places = append(ids, p.SourceJobID), append(texts, p.Plain), append(titles, p.Title), append(places, p.Locations)
			}
		}
	}
	for id := range existing {
		partial = partial || !seen[id]
	}
	for i, cut := range sharedStartCuts(texts, titles, places, in.Company) {
		out[ids[i]] = cut
	}
	return out, partial
}

func isSuffixCut(candidate, prev string) bool {
	head, ok := strings.CutSuffix(candidate, prev)
	return ok && len(prev) > 0 && utf8.RuneCountInString(strings.TrimSpace(head)) >= 15 && utf8.RuneCountInString(prev) >= 100 && strings.HasSuffix(strings.TrimRight(head, " \t\r"), "\n") && !applicantPrefix(head)
}
