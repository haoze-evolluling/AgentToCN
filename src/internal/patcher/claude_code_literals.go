package patcher

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/dlclark/regexp2"
)

const (
	ccPatchedTraceProbe1 = "安全检查：这是你自己创建"
	ccPatchedTraceProbe2 = "等待权限确认…"
	ccPatchedTraceProbe3 = "已切换模型为"
)

type ccTranslationRule struct {
	En        string `json:"en"`
	Zh        string `json:"zh"`
	SkipPatch any    `json:"skipPatch,omitempty"`
}

type ccLiteralPart struct {
	isExpr bool
	value  string
}

type ccLiteral struct {
	start     int
	end       int
	text      string
	quote     byte
	parts     []ccLiteralPart
	protected bool
}

type ccTemplateState struct {
	start     int
	parts     []ccLiteralPart
	textStart int
	exprStart int
	exprDepth int
}

func ccIsIdentStart(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || b == '_' || b == '$'
}

func ccIsIdentPart(b byte) bool {
	return ccIsIdentStart(b) || ccIsDigit(b)
}

func ccIsDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func ccIsSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f'
}

var ccRegexAllowedKeywords = map[string]bool{
	"case": true, "delete": true, "do": true, "else": true, "in": true,
	"instanceof": true, "new": true, "of": true, "return": true, "throw": true,
	"typeof": true, "void": true, "yield": true, "await": true,
}

// ccScanStringLiterals 扫描 JS 源码中的字符串与模板字面量，跳过注释与正则字面量。
func ccScanStringLiterals(source string) []ccLiteral {
	var literals []ccLiteral
	state := "code"
	i := 0
	start := -1
	canStartRegex := true
	var templateStack []*ccTemplateState
	currentTemplate := func() *ccTemplateState {
		if len(templateStack) == 0 {
			return nil
		}
		return templateStack[len(templateStack)-1]
	}

	for i < len(source) {
		ch := source[i]
		var next byte
		if i+1 < len(source) {
			next = source[i+1]
		}
		switch state {
		case "code":
			if ccIsSpace(ch) {
				i++
				continue
			}
			if ch == '"' || ch == '\'' {
				start = i
				state = "string"
				i++
				continue
			}
			if ch == '`' {
				start = i
				templateStack = append(templateStack, &ccTemplateState{
					start: start, textStart: i + 1, exprStart: -1,
				})
				state = "template"
				i++
				continue
			}
			if ch == '/' && next == '/' {
				state = "lineComment"
				i += 2
				continue
			}
			if ch == '/' && next == '*' {
				state = "blockComment"
				i += 2
				continue
			}
			if ch == '/' {
				if canStartRegex {
					state = "regex"
					i++
					continue
				}
				canStartRegex = true
				i++
				continue
			}
			if ccIsIdentStart(ch) {
				j := i + 1
				for j < len(source) && ccIsIdentPart(source[j]) {
					j++
				}
				canStartRegex = ccRegexAllowedKeywords[source[i:j]]
				i = j
				continue
			}
			if ccIsDigit(ch) {
				j := i + 1
				for j < len(source) {
					c := source[j]
					if ccIsDigit(c) || (c >= 'A' && c <= 'F') || (c >= 'a' && c <= 'f') || strings.IndexByte("_xXoO.+-", c) >= 0 {
						j++
						continue
					}
					break
				}
				canStartRegex = false
				i = j
				continue
			}
			if ch == '{' {
				if tpl := currentTemplate(); tpl != nil && tpl.exprDepth > 0 {
					tpl.exprDepth++
				}
				canStartRegex = true
				i++
				continue
			}
			if ch == '}' {
				if tpl := currentTemplate(); tpl != nil && tpl.exprDepth > 0 {
					tpl.exprDepth--
					if tpl.exprDepth == 0 {
						tpl.parts = append(tpl.parts, ccLiteralPart{isExpr: true, value: source[tpl.exprStart : i+1]})
						tpl.exprStart = -1
						tpl.textStart = i + 1
						canStartRegex = false
						state = "template"
						i++
						continue
					}
				}
				canStartRegex = false
				i++
				continue
			}
			canStartRegex = ch != ')' && ch != ']'
			i++
		case "string":
			if ch == '\\' {
				i += 2
				continue
			}
			if ch == source[start] {
				if len(templateStack) == 0 {
					literals = append(literals, ccLiteral{start: start, end: i + 1, text: source[start+1 : i], quote: ch})
				}
				canStartRegex = false
				state = "code"
			}
			i++
		case "template":
			if ch == '\\' {
				i += 2
				continue
			}
			if ch == '`' {
				tpl := templateStack[len(templateStack)-1]
				templateStack = templateStack[:len(templateStack)-1]
				tpl.parts = append(tpl.parts, ccLiteralPart{isExpr: false, value: source[tpl.textStart:i]})
				if len(templateStack) == 0 {
					literals = append(literals, ccLiteral{
						start: tpl.start, end: i + 1, text: source[tpl.start+1 : i], quote: '`', parts: tpl.parts,
					})
				}
				canStartRegex = false
				state = "code"
				i++
				continue
			}
			if ch == '$' && next == '{' {
				tpl := currentTemplate()
				tpl.parts = append(tpl.parts, ccLiteralPart{isExpr: false, value: source[tpl.textStart:i]})
				tpl.exprStart = i
				tpl.exprDepth = 1
				canStartRegex = true
				state = "code"
				i += 2
				continue
			}
			i++
		case "lineComment":
			if ch == '\n' || ch == '\r' {
				state = "code"
			}
			i++
		case "blockComment":
			if ch == '*' && next == '/' {
				state = "code"
				i += 2
				continue
			}
			i++
		case "regex":
			if ch == '\\' {
				i += 2
				continue
			}
			if ch == '[' {
				state = "regexClass"
				i++
				continue
			}
			if ch == '/' {
				i++
				for i < len(source) && ((source[i] >= 'A' && source[i] <= 'Z') || (source[i] >= 'a' && source[i] <= 'z')) {
					i++
				}
				canStartRegex = false
				state = "code"
				continue
			}
			i++
		case "regexClass":
			if ch == '\\' {
				i += 2
				continue
			}
			if ch == ']' {
				state = "regex"
				i++
				continue
			}
			i++
		}
	}
	return literals
}

