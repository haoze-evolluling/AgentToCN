package patcher

import (
	"container/heap"
	"encoding/json"
	"io/fs"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dlclark/regexp2"
)

// 本文件移植 javaht/claude-desktop-zh-cn 的 FrontendPatcher（Aho-Corasick 扫描 +
// 引号边界/结构上下文保护）与 defaultMessage 守卫。

type cdHardcodedRule struct {
	source  string
	target  string
	isPlain bool
}

type cdACNode struct {
	next map[byte]int
	fail int
	dict int
	out  []int
}

type cdAC struct {
	nodes   []cdACNode
	rules   []cdHardcodedRule
	maxLen  int
	ruleCnt int
}

func cdBuildAC(rules []cdHardcodedRule) *cdAC {
	ac := &cdAC{rules: rules, ruleCnt: len(rules)}
	ac.nodes = []cdACNode{{next: map[byte]int{}, fail: 0, dict: -1}}
	for r, rule := range rules {
		if rule.source == "" {
			continue
		}
		if len(rule.source) > ac.maxLen {
			ac.maxLen = len(rule.source)
		}
		state := 0
		for i := 0; i < len(rule.source); i++ {
			c := rule.source[i]
			next, ok := ac.nodes[state].next[c]
			if !ok {
				next = len(ac.nodes)
				ac.nodes[state].next[c] = next
				ac.nodes = append(ac.nodes, cdACNode{next: map[byte]int{}, dict: -1})
			}
			state = next
		}
		ac.nodes[state].out = append(ac.nodes[state].out, r)
	}
	queue := make([]int, 0, len(ac.nodes))
	for _, child := range ac.nodes[0].next {
		ac.nodes[child].fail = 0
		ac.nodes[child].dict = -1
		queue = append(queue, child)
	}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for c, v := range ac.nodes[u].next {
			f := ac.nodes[u].fail
			next := 0
			for f != 0 {
				if n, ok := ac.nodes[f].next[c]; ok {
					next = n
					break
				}
				f = ac.nodes[f].fail
			}
			if f == 0 {
				if n, ok := ac.nodes[0].next[c]; ok {
					next = n
				}
			}
			ac.nodes[v].fail = next
			if len(ac.nodes[next].out) > 0 {
				ac.nodes[v].dict = next
			} else {
				ac.nodes[v].dict = ac.nodes[next].dict
			}
			queue = append(queue, v)
		}
	}
	return ac
}

func (ac *cdAC) step(state int, c byte) int {
	for state != 0 {
		if next, ok := ac.nodes[state].next[c]; ok {
			return next
		}
		state = ac.nodes[state].fail
	}
	if next, ok := ac.nodes[0].next[c]; ok {
		return next
	}
	return 0
}

type cdRuleHeap struct {
	items []int
}

func (h cdRuleHeap) Len() int           { return len(h.items) }
func (h cdRuleHeap) Less(i, j int) bool { return h.items[i] < h.items[j] }
func (h cdRuleHeap) Swap(i, j int)      { h.items[i], h.items[j] = h.items[j], h.items[i] }
func (h *cdRuleHeap) Push(x any)        { h.items = append(h.items, x.(int)) }
func (h *cdRuleHeap) Pop() any {
	old := h.items
	n := len(old)
	x := old[n-1]
	h.items = old[:n-1]
	return x
}

func (ac *cdAC) scanInto(text string, start, end, minRule int, h *cdRuleHeap, seen []bool) {
	if ac.ruleCnt == 0 || start >= end {
		return
	}
	state := 0
	for i := start; i < end; i++ {
		state = ac.step(state, text[i])
		o := -1
		if len(ac.nodes[state].out) > 0 {
			o = state
		} else {
			o = ac.nodes[state].dict
		}
		for o >= 0 {
			for _, r := range ac.nodes[o].out {
				if r > minRule && !seen[r] {
					seen[r] = true
					heap.Push(h, r)
				}
			}
			o = ac.nodes[o].dict
		}
	}
}

