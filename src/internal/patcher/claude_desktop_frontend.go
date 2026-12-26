package patcher

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
)

// 本文件移植 javaht/claude-desktop-zh-cn 的前端 JS 补丁：语言白名单、硬编码文案、
// 反向/动态层、斜杠命令菜单、语言显示名与运行时本地化覆盖层。

const cdDisplayNamesPatch = `;(()=>{const e=Intl.DisplayNames&&Intl.DisplayNames.prototype;if(!e||e.__claudeZhLabelPatch)return;const n=e.of;e.of=function(e){const t=String(e);return t==="zh-CN"||t==="zh-Hans"?"简体中文":t==="zh-HK"?"繁體中文（香港）":t==="zh-TW"?"繁體中文（台灣）":t==="zh-Hant"?"繁體中文":n.call(this,e)},Object.defineProperty(e,"__claudeZhLabelPatch",{value:!0})})();`

const cdRuntimeFileName = "claude-zh-runtime.js"
const cdRuntimeImport = `from "./claude-zh-runtime.js"`
const cdRuntimeMarker = "// Claude Desktop localization runtime"

func cdRuneIndexToByte(s string, runeIdx int) int {
	if runeIdx <= 0 {
		return 0
	}
	count := 0
	for i := range s {
		if count == runeIdx {
			return i
		}
		count++
	}
	return len(s)
}

func cdFindAllMatches(re *regexp2.Regexp, text string) []regexp2.Match {
	var out []regexp2.Match
	m, err := re.FindStringMatch(text)
	for err == nil && m != nil {
		out = append(out, *m)
		m, err = re.FindNextMatch(m)
	}
	return out
}

func cdCompileRegexp2(pattern string) (*regexp2.Regexp, error) {
	re, err := regexp2.Compile(pattern, 0)
	if err != nil {
		return nil, err
	}
	re.MatchTimeout = 5 * time.Second
	return re, nil
}

func cdRegexUnescape(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			sb.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 'n':
			sb.WriteByte('\n')
		case 'r':
			sb.WriteByte('\r')
		case 't':
			sb.WriteByte('\t')
		case '\\':
			sb.WriteByte('\\')
		case '"':
			sb.WriteByte('"')
		case '\'':
			sb.WriteByte('\'')
		case '/':
			sb.WriteByte('/')
		case 'x':
			if i+2 < len(s) {
				if v, err := strconv.ParseInt(s[i+1:i+3], 16, 32); err == nil {
					sb.WriteRune(rune(v))
					i += 2
					continue
				}
			}
			sb.WriteByte('x')
		case 'u':
			if i+4 < len(s) {
				if v, err := strconv.ParseInt(s[i+1:i+5], 16, 32); err == nil {
					sb.WriteRune(rune(v))
					i += 4
					continue
				}
			}
			sb.WriteByte('u')
		default:
			sb.WriteByte(s[i])
		}
	}
	return sb.String()
}

func cdWriteFrontendFile(path string, data []byte, resourcesDir string, backupSet *cdBackupSet, logFn func(string)) error {
	if backupSet != nil {
		rel, err := filepath.Rel(resourcesDir, path)
		if err == nil && !strings.HasPrefix(rel, "..") {
			if err := backupSet.backupResourceFile(filepath.ToSlash(rel)); err != nil {
				return err
			}
		}
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return err
	}
	return nil
}

