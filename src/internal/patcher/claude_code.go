package patcher

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	ccPluginDirName    = "claude-code-zh-cn"
	ccOfficialPluginID = "cc-zh-cn@claude-code-zh-cn"
	ccOwnedCommandText = "This command is handled by the claude-code-zh-cn UserPromptSubmit hook"
)

func claudeUserHome() string {
	if home := os.Getenv("USERPROFILE"); home != "" {
		return home
	}
	home, _ := os.UserHomeDir()
	return home
}

func claudeConfigDir() string {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return dir
	}
	return filepath.Join(claudeUserHome(), ".claude")
}

func claudeCodePluginDir() string {
	return filepath.Join(claudeConfigDir(), "plugins", ccPluginDirName)
}

func claudeCodeSettingsPath() string {
	return filepath.Join(claudeConfigDir(), "settings.json")
}

// FindClaudeCodeCorePath 探测 Claude Code CLI 的核心文件：npm 版 cli.js、原生 claude.exe 或独立安装的 claude.exe。
func FindClaudeCodeCorePath() string {
	if explicit := os.Getenv("ZH_CN_REAL_CLAUDE"); explicit != "" {
		if fi, err := os.Stat(explicit); err == nil && !fi.IsDir() {
			return explicit
		}
	}
	appData := os.Getenv("APPDATA")
	home := claudeUserHome()
	var npmCandidates []string
	addNpmRoot := func(root string) {
		if root == "" {
			return
		}
		pkg := filepath.Join(root, "node_modules", "@anthropic-ai", "claude-code")
		npmCandidates = append(npmCandidates,
			filepath.Join(pkg, "cli.js"),
			filepath.Join(pkg, "bin", "claude.exe"),
			filepath.Join(pkg, "node_modules", "@anthropic-ai", "claude-code-win32-x64", "claude.exe"),
			filepath.Join(pkg, "node_modules", "@anthropic-ai", "claude-code-win32-arm64", "claude.exe"),
			filepath.Join(root, "node_modules", "@anthropic-ai", "claude-code-win32-x64", "claude.exe"),
			filepath.Join(root, "node_modules", "@anthropic-ai", "claude-code-win32-arm64", "claude.exe"),
		)
	}
	addNpmRoot(filepath.Join(appData, "npm"))
	addNpmRoot(filepath.Join(home, "AppData", "Roaming", "npm"))
	nativeCandidates := []string{
		filepath.Join(home, ".local", "bin", "claude.exe"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "claude", "claude.exe"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "claude-code", "claude.exe"),
	}
	if exe, err := exec.LookPath("claude"); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		lower := strings.ToLower(exe)
		if strings.HasSuffix(lower, ".exe") {
			nativeCandidates = append([]string{exe}, nativeCandidates...)
		} else {
			dir := filepath.Dir(exe)
			npmCandidates = append([]string{
				filepath.Join(dir, "node_modules", "@anthropic-ai", "claude-code", "bin", "claude.exe"),
				filepath.Join(dir, "node_modules", "@anthropic-ai", "claude-code", "cli.js"),
				filepath.Join(dir, "node_modules", "@anthropic-ai", "claude-code-win32-x64", "claude.exe"),
				filepath.Join(dir, "..", "lib", "node_modules", "@anthropic-ai", "claude-code", "bin", "claude.exe"),
				filepath.Join(dir, "..", "lib", "node_modules", "@anthropic-ai", "claude-code", "cli.js"),
			}, npmCandidates...)
		}
	}
	for _, p := range npmCandidates {
		if p == "" {
			continue
		}
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return filepath.Clean(p)
		}
	}
	for _, p := range nativeCandidates {
		if p == "" {
			continue
		}
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return filepath.Clean(p)
		}
	}
	if len(npmCandidates) > 0 {
		return filepath.Clean(npmCandidates[0])
	}
	return ""
}

func isClaudeCodeNpmCLI(corePath string) bool {
	return strings.EqualFold(filepath.Base(corePath), "cli.js")
}

func isClaudeCodeLocalized(corePath string) bool {
	pluginDir := claudeCodePluginDir()
	if fi, err := os.Stat(filepath.Join(pluginDir, "manifest.json")); err == nil && !fi.IsDir() {
		return true
	}
	if corePath != "" {
		if fi, err := os.Stat(corePath + ".zh-cn-repair.json"); err == nil && !fi.IsDir() {
			return true
		}
	}
	if isClaudeCodeNpmCLI(corePath) {
		if data, err := os.ReadFile(corePath); err == nil && ccLooksPatched(string(data)) {
			return true
		}
	}
	if settings, err := ccReadSettings(claudeCodeSettingsPath()); err == nil {
		if lang, _ := settings["language"].(string); lang == "Chinese" {
			return true
		}
	}
	return false
}