var (
	cdStructuralAliasRe = regexp2.MustCompile(`(?<![A-Za-z0-9_$-])[\w$-]*[Ii]con(?:Name)?\s*:\s*(?<alias>[A-Za-z0-9_$]+)\b.*?(?:=\s*\k<alias>\s*===\s*void 0\s*\?\s*|=\s*\k<alias>\s*!==\s*void 0\s*\?\s*\k<alias>\s*:\s*|(?<![A-Za-z0-9_$-])\k<alias>\s*\?\?\s*)$`, 0)
	cdStructuralCtxRe   = regexp2.MustCompile("(?<![A-Za-z0-9_$-])(?:as|component|displayName|glyph|[\\w$-]*[Ii]con(?:Name)?|name|role|type)\\s*[:=]\\s*(?:(?:(?:(?:[^?:\"'`,;{}]|\"[^\"]{0,60}\"|'[^']{0,60}'|`[^`]{0,60}`){1,120}?)\\?\\??\\s*(?:\"[^\"]{0,80}\"|'[^']{0,80}'|`[^`]{0,80}`)\\s*:\\s*)*)(?:(?:(?:[^?:\"'`,;{}]|\"[^\"]{0,60}\"|'[^']{0,60}'|`[^`]{0,60}`){1,120}?)(?:\\?\\??)?\\s*)?(?:=\\s*)?$", 0)
	cdReleaseNotesRe    = regexp.MustCompile(`surface:"[^"]{1,24}",kind:"(?:feat|fix|improvement)",text:`)
	cdColonPrefixRe     = regexp.MustCompile(`^\s*:`)
	cdCaseSuffixRe      = regexp.MustCompile(`\bcase\s*$`)
	cdCompareSuffixRe   = regexp.MustCompile(`(===|!==|==|!=)\s*$`)
	cdLowerWordRe       = regexp.MustCompile(`^[a-z][A-Za-z0-9_]*$`)
	cdCJKRe             = regexp.MustCompile(`[\x{3400}-\x{9fff}]`)
	cdQuickStructuralRe = regexp.MustCompile(`(?:as|component|displayName|glyph|[\w$-]*[Ii]con(?:Name)?|name|role|type)\s*[:=]`)
)

func init() {
	cdStructuralAliasRe.MatchTimeout = 2 * time.Second
	cdStructuralCtxRe.MatchTimeout = 2 * time.Second
}

var cdStructuralLiterals = map[string]bool{
	`"Search"`: true, "Search": true, `"Add"`: true, "Add": true, `"Copy"`: true, "Copy": true,
	`"Check"`: true, "Check": true, `"Tasks"`: true, "Tasks": true, `"Settings"`: true, "Settings": true,
	`"Command"`: true, "Command": true, `"Cancel"`: true, "Cancel": true, `"Sort"`: true, "Sort": true,
	`"Voice"`: true, "Voice": true, `"Default"`: true, "Default": true, `"Arguments"`: true, "Arguments": true,
	`"Normal"`: true, "Normal": true, `"All"`: true, "All": true, `"Application"`: true, "Application": true,
	`"Medium"`: true, "Medium": true, `"Motion"`: true, "Motion": true, `"Thinking"`: true, "Thinking": true,
	`"Verbose"`: true, "Verbose": true,
}

func cdTestStructuralJsReplacement(source string) bool {
	return cdLowerWordRe.MatchString(source) || cdStructuralLiterals[source]
}

func cdTestPlainUiTextReplacement(source string) bool {
	if strings.Contains(source, "\n") {
		return false
	}
	for _, marker := range []string{`"`, `\`, `=`, `;`, `=>`} {
		if strings.Contains(source, marker) {
			return false
		}
	}
	return true
}

func cdIsReleaseNotesBundle(text string) bool {
	return len(cdReleaseNotesRe.FindAllStringIndex(text, 3)) >= 2
}

func cdIsStructuralJsLiteralContext(text string, literalStart int) bool {
	if literalStart > len(text) {
		literalStart = len(text)
	}
	start := literalStart - 160
	if start < 0 {
		start = 0
	}
	for start < literalStart && (text[start]&0xC0) == 0x80 {
		start++
	}
	prefix := text[start:literalStart]
	if !cdQuickStructuralRe.MatchString(prefix) {
		return false
	}
	if ok, _ := cdStructuralAliasRe.MatchString(prefix); ok {
		return true
	}
	shortRunes := []rune(prefix)
	if len(shortRunes) > 96 {
		shortRunes = shortRunes[len(shortRunes)-96:]
	}
	ok, _ := cdStructuralCtxRe.MatchString(string(shortRunes))
	return ok
}

func cdIsQuotedPropertyKey(text string, start, end int) bool {
	afterLen := 8
	if len(text)-end < afterLen {
		afterLen = len(text) - end
	}
	if afterLen <= 0 {
		return false
	}
	if !cdColonPrefixRe.MatchString(text[end : end+afterLen]) {
		return false
	}
	idx := start - 1
	for idx >= 0 && (text[idx] == ' ' || text[idx] == '\t' || text[idx] == '\r' || text[idx] == '\n') {
		idx--
	}
	if idx < 0 {
		return true
	}
	if text[idx] == '{' || text[idx] == ',' {
		return true
	}
	prefixStart := start - 16
	if prefixStart < 0 {
		prefixStart = 0
	}
	return cdCaseSuffixRe.MatchString(text[prefixStart:start])
}

func cdIsQuotedLookupOperand(text string, start int) bool {
	prefixStart := start - 32
	if prefixStart < 0 {
		prefixStart = 0
	}
	before := text[prefixStart:start]
	stripped := strings.TrimRight(before, " \t\r\n")
	if strings.HasSuffix(stripped, "[") {
		idx := len(stripped) - 2
		for idx >= 0 && (stripped[idx] == ' ' || stripped[idx] == '\t' || stripped[idx] == '\r' || stripped[idx] == '\n') {
			idx--
		}
		if idx >= 0 {
			r, _ := utf8.DecodeLastRuneInString(stripped[:idx+1])
			if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("_$])'\"`.", r) {
				return true
			}
		}
	}
	if cdCompareSuffixRe.MatchString(before) {
		return true
	}
	return cdCaseSuffixRe.MatchString(before)
}