// cdPatchFrontendTree 对 ion-dist 目录（或解包后的 ion-dist.asar 目录）执行前端汉化。
func cdPatchFrontendTree(ionDistRoot, resourcesDir string, patchesFS fs.FS, backupSet *cdBackupSet, logFn func(string)) error {
	assetsDir := cdResolveFrontendAssetsDirInTree(ionDistRoot)
	if assetsDir == "" {
		return fmt.Errorf("未找到前端 JS bundle：%s", ionDistRoot)
	}
	rules, err := cdLoadHardcodedRules(patchesFS)
	if err != nil {
		return fmt.Errorf("读取前端硬编码词表失败: %w", err)
	}
	ac := cdBuildAC(rules)
	guard, err := cdBuildDefaultGuard(patchesFS)
	if err != nil {
		return fmt.Errorf("读取前端词库失败: %w", err)
	}
	reversePayload, err := cdReadPatchFile(patchesFS, "reverse-zh-CN.js")
	if err != nil {
		return err
	}
	if !strings.Contains(string(reversePayload), "g.__claudeZhReverseLocaleLayer=1") {
		return fmt.Errorf("反向还原层资源无效（缺少注入标记）")
	}
	dynamicPayload, err := cdReadPatchFile(patchesFS, "dynamic-zh-CN.js")
	if err != nil {
		return err
	}
	if !strings.Contains(string(dynamicPayload), "g.__claudeZhDynamicLayer=1") {
		return fmt.Errorf("运行时动态补译层资源无效（缺少注入标记）")
	}

	entries, err := os.ReadDir(assetsDir)
	if err != nil {
		return fmt.Errorf("读取前端资源目录失败: %w", err)
	}
	var jsFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".js") {
			jsFiles = append(jsFiles, entry.Name())
		}
	}
	sort.Strings(jsFiles)

	langListRe := regexp.MustCompile(cdLanguageListPattern)
	langReplacement := cdBaseLanguageList + `,"` + cdLang + `"]`
	reverseChunkRe := regexp.MustCompile(`^shared-0-.*\.js$`)
	whitelistAnchor := `"en-US","de-DE","fr-FR","ko-KR","ja-JP"`

	type slashCandidate struct {
		path string
		text string
	}
	var slashCandidates []slashCandidate
	slashProfile, slashLabels, slashErr := cdLoadSlashConfig(patchesFS)
	var slashRe *regexp2.Regexp
	if slashErr == nil {
		slashRe, _ = cdCompileRegexp2(slashProfile.ModulePattern)
	}

	localeConfig, localeErr := cdLoadLocaleRuntimeConfig(patchesFS, rules)
	var runtimeRe *regexp2.Regexp
	if localeErr == nil {
		runtimeRe, _ = cdCompileRegexp2(localeConfig.Filter)
	}

	runtimeCandidates := map[string]string{}
	var displayTargets []string
	displayAlready := map[string]bool{}
	reverseInstalled := false
	dynamicInstalled := false
	hardcodedTotal := 0
	hardcodedFiles := 0

	for _, name := range jsFiles {
		path := filepath.Join(assetsDir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := strings.TrimPrefix(string(data), "\ufeff")
		cur := text
		dirty := false

		if strings.Contains(cur, whitelistAnchor) && langListRe.MatchString(cur) {
			updated := langListRe.ReplaceAllString(cur, langReplacement)
			if updated != cur {
				cur = updated
				dirty = true
			}
		}

		if name != cdRuntimeFileName {
			patched, count := cdPatchHardcodedText(cur, ac, guard)
			if count > 0 && patched != cur {
				cur = patched
				dirty = true
				hardcodedTotal += count
				hardcodedFiles++
			}
		}

		if slashRe != nil {
			if ok, _ := slashRe.MatchString(cur); ok {
				slashCandidates = append(slashCandidates, slashCandidate{path: path, text: cur})
			}
		}
		if name == cdRuntimeFileName || (runtimeRe != nil && func() bool { ok, _ := runtimeRe.MatchString(cur); return ok }()) {
			runtimeCandidates[name] = cur
		}

		if strings.Contains(cur, "__claudeZhLabelPatch") {
			displayAlready[path] = true
		} else if strings.Contains(cur, "Intl.DisplayNames") {
			displayTargets = append(displayTargets, path)
		}

		if reverseChunkRe.MatchString(name) {
			if strings.Contains(cur, "g.__claudeZhReverseLocaleLayer=1") {
				reverseInstalled = true
			} else {
				cur = strings.TrimRight(cur, " \t\r\n") + "\n" + string(reversePayload)
				dirty = true
			}
			if strings.Contains(cur, "g.__claudeZhDynamicLayer=1") {
				dynamicInstalled = true
			} else {
				cur = strings.TrimRight(cur, " \t\r\n") + "\n" + string(dynamicPayload)
				dirty = true
			}
		}

		if dirty && cur != text {
			if err := cdWriteFrontendFile(path, []byte(cur), resourcesDir, backupSet, logFn); err != nil {
				return err
			}
		}
	}

	if hardcodedFiles > 0 {
		logFn(fmt.Sprintf("    [+] 已汉化前端硬编码文案：%d 个文件，共 %d 处替换。", hardcodedFiles, hardcodedTotal))
	}
	if reverseInstalled || dynamicInstalled {
		logFn("    [OK] 反向还原层与动态补译层已就绪。")
	}

	// 斜杠命令菜单
	if slashErr != nil {
		logFn(fmt.Sprintf("    [!] 跳过斜杠命令菜单汉化: %v", slashErr))
	} else if len(slashCandidates) != 1 {
		logFn("    [!] 跳过斜杠命令菜单汉化：未唯一定位菜单组件。")
	} else {
		candidate := slashCandidates[0]
		updated, status, err := cdConvertSlashCommandMenuText(candidate.text, slashProfile, slashLabels)
		if err != nil {
			logFn(fmt.Sprintf("    [!] 跳过斜杠命令菜单汉化: %v", err))
		} else if status == "already" {
			logFn("    [OK] 斜杠命令菜单已包含中文说明。")
		} else if err := cdWriteFrontendFile(candidate.path, []byte(updated), resourcesDir, backupSet, logFn); err != nil {
			return err
		} else {
			logFn(fmt.Sprintf("    [+] 已汉化斜杠命令菜单：%s", filepath.Base(candidate.path)))
		}
	}

	// 语言显示名
	for _, path := range displayTargets {
		if displayAlready[path] {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := strings.TrimPrefix(string(data), "\ufeff")
		if strings.Contains(text, "__claudeZhLabelPatch") {
			continue
		}
		if err := cdWriteFrontendFile(path, []byte(text+cdDisplayNamesPatch), resourcesDir, backupSet, logFn); err != nil {
			return err
		}
		logFn(fmt.Sprintf("    [+] 已修补语言显示名：%s", filepath.Base(path)))
	}

	// 运行时本地化覆盖层
	if localeErr != nil {
		logFn(fmt.Sprintf("    [!] 跳过运行时本地化覆盖层: %v", localeErr))
	} else {
		overlays, err := cdBuildLocaleOverlays(runtimeCandidates, localeConfig)
		if err != nil {
			logFn(fmt.Sprintf("    [!] 跳过运行时本地化覆盖层: %v", err))
		} else {
			names := make([]string, 0, len(overlays))
			for name := range overlays {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				path := filepath.Join(assetsDir, name)
				if name != cdRuntimeFileName {
					if err := cdWriteFrontendFile(path, []byte(overlays[name]), resourcesDir, backupSet, logFn); err != nil {
						return err
					}
				} else {
					if err := os.WriteFile(path, []byte(overlays[name]), 0644); err != nil {
						return err
					}
				}
			}
			logFn(fmt.Sprintf("    [+] 运行时本地化覆盖层已更新 %d 个 JS 文件。", len(overlays)))
		}
	}
	return nil
}

// ---- 斜杠命令菜单 ----

type cdSlashProfile struct {
	Marker        string `json:"marker"`
	ModulePattern string `json:"module_pattern"`
	AnchorPattern string `json:"anchor_pattern"`
	Replacement   string `json:"replacement"`
	Suffix        string `json:"suffix"`
}

func cdLoadSlashConfig(patchesFS fs.FS) (cdSlashProfile, map[string]string, error) {
	var profile cdSlashProfile
	data, err := cdReadPatchFile(patchesFS, "slash-command-menu-patch.json")
	if err != nil {
		return profile, nil, err
	}
	if err := json.Unmarshal(data, &profile); err != nil {
		return profile, nil, err
	}
	glossData, err := cdReadPatchFile(patchesFS, "slash-command-glosses.json")
	if err != nil {
		return profile, nil, err
	}
	var catalogs map[string]map[string]string
	if err := json.Unmarshal(glossData, &catalogs); err != nil {
		return profile, nil, err
	}
	labels, ok := catalogs[cdLang]
	if !ok || len(labels) == 0 {
		return profile, nil, fmt.Errorf("不支持的斜杠命令词表语言: %s", cdLang)
	}
	return profile, labels, nil
}

func cdSlashGlossReplacement(m regexp2.Match, profile cdSlashProfile, patched bool) string {
	original := m.String()
	if idx := strings.Index(original, ":"); idx >= 0 {
		original = strings.TrimLeft(original[idx+1:], " \t\r\n")
	}
	if patched && len(original) > 0 {
		original = original[1:]
	}
	values := map[string]string{
		"__ORIGINAL__": original,
		"__ITEM__":     m.GroupByNumber(3).String(),
		"__JSX__":      m.GroupByNumber(1).String(),
	}
	return regexp.MustCompile(`__ORIGINAL__|__ITEM__|__JSX__`).ReplaceAllStringFunc(profile.Replacement, func(token string) string {
		return values[token]
	})
}

func cdConvertSlashCommandMenuText(text string, profile cdSlashProfile, labels map[string]string) (string, string, error) {
	moduleRe, err := cdCompileRegexp2(profile.ModulePattern)
	if err != nil {
		return text, "", err
	}
	if ok, _ := moduleRe.MatchString(text); !ok {
		return text, "", fmt.Errorf("未找到 SlashCommandMenuPopupBody 导出")
	}
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	ordered := make(map[string]string, len(keys))
	for _, k := range keys {
		ordered[k] = labels[k]
	}
	encodedBytes, err := cdMarshalCompact(ordered)
	if err != nil {
		return text, "", err
	}
	encoded := strings.ReplaceAll(string(encodedBytes), "\u2028", `\u2028`)
	encoded = strings.ReplaceAll(encoded, "\u2029", `\u2029`)
	marker := profile.Marker
	suffix := "\n" + marker + strings.ReplaceAll(profile.Suffix, "__LABELS__", encoded)

	if strings.Contains(text, marker) {
		separator := "\n" + marker
		if strings.Count(text, marker) != 1 || !strings.Contains(text, separator) {
			return text, "", fmt.Errorf("斜杠命令标记不唯一")
		}
		index := strings.Index(text, separator)
		body := text[:index]
		tail := text[index+len(separator):]
		parts := strings.SplitN(profile.Suffix, "__LABELS__", 2)
		if len(parts) != 2 {
			return text, "", fmt.Errorf("斜杠命令后缀模板无效")
		}
		left, right := parts[0], parts[1]
		if !strings.HasPrefix(tail, left) || !strings.HasSuffix(tail, right) || len(tail) < len(left)+len(right) {
			return text, "", fmt.Errorf("无法识别已有斜杠命令辅助函数")
		}
		previousJSON := tail[len(left) : len(tail)-len(right)]
		var previous map[string]string
		if err := json.Unmarshal([]byte(previousJSON), &previous); err != nil {
			return text, "", fmt.Errorf("解析已有斜杠命令词表失败: %w", err)
		}
		pattern := strings.Replace(profile.AnchorPattern, "children:", `children:\[`, 1)
		anchorRe, err := cdCompileRegexp2(pattern)
		if err != nil {
			return text, "", err
		}
		anchors := cdFindAllMatches(anchorRe, body)
		if len(anchors) != 1 {
			return text, "", fmt.Errorf("已有斜杠菜单行缺失或不唯一")
		}
		replacement := cdSlashGlossReplacement(anchors[0], profile, true)
		start := cdRuneIndexToByte(body, anchors[0].Index)
		if start+len(replacement) > len(body) || body[start:start+len(replacement)] != replacement {
			return text, "", fmt.Errorf("已有斜杠菜单行与补丁不匹配")
		}
		same := len(previous) == len(keys)
		if same {
			for _, k := range keys {
				if previous[k] != ordered[k] {
					same = false
					break
				}
			}
		}
		if same {
			return text, "already", nil
		}
		return body + suffix, "updated", nil
	}

	if strings.Contains(text, "__claudeZhSlashGloss") || strings.Contains(text, "__claudeZhSlashLabels") {
		return text, "", fmt.Errorf("斜杠命令辅助函数名已存在")
	}
	anchorRe, err := cdCompileRegexp2(profile.AnchorPattern)
	if err != nil {
		return text, "", err
	}
	anchors := cdFindAllMatches(anchorRe, text)
	if len(anchors) != 1 {
		return text, "", fmt.Errorf("预期恰好一处斜杠菜单标签锚点")
	}
	anchor := anchors[0]
	itemName := anchor.GroupByNumber(3).String()
	skillRe := regexp.MustCompile(regexp.QuoteMeta(itemName) + `\.type\s*===\s*"skill"`)
	if !skillRe.MatchString(text) {
		return text, "", fmt.Errorf("未找到斜杠菜单 skill 行")
	}
	replacement := cdSlashGlossReplacement(anchor, profile, false)
	start := cdRuneIndexToByte(text, anchor.Index)
	end := cdRuneIndexToByte(text, anchor.Index+anchor.Length)
	updated := text[:start] + replacement + text[end:]
	return updated + suffix, "updated", nil
}

// ---- 运行时本地化覆盖层 ----

type cdLocaleHook struct {
	Anchor  string `json:"anchor"`
	Pattern string `json:"pattern"`
	Locale  string `json:"locale"`
}

type cdLocaleRule struct {
	Name        string `json:"name"`
	Anchor      string `json:"anchor"`
	Pattern     string `json:"pattern"`
	Replacement string `json:"replacement"`
	Hook        bool   `json:"hook"`
}

type cdLocaleProfile struct {
	Hooks        []cdLocaleHook `json:"hooks"`
	WindowsRules []cdLocaleRule `json:"windowsRules"`
	Rules        []cdLocaleRule `json:"rules"`
}

type cdLocaleRuntimeConfig struct {
	Profile cdLocaleProfile
	File    string
	Import  string
	Filter  string
	Runtime string
	Helpers []string
}

func cdBuildConfigHelp(rules []cdHardcodedRule) map[string]string {
	byTranslation := map[string]string{}
	ambiguous := map[string]bool{}
	markerRe := regexp.MustCompile("\\\\n|\\*\\*|\\]\\(|`|\\.$")
	for _, rule := range rules {
		source, target := rule.source, rule.target
		if len(source) < 30 || !markerRe.MatchString(source) || !cdCJKRe.MatchString(target) {
			continue
		}
		original := cdRegexUnescape(source)
		translated := cdRegexUnescape(target)
		if ambiguous[translated] {
			continue
		}
		if existing, ok := byTranslation[translated]; ok && existing != original {
			ambiguous[translated] = true
			delete(byTranslation, translated)
		} else {
			byTranslation[translated] = original
		}
	}
	return byTranslation
}

func cdLoadLocaleRuntimeConfig(patchesFS fs.FS, rules []cdHardcodedRule) (*cdLocaleRuntimeConfig, error) {
	profileData, err := cdReadPatchFile(patchesFS, "frontend-locale-patches.json")
	if err != nil {
		return nil, err
	}
	var profile cdLocaleProfile
	if err := json.Unmarshal(profileData, &profile); err != nil {
		return nil, err
	}
	profile.Rules = append(profile.Rules, profile.WindowsRules...)

	catalogData, err := cdReadPatchFile(patchesFS, "frontend-runtime-zh.json")
	if err != nil {
		return nil, err
	}
	var catalogs map[string]map[string]any
	if err := json.Unmarshal(catalogData, &catalogs); err != nil {
		return nil, err
	}
	texts, ok := catalogs[cdLang]
	if !ok {
		return nil, fmt.Errorf("frontend-runtime-zh.json 缺少 %s", cdLang)
	}
	texts["aliases"] = []string{"zh-cn", "zh-hans", "zh"}
	texts["configHelp"] = cdBuildConfigHelp(rules)
	encodedBytes, err := cdMarshalCompact(texts)
	if err != nil {
		return nil, err
	}
	encoded := strings.ReplaceAll(string(encodedBytes), "\u2028", `\u2028`)
	encoded = strings.ReplaceAll(encoded, "\u2029", `\u2029`)

	templateData, err := cdReadPatchFile(patchesFS, "frontend-locale-runtime.js")
	if err != nil {
		return nil, err
	}
	template := string(templateData)
	runtimeText := strings.ReplaceAll(template, "__CLAUDE_ZH_TEXT__", encoded)

	var anchors []string
	for _, hook := range profile.Hooks {
		anchors = append(anchors, regexp.QuoteMeta(hook.Anchor))
	}
	for _, rule := range profile.Rules {
		anchors = append(anchors, regexp.QuoteMeta(rule.Anchor))
	}
	anchors = append(anchors, regexp.QuoteMeta(cdRuntimeImport))
	filter := strings.Join(anchors, "|")

	helperRe := regexp.MustCompile(`(?m)^export function (\w+)\(`)
	var helpers []string
	for _, m := range helperRe.FindAllStringSubmatch(template, -1) {
		helpers = append(helpers, m[1])
	}
	return &cdLocaleRuntimeConfig{
		Profile: profile,
		File:    cdRuntimeFileName,
		Import:  cdRuntimeImport,
		Filter:  filter,
		Runtime: runtimeText,
		Helpers: helpers,
	}, nil
}

func cdBuildLocaleOverlays(bundles map[string]string, config *cdLocaleRuntimeConfig) (map[string]string, error) {
	overlays := map[string]string{}
	runtimeName := config.File
	if existing, ok := bundles[runtimeName]; ok && !strings.HasPrefix(existing, cdRuntimeMarker) {
		return overlays, fmt.Errorf("%s 已存在且不是本工具生成，跳过", runtimeName)
	}

	type hookCandidate struct {
		module string
		symbol string
		locale string
	}
	var hooks []hookCandidate
	bundleNames := make([]string, 0, len(bundles))
	for name := range bundles {
		bundleNames = append(bundleNames, name)
	}
	sort.Strings(bundleNames)

	for _, spec := range config.Profile.Hooks {
		pattern := strings.ReplaceAll(spec.Pattern, "<id>", `[$A-Za-z_][$0-9A-Za-z_]*`)
		re, err := cdCompileRegexp2(pattern)
		if err != nil {
			continue
		}
		var candidates []hookCandidate
		for _, name := range bundleNames {
			text := bundles[name]
			if !strings.Contains(text, spec.Anchor) {
				continue
			}
			hits := cdFindAllMatches(re, text)
			if len(hits) != 1 {
				continue
			}
			symbol := hits[0].GroupByName("hook").String()
			exportRe := regexp.MustCompile(`\bexport\s*\{([^{}]+)\}`)
			var exportParts []string
			for _, m := range exportRe.FindAllStringSubmatch(text, -1) {
				exportParts = append(exportParts, m[1])
			}
			exports := strings.Join(exportParts, ",")
			symbolRe, err := cdCompileRegexp2(`(?:^|,)\s*` + regexp.QuoteMeta(symbol) + `(?:\s+as\s+([\w$]+))?\s*(?=,|$)`)
			if err != nil {
				continue
			}
			symbolMatches := cdFindAllMatches(symbolRe, exports)
			if len(symbolMatches) != 1 {
				continue
			}
			if alias := symbolMatches[0].GroupByNumber(1).String(); alias != "" {
				symbol = alias
			}
			candidates = append(candidates, hookCandidate{module: name, symbol: symbol, locale: spec.Locale})
		}
		if len(candidates) == 1 {
			hooks = append(hooks, candidates[0])
		}
	}

	type compiledRule struct {
		spec cdLocaleRule
		re   *regexp2.Regexp
	}
	var rules []compiledRule
	for _, rule := range config.Profile.Rules {
		pattern := strings.ReplaceAll(rule.Pattern, "<id>", `[$A-Za-z_][$0-9A-Za-z_]*`)
		re, err := cdCompileRegexp2(pattern)
		if err != nil {
			continue
		}
		rules = append(rules, compiledRule{spec: rule, re: re})
	}

	hasRuntime := false
	importRe := regexp.MustCompile(`\}\s*from\s*["']\./([\w.-]+\.js)["']`)
	placeholderRe := regexp.MustCompile(`@@(\w+)@@`)
	for _, name := range bundleNames {
		text := bundles[name]
		if strings.Contains(text, config.Import) {
			hasRuntime = true
			continue
		}
		if name == runtimeName || cdIsReleaseNotesBundle(text) {
			continue
		}
		importNames := map[string]bool{}
		for _, m := range importRe.FindAllStringSubmatch(text, -1) {
			importNames[m[1]] = true
		}
		var hook *hookCandidate
		for i := range hooks {
			if importNames[hooks[i].module] {
				hook = &hooks[i]
				break
			}
		}
		var replacements []string
		needsHook := false
		for _, rule := range rules {
			if !strings.Contains(text, rule.spec.Anchor) || (rule.spec.Hook && hook == nil) {
				continue
			}
			hits := cdFindAllMatches(rule.re, text)
			if len(hits) != 1 {
				continue
			}
			match := hits[0]
			replacement := placeholderRe.ReplaceAllStringFunc(rule.spec.Replacement, func(token string) string {
				groupName := token[2 : len(token)-2]
				if g := match.GroupByName(groupName); g != nil {
					return g.String()
				}
				return ""
			})
			start := cdRuneIndexToByte(text, match.Index)
			end := cdRuneIndexToByte(text, match.Index+match.Length)
			text = text[:start] + replacement + text[end:]
			replacements = append(replacements, rule.spec.Replacement)
			needsHook = needsHook || rule.spec.Hook
		}
		if len(replacements) == 0 {
			continue
		}
		prelude := ""
		if needsHook && hook != nil {
			prelude += fmt.Sprintf(`import {%s as claudeZhUpstreamLocale} from "./%s";`+"\n", hook.symbol, hook.module)
			prelude += fmt.Sprintf("function claudeZhReadLocale(){return claudeZhUpstreamLocale()%s??globalThis.document?.documentElement.lang;}\n", hook.locale)
		}
		used := strings.Join(replacements, "")
		if strings.Contains(used, "claudeZhGatewayLabel") {
			prelude += "function claudeZhGatewayLabel(){return claudeZhProviderName(claudeZhReadLocale(),\"gateway\");}\n"
		}
		used = prelude + used
		var usedHelpers []string
		for _, helper := range config.Helpers {
			if strings.Contains(used, helper+"(") {
				usedHelpers = append(usedHelpers, helper)
			}
		}
		overlays[name] = "import {" + strings.Join(usedHelpers, ",") + "} " + config.Import + ";\n" + prelude + text
		hasRuntime = true
	}
	if hasRuntime && bundles[runtimeName] != config.Runtime {
		overlays[runtimeName] = config.Runtime
	}
	return overlays, nil
}