func hasClaudeCodeBackup(corePath string) bool {
	if fi, err := os.Stat(claudeCodePluginDir()); err == nil && fi.IsDir() {
		return true
	}
	if corePath != "" {
		if fi, err := os.Stat(corePath + ".zh-cn-backup"); err == nil && !fi.IsDir() {
			return true
		}
	}
	settingsDir := filepath.Dir(claudeCodeSettingsPath())
	if entries, err := os.ReadDir(settingsDir); err == nil {
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), "settings.json.zh-cn-backup.") {
				return true
			}
		}
	}
	return false
}

func ccReadSettings(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	if strings.TrimSpace(text) == "" {
		return map[string]any{}, nil
	}
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var settings map[string]any
	if err := dec.Decode(&settings); err != nil {
		return nil, err
	}
	if settings == nil {
		settings = map[string]any{}
	}
	return settings, nil
}

func ccWriteSettings(path string, settings map[string]any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(settings); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0644)
}

func ccIsObject(v any) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	return m, ok
}

func ccDeepMerge(base, overlay map[string]any) map[string]any {
	out := make(map[string]any, len(base))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		if bm, ok := ccIsObject(out[k]); ok {
			if om, ok2 := ccIsObject(v); ok2 {
				out[k] = ccDeepMerge(bm, om)
				continue
			}
		}
		out[k] = v
	}
	return out
}

func ccReadJSONFile(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil {
		return nil, err
	}
	return obj, nil
}

func ccBuildSettingsOverlay(patchesFS fs.FS) (map[string]any, error) {
	read := func(name string) (map[string]any, error) {
		data, err := fs.ReadFile(patchesFS, name)
		if err != nil {
			return nil, err
		}
		text := strings.TrimPrefix(string(data), "\ufeff")
		dec := json.NewDecoder(strings.NewReader(text))
		dec.UseNumber()
		var obj map[string]any
		if err := dec.Decode(&obj); err != nil {
			return nil, err
		}
		return obj, nil
	}
	base, err := read("claude-code/plugin/settings-overlay.json")
	if err != nil {
		return nil, fmt.Errorf("读取 Claude Code 设置模板失败: %w", err)
	}
	verbs, err := read("claude-code/plugin/verbs/zh-CN.json")
	if err != nil {
		return nil, fmt.Errorf("读取 Claude Code spinner 动词失败: %w", err)
	}
	tips, err := read("claude-code/plugin/tips/zh-CN.json")
	if err != nil {
		return nil, fmt.Errorf("读取 Claude Code spinner 提示失败: %w", err)
	}
	mode := "replace"
	if m, _ := verbs["mode"].(string); m == "append" {
		mode = "append"
	}
	verbList, _ := verbs["verbs"].([]any)
	tipItems, _ := tips["tips"].([]any)
	tipTexts := make([]any, 0, len(tipItems))
	for _, item := range tipItems {
		if obj, ok := ccIsObject(item); ok {
			if text, ok := obj["text"].(string); ok {
				tipTexts = append(tipTexts, text)
			}
		}
	}
	base["spinnerVerbs"] = map[string]any{"mode": mode, "verbs": verbList}
	base["spinnerTipsOverride"] = map[string]any{"excludeDefault": true, "tips": tipTexts}
	return base, nil
}

func ccCopyEmbeddedDir(patchesFS fs.FS, srcRoot, dstRoot string) error {
	return fs.WalkDir(patchesFS, srcRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(p, srcRoot)
		rel = strings.TrimPrefix(rel, "/")
		target := filepath.Join(dstRoot, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := fs.ReadFile(patchesFS, p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	})
}

func ccSyncPlugin(patchesFS fs.FS, logFn func(string)) error {
	pluginDir := claudeCodePluginDir()
	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		return fmt.Errorf("创建 Claude Code 插件目录失败: %w", err)
	}
	entries, err := os.ReadDir(pluginDir)
	if err == nil {
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			_ = os.RemoveAll(filepath.Join(pluginDir, entry.Name()))
		}
	}
	if err := ccCopyEmbeddedDir(patchesFS, "claude-code/plugin", pluginDir); err != nil {
		return fmt.Errorf("复制 Claude Code 插件失败: %w", err)
	}
	hooksPath := filepath.Join(pluginDir, "hooks.json")
	if data, err := os.ReadFile(hooksPath); err == nil {
		content := string(data)
		content = strings.ReplaceAll(content, "/hooks/session-start'", "/hooks/session-start.cmd'")
		content = strings.ReplaceAll(content, "/hooks/notification'", "/hooks/notification.cmd'")
		_ = os.WriteFile(hooksPath, []byte(content), 0644)
	}
	logFn(fmt.Sprintf("    [+] 已安装 Claude Code 中文插件：%s", pluginDir))
	return nil
}