func cdApplyHardcodedRule(current string, rule cdHardcodedRule) (string, int, []int, []int) {
	srcLen := len(rule.source)
	length := len(current)
	if srcLen == 0 {
		return current, 0, nil, nil
	}
	var starts, ends []int
	if rule.isPlain {
		searchPos := 1
		lastCopy := 0
		var sb strings.Builder
		changed := false
		for searchPos <= length-srcLen-1 {
			idx := strings.Index(current[searchPos:], rule.source)
			if idx < 0 {
				break
			}
			idx += searchPos
			if idx+srcLen >= length {
				break
			}
			q := current[idx-1]
			if (q == '"' || q == '\'' || q == '`') && current[idx+srcLen] == q {
				litStart := idx - 1
				litEnd := idx + srcLen + 1
				if !cdIsStructuralJsLiteralContext(current, litStart) &&
					!cdIsQuotedPropertyKey(current, litStart, litEnd) &&
					!cdIsQuotedLookupOperand(current, litStart) {
					if !changed {
						sb.Grow(length + 64)
						changed = true
					}
					sb.WriteString(current[lastCopy:litStart])
					repStart := sb.Len()
					sb.WriteByte(q)
					sb.WriteString(rule.target)
					sb.WriteByte(q)
					starts = append(starts, repStart)
					ends = append(ends, sb.Len())
					lastCopy = idx + srcLen + 1
				}
				searchPos = idx + srcLen + 2
			} else {
				searchPos = idx + 1
			}
		}
		if !changed {
			return current, 0, nil, nil
		}
		sb.WriteString(current[lastCopy:])
		return sb.String(), len(starts), starts, ends
	}
	searchPos := 0
	lastCopy := 0
	var sb strings.Builder
	changed := false
	for searchPos <= length-srcLen {
		idx := strings.Index(current[searchPos:], rule.source)
		if idx < 0 {
			break
		}
		idx += searchPos
		if !changed {
			sb.Grow(length + 64)
			changed = true
		}
		sb.WriteString(current[lastCopy:idx])
		repStart := sb.Len()
		sb.WriteString(rule.target)
		starts = append(starts, repStart)
		ends = append(ends, sb.Len())
		lastCopy = idx + srcLen
		searchPos = lastCopy
	}
	if !changed {
		return current, 0, nil, nil
	}
	sb.WriteString(current[lastCopy:])
	return sb.String(), len(starts), starts, ends
}

type cdDefaultGuard struct {
	pattern *regexp2.Regexp
	ids     map[string]bool
}

func cdBuildDefaultGuard(patchesFS fs.FS) (*cdDefaultGuard, error) {
	ids := map[string]bool{}
	for _, name := range []string{"claude-desktop/frontend-zh-CN.json", "claude-desktop/frontend-js-zh-CN.json"} {
		data, err := fs.ReadFile(patchesFS, name)
		if err != nil {
			return nil, err
		}
		obj, err := cdParseJSONObject(data)
		if err != nil {
			return nil, err
		}
		for key, val := range obj {
			if s, ok := val.(string); ok && cdCJKRe.MatchString(s) {
				ids[key] = true
			}
		}
	}
	pattern, err := regexp2.Compile(`(?<prefix>(?<![\w$])defaultMessage\s*:\s*)(?<literal>"(?:[^"\\]|\\[\s\S])*"|'(?:[^'\\]|\\[\s\S])*')(?=\s*,\s*id\s*:\s*(?<quote>["'])(?<id>[\w$+/:.-]+)\k<quote>)`, 0)
	if err != nil {
		return nil, err
	}
	pattern.MatchTimeout = 5 * time.Second
	return &cdDefaultGuard{pattern: pattern, ids: ids}, nil
}

