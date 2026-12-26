package patcher

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
)

func ccLoadTranslationRules(patchesFS fs.FS, name string) ([]ccTranslationRule, error) {
	data, err := fs.ReadFile(patchesFS, name)
	if err != nil {
		return nil, err
	}
	data = []byte(strings.TrimPrefix(string(data), "\ufeff"))
	var rules []ccTranslationRule
	if err := json.Unmarshal(data, &rules); err != nil {
		return nil, fmt.Errorf("解析 %s 失败: %w", name, err)
	}
	return rules, nil
}

// ccApplyTranslationRules 对源码执行逐条字面量翻译，返回新源码与替换计数。
func ccApplyTranslationRules(s string, baseRules []ccTranslationRule) (string, int) {
	count := 0
	var escapedEllipsis []ccTranslationRule
	for _, rule := range baseRules {
		if strings.Contains(rule.En, "…") {
			escapedEllipsis = append(escapedEllipsis, ccTranslationRule{
				En: strings.ReplaceAll(rule.En, "…", `\u2026`), Zh: rule.Zh,
			})
		}
	}
	translationRules := make([]ccTranslationRule, 0, len(baseRules)+len(escapedEllipsis)+len(ccSpecialLiteralTranslations)+len(ccSpecialSplitLiteralTranslations))
	translationRules = append(translationRules, baseRules...)
	translationRules = append(translationRules, escapedEllipsis...)
	translationRules = append(translationRules, ccSpecialLiteralTranslations...)
	translationRules = append(translationRules, ccSpecialSplitLiteralTranslations...)
	sort.SliceStable(translationRules, func(i, j int) bool {
		return len(translationRules[i].En) > len(translationRules[j].En)
	})

	// 先处理 minifier 把单引号拆成 "foo","'","bar" 的高风险字面量。
	for _, rule := range translationRules {
		if rule.En == rule.Zh || !strings.Contains(rule.En, "'") {
			continue
		}
		parts := ccSplitApostropheLiteral(rule.En)
		if len(parts) == 1 {
			continue
		}
		quoted := make([]string, len(parts))
		for i, part := range parts {
			quoted[i] = ccEscapeRegExp(ccJSStringify(part))
		}
		pattern := strings.Join(quoted, `\s*,\s*`)
		re, err := regexp2.Compile(pattern, 0)
		if err != nil {
			continue
		}
		re.MatchTimeout = 5 * time.Second
		hit := false
		out, err := re.ReplaceFunc(s, func(m regexp2.Match) string {
			hit = true
			return ccJSStringify(rule.Zh)
		}, 0, -1)
		if err == nil && hit {
			s = out
			count++
		}
	}

	literals := ccScanStringLiterals(s)
	literalsChanged := false
	for i := range literals {
		lit := &literals[i]
		if lit.quote == '`' {
			if ccTranslateFastModeTemplateLiteral(lit) || ccTranslateSkillPermissionTemplateLiteral(lit) {
				literalsChanged = true
				count++
			}
			continue
		}
		replaced := ccApplyDynamicLiteralTranslations(lit.text)
		if replaced != lit.text {
			lit.text = replaced
			literalsChanged = true
			count++
		}
	}

	protectedErrors := make(map[int]bool)
	for i, lit := range literals {
		if ccIsProtectedErrorLiteral(lit) {
			protectedErrors[i] = true
		}
	}

	for _, rule := range translationRules {
		if rule.En == rule.Zh {
			continue
		}
		hit := false
		for i := range literals {
			lit := &literals[i]
			if ccIsProtectedProtocolLiteral(*lit) || protectedErrors[i] {
				continue
			}
			if lit.quote == '`' {
				if !ccReplaceWholeTemplateLiteral(lit, rule.En, rule.Zh) {
					if !ccReplaceTemplateLiteralTextParts(lit.parts, rule.En, rule.Zh) {
						continue
					}
					var sb strings.Builder
					for _, part := range lit.parts {
						sb.WriteString(part.value)
					}
					lit.text = sb.String()
				}
				hit = true
				literalsChanged = true
				continue
			}
			needle := rule.En
			replacementText := rule.Zh
			if lit.quote == '\'' {
				needle = ccEscapeSingleQuotedLiteralNeedleContent(rule.En)
				replacementText = ccEscapeSingleQuotedLiteralContent(rule.Zh)
			}
			if !strings.Contains(lit.text, needle) {
				continue
			}
			replaced := ccReplaceLiteralText(lit.text, needle, replacementText)
			if replaced == lit.text {
				continue
			}
			lit.text = replaced
			hit = true
			literalsChanged = true
		}
		if hit {
			count++
		}
	}

	if literalsChanged {
		var sb strings.Builder
		cursor := 0
		for _, lit := range literals {
			sb.WriteString(s[cursor : lit.start+1])
			sb.WriteString(lit.text)
			sb.WriteByte(lit.quote)
			cursor = lit.end
		}
		sb.WriteString(s[cursor:])
		s = sb.String()
	}
	return s, count
}