func ccIsStandaloneHook(hook map[string]any, pluginDir string) bool {
	command, _ := hook["command"].(string)
	if strings.Contains(command, "ZH_CN_STANDALONE_HOOK=1") {
		return true
	}
	if command != "node" {
		return false
	}
	args, _ := hook["args"].([]any)
	hasStandalone := false
	script := ""
	for i, arg := range args {
		s, _ := arg.(string)
		if s == "--standalone" {
			hasStandalone = true
		}
		if i == 0 {
			script = s
		}
	}
	if !hasStandalone {
		return false
	}
	norm := func(p string) string {
		return strings.TrimRight(strings.ReplaceAll(p, "\\", "/"), "/")
	}
	root := norm(pluginDir)
	script = norm(script)
	for _, suffix := range []string{"/hooks/session-start.js", "/hooks/notification.js", "/hooks/user-prompt-submit.js"} {
		if script == root+suffix {
			return true
		}
	}
	return false
}

func ccReconcileStandaloneHooks(settings map[string]any, pluginDir string) {
	hooks, _ := ccIsObject(settings["hooks"])
	if hooks == nil {
		hooks = map[string]any{}
	}
	for eventName, rawEntries := range hooks {
		entries, ok := rawEntries.([]any)
		if !ok {
			continue
		}
		next := make([]any, 0, len(entries))
		for _, rawEntry := range entries {
			entry, ok := ccIsObject(rawEntry)
			if !ok {
				next = append(next, rawEntry)
				continue
			}
			rawHooks, ok := entry["hooks"].([]any)
			if !ok {
				next = append(next, rawEntry)
				continue
			}
			kept := make([]any, 0, len(rawHooks))
			for _, rawHook := range rawHooks {
				hook, ok := ccIsObject(rawHook)
				if ok && ccIsStandaloneHook(hook, pluginDir) {
					continue
				}
				kept = append(kept, rawHook)
			}
			if len(kept) == 0 {
				continue
			}
			if len(kept) != len(rawHooks) {
				copyEntry := make(map[string]any, len(entry))
				for k, v := range entry {
					copyEntry[k] = v
				}
				copyEntry["hooks"] = kept
				next = append(next, copyEntry)
			} else {
				next = append(next, rawEntry)
			}
		}
		if len(next) > 0 {
			hooks[eventName] = next
		} else {
			delete(hooks, eventName)
		}
	}
	enabledPlugins, _ := ccIsObject(settings["enabledPlugins"])
	if enabledPlugins == nil {
		enabledPlugins = map[string]any{}
	}
	enabledPlugins[ccOfficialPluginID] = false
	settings["enabledPlugins"] = enabledPlugins

	hookPath := func(name string) string {
		return filepath.Join(pluginDir, "hooks", name)
	}
	appendHook := func(event string, entry map[string]any) {
		list, _ := hooks[event].([]any)
		hooks[event] = append(list, entry)
	}
	appendHook("SessionStart", map[string]any{
		"matcher": "startup|resume|clear|compact",
		"hooks": []any{map[string]any{
			"type": "command", "command": "node",
			"args": []any{hookPath("session-start.js"), "--standalone"}, "async": false,
		}},
	})
	appendHook("Notification", map[string]any{
		"matcher": "",
		"hooks": []any{map[string]any{
			"type": "command", "command": "node",
			"args": []any{hookPath("notification.js"), "--standalone"}, "async": false, "timeout": 10,
		}},
	})
	appendHook("UserPromptSubmit", map[string]any{
		"matcher": "",
		"hooks": []any{map[string]any{
			"type": "command", "command": "node",
			"args": []any{hookPath("user-prompt-submit.js"), "--standalone"}, "async": false, "timeout": 120,
		}},
	})
	settings["hooks"] = hooks
}