func ccJSStringify(s string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\b':
			sb.WriteString(`\b`)
		case '\f':
			sb.WriteString(`\f`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&sb, `\u%04x`, r)
			} else {
				sb.WriteRune(r)
			}
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

func ccSplitApostropheLiteral(text string) []string {
	segments := strings.Split(text, "'")
	parts := make([]string, 0, len(segments)*2-1)
	for i, seg := range segments {
		parts = append(parts, seg)
		if i != len(segments)-1 {
			parts = append(parts, "'")
		}
	}
	return parts
}

var ccSingleQuoteEscaper = strings.NewReplacer(
	"\r", `\r`,
	"\n", `\n`,
	"\t", `\t`,
	"\u2028", `\u2028`,
	"\u2029", `\u2029`,
	"'", `\'`,
)

var ccWordLike = regexp.MustCompile(`^([^A-Za-z0-9_$]*)([A-Za-z][A-Za-z0-9_$]*)([^A-Za-z0-9_$]*)$`)

func ccReplaceLiteralText(text, en, zh string) string {
	if !ccWordLike.MatchString(en) {
		return strings.ReplaceAll(text, en, zh)
	}
	var sb strings.Builder
	last := 0
	for i := 0; i+len(en) <= len(text); {
		idx := strings.Index(text[i:], en)
		if idx < 0 {
			break
		}
		pos := i + idx
		beforeOK := pos == 0 || !ccIsIdentPart(text[pos-1])
		afterPos := pos + len(en)
		afterOK := afterPos == len(text) || !ccIsIdentPart(text[afterPos])
		if beforeOK && afterOK {
			sb.WriteString(text[last:pos])
			sb.WriteString(zh)
			last = afterPos
			i = afterPos
			continue
		}
		i = pos + 1
	}
	if last == 0 {
		return text
	}
	sb.WriteString(text[last:])
	return sb.String()
}

func ccSplitTemplateSegments(text string) []string {
	var segments []string
	last := 0
	for i := 0; i+1 < len(text); {
		if text[i] == '$' && text[i+1] == '{' {
			end := strings.IndexByte(text[i+2:], '}')
			if end > 0 {
				segments = append(segments, text[last:i])
				i = i + 2 + end + 1
				last = i
				continue
			}
		}
		i++
	}
	segments = append(segments, text[last:])
	return segments
}

