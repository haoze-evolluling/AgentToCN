package patcher

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
)

func ccLoadTranslationRules(patchesFS fs.FS) ([]ccTranslationRule, error) {
	const name = ccPluginRoot + "/cli-translations.json"
	data, err := fs.ReadFile(patchesFS, name)
	if err != nil {
		return nil, err
	}
	var rules []ccTranslationRule
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte("\ufeff")), &rules); err != nil {
		return nil, fmt.Errorf("解析 %s 失败: %w", name, err)
	}
	rules = slices.DeleteFunc(rules, ccShouldSkipTranslationRule)
	for _, rule := range rules {
		if strings.Contains(rule.En, "…") {
			rules = append(rules, ccTranslationRule{En: strings.ReplaceAll(rule.En, "…", "\\u2026"), Zh: rule.Zh})
		}
	}
	rules = append(rules, ccSpecialLiteralTranslations...)
	rules = append(rules, ccSpecialSplitLiteralTranslations...)
	// 同长度的规则按原始词表顺序匹配。
	sort.SliceStable(rules, func(i, j int) bool { return len(rules[i].En) > len(rules[j].En) })
	return rules, nil
}

func ccApplyTranslationRules(s string, rules []ccTranslationRule) (string, int) {
	count := 0
	// 先处理 minifier 把单引号拆成 "foo","'","bar" 的高风险字面量。
	for _, rule := range rules {
		if rule.En == rule.Zh || !strings.Contains(rule.En, "'") {
			continue
		}
		parts := ccSplitApostropheLiteral(rule.En)
		quoted := make([]string, len(parts))
		for i, part := range parts {
			quoted[i] = regexp.QuoteMeta(ccJSStringify(part))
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
	changed := false
	for i := range literals {
		lit := &literals[i]
		if lit.translateDynamic() {
			changed = true
			count++
		}
		lit.protected = ccIsProtectedErrorLiteral(*lit)
	}
	for _, rule := range rules {
		if rule.En == rule.Zh {
			continue
		}
		singleEn := ccSingleQuoteEscaper.Replace(rule.En)
		singleZh := ccSingleQuoteEscaper.Replace(strings.ReplaceAll(rule.Zh, "\\", "\\\\"))
		hit := false
		for i := range literals {
			lit := &literals[i]
			if lit.protected || ccIsProtectedProtocolLiteral(*lit) {
				continue
			}
			en, zh := rule.En, rule.Zh
			if lit.quote == '\'' {
				en, zh = singleEn, singleZh
			}
			if lit.replace(en, zh) {
				hit = true
			}
		}
		if hit {
			count++
			changed = true
		}
	}
	if !changed {
		return s, count
	}
	var sb strings.Builder
	sb.Grow(len(s))
	cursor := 0
	for _, lit := range literals {
		sb.WriteString(s[cursor : lit.start+1])
		sb.WriteString(lit.text)
		sb.WriteByte(lit.quote)
		cursor = lit.end
	}
	sb.WriteString(s[cursor:])
	return sb.String(), count
}

var ccVersionComment = regexp.MustCompile("(?m)^// Version: (.+)$")

func ccReadVersionComment(text string) string {
	m := ccVersionComment.FindStringSubmatch(text)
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
func ccValidateSyntax(original, patched string, logFn func(string)) bool {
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
		cmd := hiddenCmd(nodePath, "--check", tmpPath)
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

func ccPatchNpmCLI(corePath string, patchesFS fs.FS, logFn func(string)) {
	logFn("[*] 正在修补 npm 版 cli.js 硬编码界面文案...")
	status, count := ccPatchCLIFile(corePath, patchesFS, logFn)
	switch status {
	case "ok":
		logFn(fmt.Sprintf("    [+] 已修补 cli.js（%d 处硬编码文字）", count))
	case "partial":
		logFn(fmt.Sprintf("    [!] 已修补 cli.js（%d 处），当前版本仍有少量未覆盖文案", count))
	case "validation-failed":
		logFn("    [!] cli.js 补丁未通过语法校验，已保持原样（插件与中文设置仍生效）。")
		return
	default:
		logFn("    [!] cli.js 补丁未完成，CLI 保持原样可用。")
		return
	}
	data, err := os.ReadFile(corePath)
	if err == nil {
		if version := ccReadVersionComment(string(data)); version != "" {
			_ = os.WriteFile(filepath.Join(claudeCodePluginDir(), ".patched-version"), []byte(version+"|go"), 0644)
		}
	}
}

func ccOriginalCLI(cliFile, current string, logFn func(string)) string {
	path := cliFile + ".zh-cn-backup"
	backup, readErr := os.ReadFile(path)
	if readErr == nil {
		version := ccReadVersionComment(current)
		if version != "" && ccReadVersionComment(string(backup)) == version {
			return string(backup)
		}
	}
	if ccLooksPatched(current) {
		if readErr == nil {
			logFn("    [!] 备份缺失或版本不匹配，将在当前文件上增量修补。")
		}
		return current
	}
	if err := os.WriteFile(path, []byte(current), 0644); err != nil {
		action := "创建"
		if readErr == nil {
			action = "刷新"
		}
		logFn(fmt.Sprintf("    [!] %s cli.js 备份失败: %v", action, err))
	} else if readErr != nil {
		logFn(fmt.Sprintf("    [+] 已备份原始 cli.js：%s", path))
	}
	return current
}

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
	original := ccOriginalCLI(cliFile, currentContent, logFn)
	rules, err := ccLoadTranslationRules(patchesFS)
	if err != nil {
		logFn(fmt.Sprintf("    [!] 读取翻译表失败: %v", err))
		return "error", 0
	}
	patcher := &ccPatcher{s: original, logFn: logFn}
	patcher.applyStructuralPatches()
	s, count := ccApplyTranslationRules(patcher.s, rules)
	count += patcher.count

	if s == currentContent {
		return ccResidueStatus(s), 0
	}
	if !ccValidateSyntax(original, s, logFn) {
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
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if info, err := os.Stat(path); err == nil {
		_ = os.Chmod(tmpPath, info.Mode())
	}
	rollback := path + ".zh-cn-swap-backup"
	if err := os.Rename(path, rollback); err == nil {
		if err := os.Rename(tmpPath, path); err != nil {
			_ = os.Rename(rollback, path)
			return err
		}
		_ = os.Remove(rollback)
		return nil
	}
	return os.Rename(tmpPath, path)
}