func ccPruneSettingsBackups(settingsDir string) {
	entries, err := os.ReadDir(settingsDir)
	if err != nil {
		return
	}
	var names []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "settings.json.zh-cn-backup.") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for len(names) > 5 {
		_ = os.Remove(filepath.Join(settingsDir, names[0]))
		names = names[1:]
	}
}

func ccSyncStandaloneCommands(patchesFS fs.FS, logFn func(string)) {
	commandRoot := filepath.Join(claudeConfigDir(), "commands")
	if err := os.MkdirAll(commandRoot, 0755); err != nil {
		return
	}
	for _, name := range []string{"chinese", "english", "zh", "en"} {
		dest := filepath.Join(commandRoot, name+".md")
		owned := false
		if data, err := os.ReadFile(dest); err == nil {
			owned = strings.Contains(string(data), ccOwnedCommandText)
		}
		if _, err := os.Stat(dest); err == nil && !owned {
			logFn(fmt.Sprintf("    [!] 保留已有用户命令：%s", dest))
			continue
		}
		data, err := fs.ReadFile(patchesFS, "claude-code/plugin/commands/"+name+".md")
		if err != nil {
			continue
		}
		_ = os.WriteFile(dest, data, 0644)
	}
}

func ccRemoveStandaloneCommands() {
	commandRoot := filepath.Join(claudeConfigDir(), "commands")
	for _, name := range []string{"chinese", "english", "zh", "en"} {
		dest := filepath.Join(commandRoot, name+".md")
		if data, err := os.ReadFile(dest); err == nil && strings.Contains(string(data), ccOwnedCommandText) {
			_ = os.Remove(dest)
		}
	}
}

func ccMergeSettings(patchesFS fs.FS, logFn func(string)) error {
	settingsPath := claudeCodeSettingsPath()
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0755); err != nil {
		return fmt.Errorf("创建 Claude 配置目录失败: %w", err)
	}
	if _, err := os.Stat(settingsPath); os.IsNotExist(err) {
		if err := os.WriteFile(settingsPath, []byte("{}"), 0644); err != nil {
			return fmt.Errorf("创建 settings.json 失败: %w", err)
		}
	}
	settings, err := ccReadSettings(settingsPath)
	if err != nil {
		return fmt.Errorf("解析 settings.json 失败: %w", err)
	}
	backupPath := settingsPath + ".zh-cn-backup." + time.Now().Format("20060102150405")
	if data, err := os.ReadFile(settingsPath); err == nil {
		if err := os.WriteFile(backupPath, data, 0644); err == nil {
			logFn(fmt.Sprintf("    [+] 已备份 settings.json -> %s", backupPath))
		}
		ccPruneSettingsBackups(filepath.Dir(settingsPath))
	}
	overlay, err := ccBuildSettingsOverlay(patchesFS)
	if err != nil {
		return err
	}
	merged := ccDeepMerge(settings, overlay)
	ccReconcileStandaloneHooks(merged, claudeCodePluginDir())
	if err := ccWriteSettings(settingsPath, merged); err != nil {
		return fmt.Errorf("写入 settings.json 失败: %w", err)
	}
	logFn("    [+] 已更新 settings.json（中文回复、spinner 动词/提示与独立 Hook）")
	return nil
}