func (lit *ccLiteral) rebuildTemplate() {
	var sb strings.Builder
	for _, part := range lit.parts {
		sb.WriteString(part.value)
	}
	lit.text = sb.String()
}

func (lit *ccLiteral) replace(en, zh string) bool {
	if lit.quote == '`' {
		if !ccReplaceWholeTemplateLiteral(lit, en, zh) && !ccReplaceTemplateLiteralTextParts(lit.parts, en, zh) {
			return false
		}
		lit.rebuildTemplate()
		return true
	}
	if !strings.Contains(lit.text, en) {
		return false
	}
	updated := ccReplaceLiteralText(lit.text, en, zh)
	if updated == lit.text {
		return false
	}
	lit.text = updated
	return true
}

// 模板按文本、表达式、文本的顺序交替保存，只替换偶数位置的文本。
func ccReplaceWholeTemplateLiteral(lit *ccLiteral, en, zh string) bool {
	if len(lit.parts) < 3 || !strings.Contains(en, "${") {
		return false
	}
	from, to := ccSplitTemplateSegments(en), ccSplitTemplateSegments(zh)
	if len(from) != len(lit.parts)/2+1 || len(to) != len(from) {
		return false
	}
	for i, text := range from {
		if lit.parts[2*i].value != text {
			return false
		}
	}
	for i, text := range to {
		lit.parts[2*i].value = text
	}
	return true
}

func ccReplaceTemplateLiteralTextParts(parts []ccLiteralPart, en, zh string) bool {
	hit := false
	for i := range parts {
		if parts[i].isExpr || !strings.Contains(parts[i].value, en) {
			continue
		}
		replaced := ccReplaceLiteralText(parts[i].value, en, zh)
		if replaced == parts[i].value {
			continue
		}
		parts[i].value = replaced
		hit = true
	}
	return hit
}

func (lit *ccLiteral) translateDynamic() bool {
	if lit.quote != '`' {
		original := lit.text
		lit.text = ccApplyDynamicLiteralTranslations(original)
		return lit.text != original
	}
	if len(lit.parts) != 3 {
		return false
	}
	prefix, suffix := lit.parts[0].value, lit.parts[2].value
	switch {
	case prefix == "Toggle fast mode (" && suffix == " only)":
		lit.parts[0].value, lit.parts[2].value = "切换快速模式（仅 ", "）"
	case prefix == "Toggle fast mode (" && suffix == ")":
		lit.parts[0].value, lit.parts[2].value = "切换快速模式（", "）"
	case prefix == "Use skill \"" && suffix == "\"?":
		lit.parts[0].value, lit.parts[2].value = "使用技能“", "”？"
	default:
		return false
	}
	lit.rebuildTemplate()
	return true
}

var ccStatusVerbs = map[string]string{
	"Baked": "烘焙了", "Brewed": "沏了", "Churned": "翻搅了", "Cogitated": "琢磨了",
	"Cooked": "烹饪了", "Crunched": "嚼了", "Sautéed": "翻炒了", "Saut\\u00e9ed": "翻炒了", "Saut\\xE9ed": "翻炒了",
	"Thought": "思考了", "Worked": "忙活了",
}

var (
	ccFastModeRe = regexp.MustCompile(`Toggle fast mode \((Opus [^)]+?)( only)?\)`)
	ccVerbRe     = regexp.MustCompile(`\b(Baked|Brewed|Churned|Cogitated|Cooked|Crunched|Sautéed|Saut\\xE9ed|Thought|Worked) for \$\{`)
	ccShellRe    = regexp.MustCompile(`(\$\{[^}]+\}|\d+) shell(s)? still running`)
)