func ccReadVersionComment(text string) string {
	re := regexp.MustCompile(`(?m)^// Version: (.+)$`)
	m := re.FindStringSubmatch(text)
	if len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func ccLooksPatched(text string) bool {
	return strings.Contains(text, ccPatchedTraceProbe1) ||
		strings.Contains(text, ccPatchedTraceProbe2) ||
		strings.Contains(text, ccPatchedTraceProbe3)
}

func ccResidueStatus(text string) string {
	for _, probe := range []string{
		"Quick safety check",
		"This command requires approval",
		"Use /btw to ask a quick side question without interrupting Claude's current work",
	} {
		if strings.Contains(text, probe) {
			return "partial"
		}
	}
	return "ok"
}

// ccValidateSyntax 在 Node 可用时校验补丁结果是否为合法 JS；原文本身不可解析时跳过校验。
func ccValidateSyntax(original, patched, cliFile string, logFn func(string)) bool {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		logFn("    [!] 未找到 Node.js，跳过 cli.js 语法校验。")
		return true
	}
	check := func(text string) bool {
		tmp, err := os.CreateTemp("", "cczh-syntax-*.mjs")
		if err != nil {
			return false
		}
		tmpPath := tmp.Name()
		defer os.Remove(tmpPath)
		if _, err := tmp.WriteString(text); err != nil {
			tmp.Close()
			return false
		}
		tmp.Close()
		cmd := exec.Command(nodePath, "--check", tmpPath)
		return cmd.Run() == nil
	}
	if !check(original) {
		logFn("    [*] 原文不是 Node 可解析的 JS（如原生提取产物），跳过语法校验。")
		return true
	}
	if check(patched) {
		return true
	}
	logFn("    [!] 补丁结果未通过 JS 语法校验，已放弃写入，CLI 保持原样可用。")
	return false
}

// ccPatchCLIFile 对 npm 版 cli.js 应用中文补丁，返回状态（ok/partial/noop/validation-failed/error）与替换计数。
func ccPatchCLIFile(cliFile string, patchesFS fs.FS, logFn func(string)) (string, int) {
	if logFn == nil {
		logFn = func(string) {}
	}
	current, err := os.ReadFile(cliFile)
	if err != nil {
		logFn(fmt.Sprintf("    [!] 读取 cli.js 失败: %v", err))
		return "error", 0
	}
	currentContent := string(current)
	original := currentContent
	backupFile := cliFile + ".zh-cn-backup"

	currentVersion := ccReadVersionComment(currentContent)
	if backupData, err := os.ReadFile(backupFile); err == nil {
		backupContent := string(backupData)
		if currentVersion != "" && ccReadVersionComment(backupContent) == currentVersion {
			original = backupContent
		} else if !ccLooksPatched(currentContent) {
			if err := os.WriteFile(backupFile, current, 0644); err != nil {
				logFn(fmt.Sprintf("    [!] 刷新 cli.js 备份失败: %v", err))
			}
			original = currentContent
		} else {
			logFn("    [!] 备份缺失或版本不匹配，将在当前文件上增量修补。")
			original = currentContent
		}
	} else if !ccLooksPatched(currentContent) {
		if err := os.WriteFile(backupFile, current, 0644); err != nil {
			logFn(fmt.Sprintf("    [!] 创建 cli.js 备份失败: %v", err))
		} else {
			logFn(fmt.Sprintf("    [+] 已备份原始 cli.js：%s", backupFile))
		}
	}

	baseRules, err := ccLoadTranslationRules(patchesFS, "claude-code/cli-translations.json")
	if err != nil {
		logFn(fmt.Sprintf("    [!] 读取翻译表失败: %v", err))
		return "error", 0
	}
	filtered := make([]ccTranslationRule, 0, len(baseRules))
	for _, rule := range baseRules {
		if !ccShouldSkipTranslationRule(rule) {
			filtered = append(filtered, rule)
		}
	}

	patcher := &ccPatcher{s: original, logFn: logFn}
	patcher.applyStructuralPatches()
	s, count := ccApplyTranslationRules(patcher.s, filtered)
	count += patcher.count

	if s == currentContent {
		return ccResidueStatus(s), 0
	}
	if !ccValidateSyntax(original, s, cliFile, logFn) {
		return "validation-failed", 0
	}
	if err := ccAtomicWriteFile(cliFile, []byte(s)); err != nil {
		logFn(fmt.Sprintf("    [!] 写入 cli.js 失败: %v", err))
		return "error", 0
	}
	return ccResidueStatus(s), count
}

func ccAtomicWriteFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".cczh-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if info, err := os.Stat(path); err == nil {
		_ = os.Chmod(tmpPath, info.Mode())
	}
	rollback := path + ".zh-cn-swap-backup"
	if err := os.Rename(path, rollback); err == nil {
		if err := os.Rename(tmpPath, path); err != nil {
			_ = os.Rename(rollback, path)
			os.Remove(tmpPath)
			return err
		}
		_ = os.Remove(rollback)
		return nil
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
}