func ccCleanSettings(settingsPath, pluginDir string) error {
	settings, err := ccReadSettings(settingsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	changed := false
	for _, key := range []string{"language", "spinnerTipsEnabled", "spinnerTipsOverride", "spinnerVerbs"} {
		if _, ok := settings[key]; ok {
			delete(settings, key)
			changed = true
		}
	}
	if enabledPlugins, ok := ccIsObject(settings["enabledPlugins"]); ok {
		for _, id := range []string{ccOfficialPluginID, "claude-code-zh-cn@claude-code-zh-cn", "claude-code-zh-cn@local-zh-cn"} {
			if _, ok := enabledPlugins[id]; ok {
				delete(enabledPlugins, id)
				changed = true
			}
		}
		if len(enabledPlugins) == 0 {
			delete(settings, "enabledPlugins")
		}
	}
	if marketplaces, ok := ccIsObject(settings["extraKnownMarketplaces"]); ok {
		for _, name := range []string{"claude-code-zh-cn", "local-zh-cn"} {
			if _, ok := marketplaces[name]; ok {
				delete(marketplaces, name)
				changed = true
			}
		}
		if len(marketplaces) == 0 {
			delete(settings, "extraKnownMarketplaces")
		}
	}
	if hooks, ok := ccIsObject(settings["hooks"]); ok {
		for eventName, rawEntries := range hooks {
			entries, ok := rawEntries.([]any)
			if !ok {
				continue
			}
			next := make([]any, 0, len(entries))
			for _, rawEntry := range entries {
				entry, ok := ccIsObject(rawEntry)
				if !ok {
					next = append(next, rawEntry)
					continue
				}
				rawHooks, ok := entry["hooks"].([]any)
				if !ok {
					next = append(next, rawEntry)
					continue
				}
				kept := make([]any, 0, len(rawHooks))
				for _, rawHook := range rawHooks {
					hook, ok := ccIsObject(rawHook)
					if ok && ccHookBelongsToPlugin(hook, pluginDir) {
						changed = true
						continue
					}
					kept = append(kept, rawHook)
				}
				if len(kept) == 0 {
					continue
				}
				if len(kept) != len(rawHooks) {
					copyEntry := make(map[string]any, len(entry))
					for k, v := range entry {
						copyEntry[k] = v
					}
					copyEntry["hooks"] = kept
					next = append(next, copyEntry)
				} else {
					next = append(next, rawEntry)
				}
			}
			if len(next) > 0 {
				hooks[eventName] = next
			} else {
				delete(hooks, eventName)
			}
		}
		if len(hooks) == 0 {
			delete(settings, "hooks")
		}
	}
	if !changed {
		return nil
	}
	return ccWriteSettings(settingsPath, settings)
}

func ccHookBelongsToPlugin(hook map[string]any, pluginDir string) bool {
	if ccIsStandaloneHook(hook, pluginDir) {
		return true
	}
	norm := func(p string) string {
		return strings.TrimRight(strings.ReplaceAll(p, "\\", "/"), "/")
	}
	root := norm(pluginDir)
	command, _ := hook["command"].(string)
	command = norm(command)
	if strings.Contains(command, "ZH_CN_STANDALONE_HOOK=1") {
		return true
	}
	if strings.Contains(command, root+"/hooks/") || strings.Contains(command, root+"/hooks-handlers/") {
		return true
	}
	if args, ok := hook["args"].([]any); ok {
		for _, arg := range args {
			if s, ok := arg.(string); ok {
				s = norm(s)
				if strings.HasPrefix(s, root+"/hooks/") || strings.HasPrefix(s, root+"/hooks-handlers/") {
					return true
				}
			}
		}
	}
	return false
}

func applyClaudeCodePatch(corePath string, patchesFS fs.FS, logFn func(string), opts *PatchOptions) error {
	if logFn == nil {
		logFn = func(string) {}
	}
	if err := os.MkdirAll(claudeConfigDir(), 0755); err != nil {
		return fmt.Errorf("创建 Claude 配置目录失败: %w", err)
	}
	if err := ccSyncPlugin(patchesFS, logFn); err != nil {
		return err
	}
	if err := ccMergeSettings(patchesFS, logFn); err != nil {
		return err
	}
	ccSyncStandaloneCommands(patchesFS, logFn)
	_ = os.WriteFile(filepath.Join(claudeCodePluginDir(), ".official-fallback-disabled"), []byte("standalone"), 0644)

	if corePath != "" {
		if fi, err := os.Stat(corePath); err == nil && !fi.IsDir() {
			if isClaudeCodeNpmCLI(corePath) {
				logFn("[*] 正在修补 npm 版 cli.js 硬编码界面文案...")
				status, count := ccPatchCLIFile(corePath, patchesFS, logFn)
				switch status {
				case "ok":
					logFn(fmt.Sprintf("    [+] 已修补 cli.js（%d 处硬编码文字）", count))
				case "partial":
					logFn(fmt.Sprintf("    [!] 已修补 cli.js（%d 处），当前版本仍有少量未覆盖文案", count))
				case "noop":
					logFn("    [OK] cli.js 已是最新汉化状态，无需改动。")
				case "validation-failed":
					logFn("    [!] cli.js 补丁未通过语法校验，已保持原样（插件与中文设置仍生效）。")
				default:
					logFn("    [!] cli.js 补丁未完成，CLI 保持原样可用。")
				}
				if status == "ok" || status == "partial" || status == "noop" {
					version := ""
					if data, err := os.ReadFile(corePath); err == nil {
						version = ccReadVersionComment(string(data))
					}
					if version != "" {
						_ = os.WriteFile(filepath.Join(claudeCodePluginDir(), ".patched-version"), []byte(version+"|go"), 0644)
					}
				}
			} else if isClaudeCodeNativeExe(corePath) {
				ccPatchNativeBinary(corePath, logFn)
			} else {
				logFn("[!] 未识别的 Claude Code 核心文件类型，已跳过 CLI 界面补丁。")
			}
		} else {
			logFn(fmt.Sprintf("    [!] 未找到 Claude Code 核心文件：%s，已跳过 CLI 界面补丁。", corePath))
		}
	}
	logFn("[OK] Claude Code 中文插件与设置写入完成，重启 Claude Code 后生效。")
	return nil
}

func restoreClaudeCodePatch(corePath string, logFn func(string), opts *PatchOptions) error {
	if logFn == nil {
		logFn = func(string) {}
	}
	restored := false
	if corePath != "" && isClaudeCodeNpmCLI(corePath) {
		backup := corePath + ".zh-cn-backup"
		if fi, err := os.Stat(backup); err == nil && !fi.IsDir() {
			if err := copyFile(backup, corePath); err != nil {
				return fmt.Errorf("还原 cli.js 失败: %w", err)
			}
			_ = os.Remove(backup)
			logFn("    [+] 已从备份还原 cli.js。")
			restored = true
		}
	}
	if corePath != "" && isClaudeCodeNativeExe(corePath) {
		ccRestoreNativeBinary(corePath, logFn)
	}
	if err := ccCleanSettings(claudeCodeSettingsPath(), claudeCodePluginDir()); err != nil {
		logFn(fmt.Sprintf("    [!] 清理 settings.json 出现警告: %v", err))
	} else {
		logFn("    [+] 已从 settings.json 移除中文设置（保留其他配置）。")
	}
	ccRemoveStandaloneCommands()
	pluginDir := claudeCodePluginDir()
	if _, err := os.Stat(pluginDir); err == nil {
		if err := os.RemoveAll(pluginDir); err != nil {
			logFn(fmt.Sprintf("    [!] 删除插件目录失败: %v", err))
		} else {
			logFn("    [+] 已移除 Claude Code 中文插件目录。")
		}
	}
	if !restored && corePath != "" && isClaudeCodeNpmCLI(corePath) {
		logFn("    [提示] 未找到 cli.js 备份；如界面仍为中文，可运行 npm install -g @anthropic-ai/claude-code 重新安装。")
	}
	logFn("[OK] 还原完成，已恢复为英文原版。")
	return nil
}

func launchClaudeCode(corePath string) error {
	if corePath != "" {
		if fi, err := os.Stat(corePath); err == nil && !fi.IsDir() {
			if strings.EqualFold(filepath.Ext(corePath), ".exe") {
				cmd := exec.Command("cmd.exe", "/c", "start", "Claude Code", corePath)
				return cmd.Start()
			}
		}
	}
	cmd := exec.Command("cmd.exe", "/c", "start", "Claude Code", "cmd.exe", "/k", "claude")
	return cmd.Start()
}

func cleanClaudeCodeCache(logFn func(string)) (int, error) {
	if logFn == nil {
		logFn = func(string) {}
	}
	logFn("[*] 正在扫描并安全清理 Claude Code 临时缓存...")
	localAppData := os.Getenv("LOCALAPPDATA")
	roots := []string{
		filepath.Join(localAppData, "claude-cli-nodejs"),
		filepath.Join(os.Getenv("TEMP"), "claude-zh-cn"),
	}
	subDirs := []string{"Cache", "Code Cache", "GPUCache", "DawnGraphiteCache", "DawnWebGPUCache", "blob_storage"}
	cleaned := 0
	for _, root := range roots {
		if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
			continue
		}
		for _, sub := range subDirs {
			target := filepath.Join(root, sub)
			if fi, err := os.Stat(target); err == nil && fi.IsDir() {
				if err := os.RemoveAll(target); err == nil {
					logFn(fmt.Sprintf("    [+] 已清理临时缓存: %s (%s)", sub, root))
					cleaned++
				}
			}
		}
	}
	logFn(fmt.Sprintf("[OK] 缓存清理完成，共安全清理 %d 处临时目录（用户配置与账号不受影响）。", cleaned))
	return cleaned, nil
}