func cdPatchHardcodedText(text string, ac *cdAC, guard *cdDefaultGuard) (string, int) {
	if text == "" || ac == nil || ac.ruleCnt == 0 {
		return text, 0
	}
	if cdIsReleaseNotesBundle(text) {
		return text, 0
	}
	patched := text
	var protectedValues []string
	marker := "\uFDD0"
	if guard != nil && len(guard.ids) > 0 {
		for strings.Contains(text, marker) {
			marker += "\uFDD0"
		}
		out, err := guard.pattern.ReplaceFunc(text, func(m regexp2.Match) string {
			id := m.GroupByName("id").String()
			if !guard.ids[id] {
				return m.String()
			}
			literal := m.GroupByName("literal").String()
			if len(literal) < 2 {
				return m.String()
			}
			index := len(protectedValues)
			protectedValues = append(protectedValues, literal[1:len(literal)-1])
			return m.GroupByName("prefix").String() + string(literal[0]) + marker + strconv.Itoa(index) + "\uFDD1" + string(literal[0])
		}, 0, -1)
		if err == nil {
			patched = out
		}
	}
	seen := make([]bool, ac.ruleCnt)
	h := &cdRuleHeap{}
	heap.Init(h)
	ac.scanInto(patched, 0, len(patched), -1, h, seen)
	if h.Len() == 0 {
		return text, 0
	}
	count := 0
	pad := ac.maxLen - 1
	if pad < 0 {
		pad = 0
	}
	for h.Len() > 0 {
		r := heap.Pop(h).(int)
		next, localCount, starts, ends := cdApplyHardcodedRule(patched, ac.rules[r])
		if localCount > 0 {
			count += localCount
			patched = next
			if pad > 0 && len(starts) > 0 && r+1 < ac.ruleCnt {
				pLen := len(patched)
				winStart := starts[0] - pad
				if winStart < 0 {
					winStart = 0
				}
				winEnd := ends[0] + pad
				if winEnd > pLen {
					winEnd = pLen
				}
				for k := 1; k < len(starts); k++ {
					s := starts[k] - pad
					if s < 0 {
						s = 0
					}
					e := ends[k] + pad
					if e > pLen {
						e = pLen
					}
					if s <= winEnd {
						if e > winEnd {
							winEnd = e
						}
					} else {
						ac.scanInto(patched, winStart, winEnd, r, h, seen)
						winStart = s
						winEnd = e
					}
				}
				ac.scanInto(patched, winStart, winEnd, r, h, seen)
			}
		}
	}
	if count == 0 {
		return text, 0
	}
	if len(protectedValues) == 0 {
		return patched, count
	}
	restoreRe, err := regexp2.Compile(regexp2.Escape(marker)+`([0-9]+)\uFDD1`, 0)
	if err == nil {
		restoreRe.MatchTimeout = 5 * time.Second
		if out, err := restoreRe.ReplaceFunc(patched, func(m regexp2.Match) string {
			idx, _ := strconv.Atoi(m.GroupByNumber(1).String())
			if idx >= 0 && idx < len(protectedValues) {
				return protectedValues[idx]
			}
			return m.String()
		}, 0, -1); err == nil {
			patched = out
		}
	}
	return patched, count
}

func cdLoadHardcodedRules(patchesFS fs.FS) ([]cdHardcodedRule, error) {
	data, err := fs.ReadFile(patchesFS, "claude-desktop/frontend-hardcoded-zh-CN.json")
	if err != nil {
		return nil, err
	}
	var pairs [][]string
	if err := json.Unmarshal(data, &pairs); err != nil {
		return nil, err
	}
	type rawRule struct {
		source, target string
	}
	raw := make([]rawRule, 0, len(pairs))
	for _, pair := range pairs {
		if len(pair) != 2 {
			continue
		}
		raw = append(raw, rawRule{source: pair[0], target: pair[1]})
	}
	sort.SliceStable(raw, func(i, j int) bool { return len(raw[i].source) > len(raw[j].source) })
	rules := make([]cdHardcodedRule, 0, len(raw))
	for _, r := range raw {
		if cdTestStructuralJsReplacement(r.source) {
			continue
		}
		rules = append(rules, cdHardcodedRule{
			source:  r.source,
			target:  r.target,
			isPlain: cdTestPlainUiTextReplacement(r.source),
		})
	}
	return rules, nil
}
