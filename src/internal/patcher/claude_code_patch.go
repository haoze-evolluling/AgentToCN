package patcher

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/dlclark/regexp2"
)

// 本文件将 taekchef/claude-code-zh-cn 的 patch-cli.js 翻译引擎移植为 Go：
// 扫描 cli.js 中的真实字符串字面量，按 cli-translations.json 与结构化规则替换，
// 保留原有语法结构，并在写入前做 JS 语法校验。

const (
	ccPatchedTraceProbe1 = "安全检查：这是你自己创建"
	ccPatchedTraceProbe2 = "等待权限确认…"
	ccPatchedTraceProbe3 = "已切换模型为"
)

type ccTranslationRule struct {
	En        string `json:"en"`
	Zh        string `json:"zh"`
	ShortZh   string `json:"shortZh,omitempty"`
	SkipPatch any    `json:"skipPatch,omitempty"`
}

type ccLiteralPart struct {
	isExpr bool
	value  string
}

type ccLiteral struct {
	start int
	end   int
	text  string
	quote byte
	parts []ccLiteralPart
}

type ccTemplateState struct {
	start         int
	parts         []ccLiteralPart
	textStart     int
	exprStart     int
	exprDepth     int
	recordLiteral bool
}

func ccIsIdentStart(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || b == '_' || b == '$'
}