func ccApplyDynamicLiteralTranslations(text string) string {
	translated := text
	translated = ccFastModeRe.ReplaceAllStringFunc(translated, func(m string) string {
		sub := ccFastModeRe.FindStringSubmatch(m)
		if sub[2] != "" {
			return "切换快速模式（仅 " + sub[1] + "）"
		}
		return "切换快速模式（" + sub[1] + "）"
	})
	translated = ccVerbRe.ReplaceAllStringFunc(translated, func(m string) string {
		sub := ccVerbRe.FindStringSubmatch(m)
		return ccStatusVerbs[sub[1]] + " ${"
	})
	translated = strings.ReplaceAll(translated, "ctrl+o to expand", "按 ctrl+o 展开")
	translated = ccShellRe.ReplaceAllString(translated, "$1 个 shell 仍在运行")
	translated = strings.ReplaceAll(translated, "Session recap", "会话回顾")
	translated = strings.ReplaceAll(translated, "Generating recap", "正在生成会话回顾")
	translated = strings.ReplaceAll(translated, "Recapping conversation", "正在回顾会话")
	return translated
}

var ccProtectedErrorSentinels = []string{
	"Request was aborted.",
	"Permission denied",
	"Usage credits are required for long context",
	"Extra usage is required for long context",
}

var ccLineContinuation = regexp.MustCompile(`\\(?:\r\n|\r|\n)`)
var ccProtectedEscapeRe = regexp2.MustCompile(`\\(?:u\{([0-9a-fA-F]+)\}|u([0-9a-fA-F]{4})|x([0-9a-fA-F]{2}))`, 0)

func ccIsProtectedErrorLiteral(lit ccLiteral) bool {
	text := lit.text
	out, err := ccProtectedEscapeRe.ReplaceFunc(text, func(m regexp2.Match) string {
		hex := ""
		for _, name := range []string{"1", "2", "3"} {
			if g := m.GroupByName(name); g != nil && g.String() != "" {
				hex = g.String()
				break
			}
		}
		if hex == "" {
			return m.String()
		}
		var code int64
		if _, err := fmt.Sscanf(hex, "%x", &code); err != nil {
			return m.String()
		}
		if code <= 0x7f {
			return string(rune(code))
		}
		return m.String()
	}, 0, -1)
	if err == nil {
		text = out
	}
	text = ccLineContinuation.ReplaceAllString(text, "")
	for _, sentinel := range ccProtectedErrorSentinels {
		if strings.Contains(text, sentinel) {
			return true
		}
	}
	return false
}

func ccIsProtectedProtocolLiteral(lit ccLiteral) bool {
	return lit.quote == '`' && strings.HasPrefix(lit.text, "[Pasted text #${") && strings.HasSuffix(lit.text, " lines]")
}

var ccSpecialLiteralTranslations = []ccTranslationRule{
	{En: "Tab to amend", Zh: "按 Tab 修改"},
	{En: "ctrl+e to explain", Zh: "按 ctrl+e 说明"},
	{En: "Any Bash command starting with", Zh: "任意 Bash 命令以"},
	{En: "任意 Bash 命令 starting with", Zh: "任意 Bash 命令以"},
	{En: "The Bash command ", Zh: "Bash 命令 "},
	{En: "Requires manual approval", Zh: "需要手动批准"},
	{En: "Waiting\\u2026", Zh: "等待中…"},
	{En: "Waiting for permission\\u2026", Zh: "等待权限确认…"},
	{En: "Working\\u2026", Zh: "工作中…"},
	{En: "Yes, and don\\u2019t ask again for", Zh: "是，不再询问"},
	{En: "Yes, and don’t ask again for", Zh: "是，不再询问"},
	{En: " ready · shift+↓ to view", Zh: " 已就绪 · 按 shift+↓ 查看"},
	{En: "Failed to save ", Zh: "保存失败："},
}

var ccSpecialSplitLiteralTranslations = []ccTranslationRule{
	{
		En: "Quick safety check: Is this a project you created or one you trust? (Like your own code, a well-known open source project, or work from your team). If not, take a moment to review what's in this folder first.",
		Zh: "安全检查：这是你自己创建或信任的项目吗？（比如你自己的代码、知名开源项目、或团队的工作）。如果不是，请先查看此文件夹中的内容。",
	},
	{
		En: "Claude Code'll be able to read, edit, and execute files here.",
		Zh: "Claude Code 将能在此目录中读取、编辑和执行文件。",
	},
}

func ccShouldSkipTranslationRule(rule ccTranslationRule) bool {
	switch v := rule.SkipPatch.(type) {
	case bool:
		return v
	case string:
		return v == "model-prompt-contract"
	}
	return false
}