func ccIsIdentPart(b byte) bool {
	return ccIsIdentStart(b) || (b >= '0' && b <= '9')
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
	prevType := "start"
	prevValue := ""
	var templateStack []*ccTemplateState
	recordStringLiteral := true

	setPrev := func(typ, value string) {
		prevType = typ
		prevValue = value
	}
	currentTemplate := func() *ccTemplateState {
		if len(templateStack) == 0 {
			return nil
		}
		return templateStack[len(templateStack)-1]
	}
	canStartRegex := func() bool {
		switch prevType {
		case "start", "operator", "open", "comma", "colon", "question", "templateExprStart":
			return true
		case "keyword":
			return ccRegexAllowedKeywords[prevValue]
		}
		return false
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
			if ch == '"' {
				start = i
				recordStringLiteral = !(currentTemplate() != nil && currentTemplate().exprDepth > 0)
				state = "double"
				i++
				continue
			}
			if ch == '\'' {
				start = i
				recordStringLiteral = !(currentTemplate() != nil && currentTemplate().exprDepth > 0)
				state = "single"
				i++
				continue
			}
			if ch == '`' {
				start = i
				rec := !(currentTemplate() != nil && currentTemplate().exprDepth > 0)
				templateStack = append(templateStack, &ccTemplateState{
					start: start, textStart: i + 1, exprStart: -1, recordLiteral: rec,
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
				if canStartRegex() {
					state = "regex"
					i++
					continue
				}
				setPrev("operator", "/")
				i++
				continue
			}
			if ccIsIdentStart(ch) {
				j := i + 1
				for j < len(source) && ccIsIdentPart(source[j]) {
					j++
				}
				word := source[i:j]
				if ccRegexAllowedKeywords[word] {
					setPrev("keyword", word)
				} else {
					setPrev("identifier", word)
				}
				i = j
				continue
			}
			if ccIsDigit(ch) {
				j := i + 1
				for j < len(source) {
					c := source[j]
					if (c >= '0' && c <= '9') || (c >= 'A' && c <= 'F') || (c >= 'a' && c <= 'f') ||
						c == '_' || c == 'x' || c == 'X' || c == 'o' || c == 'O' || c == 'b' || c == 'B' ||
						c == 'e' || c == 'E' || c == '.' || c == '+' || c == '-' {
						j++
						continue
					}
					break
				}
				setPrev("number", source[i:j])
				i = j
				continue
			}
			if ch == '{' {
				if tpl := currentTemplate(); tpl != nil && tpl.exprDepth > 0 {
					tpl.exprDepth++
				}
				setPrev("open", "{")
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
						setPrev("templateExprEnd", "}")
						state = "template"
						i++
						continue
					}
				}
				setPrev("close", "}")
				i++
				continue
			}
			switch ch {
			case '(', '[':
				setPrev("open", string(ch))
			case ')', ']':
				setPrev("close", string(ch))
			case ',':
				setPrev("comma", ",")
			case ':':
				setPrev("colon", ":")
			case '?':
				setPrev("question", "?")
			default:
				if ch == '=' && next == '>' {
					setPrev("operator", "=>")
					i += 2
					continue
				}
				setPrev("operator", string(ch))
			}
			i++
		case "double":
			if ch == '\\' {
				i += 2
				continue
			}
			if ch == '"' {
				if recordStringLiteral {
					literals = append(literals, ccLiteral{start: start, end: i + 1, text: source[start+1 : i], quote: '"'})
				}
				setPrev("string", "")
				state = "code"
				i++
				continue
			}
			i++
		case "single":
			if ch == '\\' {
				i += 2
				continue
			}
			if ch == '\'' {
				if recordStringLiteral {
					literals = append(literals, ccLiteral{start: start, end: i + 1, text: source[start+1 : i], quote: '\''})
				}
				setPrev("string", "")
				state = "code"
				i++
				continue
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
				if tpl.recordLiteral {
					var sb strings.Builder
					for _, part := range tpl.parts {
						sb.WriteString(part.value)
					}
					literals = append(literals, ccLiteral{
						start: tpl.start, end: i + 1, text: sb.String(), quote: '`', parts: tpl.parts,
					})
				}
				setPrev("template", "")
				state = "code"
				i++
				continue
			}
			if ch == '$' && next == '{' {
				tpl := currentTemplate()
				tpl.parts = append(tpl.parts, ccLiteralPart{isExpr: false, value: source[tpl.textStart:i]})
				tpl.exprStart = i
				tpl.exprDepth = 1
				setPrev("templateExprStart", "${")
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
				setPrev("regex", "")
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

func ccEscapeRegExp(text string) string {
	var sb strings.Builder
	for _, r := range text {
		switch r {
		case '.', '*', '+', '?', '^', '$', '{', '}', '(', ')', '|', '[', ']', '\\':
			sb.WriteByte('\\')
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

func ccSplitApostropheLiteral(text string) []string {
	if !strings.Contains(text, "'") {
		return []string{text}
	}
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

func ccEscapeSingleQuotedLiteralContent(text string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		"\r", `\r`,
		"\n", `\n`,
		"\t", `\t`,
		"\u2028", `\u2028`,
		"\u2029", `\u2029`,
		"'", `\'`,
	)
	return r.Replace(text)
}

func ccEscapeSingleQuotedLiteralNeedleContent(text string) string {
	r := strings.NewReplacer(
		"\r", `\r`,
		"\n", `\n`,
		"\t", `\t`,
		"\u2028", `\u2028`,
		"\u2029", `\u2029`,
		"'", `\'`,
	)
	return r.Replace(text)
}

func ccIsWordByte(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_' || b == '$'
}

func ccReplaceLiteralText(text, en, zh string) string {
	wordLike := regexp.MustCompile(`^([^A-Za-z0-9_$]*)([A-Za-z][A-Za-z0-9_$]*)([^A-Za-z0-9_$]*)$`)
	if !wordLike.MatchString(en) {
		return strings.ReplaceAll(text, en, zh)
	}
	if en == "" {
		return text
	}
	var sb strings.Builder
	last := 0
	for i := 0; i+len(en) <= len(text); {
		idx := strings.Index(text[i:], en)
		if idx < 0 {
			break
		}
		pos := i + idx
		beforeOK := pos == 0 || !ccIsWordByte(text[pos-1])
		afterPos := pos + len(en)
		afterOK := afterPos == len(text) || !ccIsWordByte(text[afterPos])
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
			if end >= 0 && end > 0 {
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

func ccReplaceWholeTemplateLiteral(lit *ccLiteral, en, zh string) bool {
	exprCount := 0
	for _, part := range lit.parts {
		if part.isExpr {
			exprCount++
		}
	}
	if exprCount == 0 {
		return false
	}
	enSegments := ccSplitTemplateSegments(en)
	zhSegments := ccSplitTemplateSegments(zh)
	if len(enSegments) != exprCount+1 || len(zhSegments) != exprCount+1 {
		return false
	}
	segmentIndex := 0
	for _, part := range lit.parts {
		if part.isExpr {
			continue
		}
		if part.value != enSegments[segmentIndex] {
			return false
		}
		segmentIndex++
	}
	if segmentIndex != len(enSegments) {
		return false
	}
	textIndex := 0
	for i := range lit.parts {
		if lit.parts[i].isExpr {
			continue
		}
		lit.parts[i].value = zhSegments[textIndex]
		textIndex++
	}
	var sb strings.Builder
	for _, part := range lit.parts {
		sb.WriteString(part.value)
	}
	lit.text = sb.String()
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

func ccTranslateFastModeTemplateLiteral(lit *ccLiteral) bool {
	var exprParts, textParts []int
	for i, part := range lit.parts {
		if part.isExpr {
			exprParts = append(exprParts, i)
		} else {
			textParts = append(textParts, i)
		}
	}
	if len(exprParts) != 1 || len(textParts) != 2 {
		return false
	}
	if lit.parts[textParts[0]].value != "Toggle fast mode (" {
		return false
	}
	hasOnlySuffix := lit.parts[textParts[1]].value == " only)"
	if lit.parts[textParts[1]].value != ")" && !hasOnlySuffix {
		return false
	}
	if hasOnlySuffix {
		lit.parts[textParts[0]].value = "切换快速模式（仅 "
	} else {
		lit.parts[textParts[0]].value = "切换快速模式（"
	}
	lit.parts[textParts[1]].value = "）"
	var sb strings.Builder
	for _, part := range lit.parts {
		sb.WriteString(part.value)
	}
	lit.text = sb.String()
	return true
}

func ccTranslateSkillPermissionTemplateLiteral(lit *ccLiteral) bool {
	var exprParts, textParts []int
	for i, part := range lit.parts {
		if part.isExpr {
			exprParts = append(exprParts, i)
		} else {
			textParts = append(textParts, i)
		}
	}
	if len(exprParts) != 1 || len(textParts) != 2 {
		return false
	}
	if lit.parts[textParts[0]].value != `Use skill "` || lit.parts[textParts[1]].value != `"?` {
		return false
	}
	lit.parts[textParts[0]].value = "使用技能“"
	lit.parts[textParts[1]].value = "”？"
	var sb strings.Builder
	for _, part := range lit.parts {
		sb.WriteString(part.value)
	}
	lit.text = sb.String()
	return true
}

var ccStatusVerbs = map[string]string{
	"Baked": "烘焙了", "Brewed": "沏了", "Churned": "翻搅了", "Cogitated": "琢磨了",
	"Cooked": "烹饪了", "Crunched": "嚼了", "Sautéed": "翻炒了", "Saut\\xE9ed": "翻炒了",
	"Thought": "思考了", "Worked": "忙活了",
}

func ccApplyDynamicLiteralTranslations(text string) string {
	translated := text
	fastRe := regexp.MustCompile(`Toggle fast mode \((Opus [^)]+?)( only)?\)`)
	translated = fastRe.ReplaceAllStringFunc(translated, func(m string) string {
		sub := fastRe.FindStringSubmatch(m)
		if sub[2] != "" {
			return "切换快速模式（仅 " + sub[1] + "）"
		}
		return "切换快速模式（" + sub[1] + "）"
	})
	verbRe := regexp.MustCompile(`\b(Baked|Brewed|Churned|Cogitated|Cooked|Crunched|Sautéed|Saut\\xE9ed|Thought|Worked) for \$\{`)
	translated = verbRe.ReplaceAllStringFunc(translated, func(m string) string {
		sub := verbRe.FindStringSubmatch(m)
		return ccStatusVerbs[sub[1]] + " ${"
	})
	translated = strings.ReplaceAll(translated, "ctrl+o to expand", "按 ctrl+o 展开")
	shellRe := regexp.MustCompile(`(\$\{[^}]+\}|\d+) shell(s)? still running`)
	translated = shellRe.ReplaceAllString(translated, "$1 个 shell 仍在运行")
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
	text = regexp.MustCompile(`\\(?:\r\n|\r|\n)`).ReplaceAllString(text, "")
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
	if rule.SkipPatch == nil {
		return false
	}
	switch v := rule.SkipPatch.(type) {
	case bool:
		return v
	case string:
		return v == "model-prompt-contract"
	}
	return false
}
