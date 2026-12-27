package patcher

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const ccOfficialPluginID = "cc-zh-cn@claude-code-zh-cn"

func claudeCodeSettingsPath() string {
	return filepath.Join(claudeConfigDir(), "settings.json")
}

func ccDecodeObject(data []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte("\ufeff"))))
	dec.UseNumber()
	var settings map[string]any
	if err := dec.Decode(&settings); err != nil {
		return nil, err
	}
	return settings, nil
}

func ccDecodeSettings(data []byte) (map[string]any, error) {
	if len(bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\ufeff")))) == 0 {
		return map[string]any{}, nil
	}
	settings, err := ccDecodeObject(data)
	if settings == nil && err == nil {
		settings = map[string]any{}
	}
	return settings, err
}

func ccReadSettings(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ccDecodeSettings(data)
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

func ccMergeOverlay(settings, overlay map[string]any) {
	for key, value := range overlay {
		base, baseOK := settings[key].(map[string]any)
		nested, nestedOK := value.(map[string]any)
		if baseOK && nestedOK {
			ccMergeOverlay(base, nested)
		} else {
			settings[key] = value
		}
	}
}

func ccBuildSettingsOverlay(patchesFS fs.FS) (map[string]any, error) {
	read := func(name string) (map[string]any, error) {
		data, err := fs.ReadFile(patchesFS, ccPluginRoot+"/"+name)
		if err != nil {
			return nil, err
		}
		return ccDecodeObject(data)
	}
	base, err := read("settings-overlay.json")
	if err != nil {
		return nil, fmt.Errorf("读取 Claude Code 设置模板失败: %w", err)
	}
	verbs, err := read("verbs/zh-CN.json")
	if err != nil {
		return nil, fmt.Errorf("读取 Claude Code spinner 动词失败: %w", err)
	}
	tips, err := read("tips/zh-CN.json")
	if err != nil {
		return nil, fmt.Errorf("读取 Claude Code spinner 提示失败: %w", err)
	}
	mode := "replace"
	if verbs["mode"] == "append" {
		mode = "append"
	}
	verbList, _ := verbs["verbs"].([]any)
	tipItems, _ := tips["tips"].([]any)
	tipTexts := make([]any, 0, len(tipItems))
	for _, item := range tipItems {
		obj, _ := item.(map[string]any)
		if text, ok := obj["text"].(string); ok {
			tipTexts = append(tipTexts, text)
		}
	}
	base["spinnerVerbs"] = map[string]any{"mode": mode, "verbs": verbList}
	base["spinnerTipsOverride"] = map[string]any{"excludeDefault": true, "tips": tipTexts}
	return base, nil
}

var ccStandaloneHooks = []struct {
	event, matcher, script string
	timeout                int
}{
	{"SessionStart", "startup|resume|clear|compact", "session-start.js", 0},
	{"Notification", "", "notification.js", 10},
	{"UserPromptSubmit", "", "user-prompt-submit.js", 120},
}

func ccHookPath(path string) string {
	return strings.TrimRight(filepath.ToSlash(path), "/")
}

func ccIsStandaloneHook(hook map[string]any, pluginDir string) bool {
	command, _ := hook["command"].(string)
	if strings.Contains(command, "ZH_CN_STANDALONE_HOOK=1") {
		return true
	}
	args, _ := hook["args"].([]any)
	if command != "node" || !slices.Contains(args, "--standalone") {
		return false
	}
	script, _ := args[0].(string)
	path := ccHookPath(script)
	for _, spec := range ccStandaloneHooks {
		if path == pluginDir+"/hooks/"+spec.script {
			return true
		}
	}
	return false
}

func ccHookBelongsToPlugin(hook map[string]any, pluginDir string) bool {
	if ccIsStandaloneHook(hook, pluginDir) {
		return true
	}
	command, _ := hook["command"].(string)
	command = ccHookPath(command)
	args, _ := hook["args"].([]any)
	for _, dir := range []string{pluginDir + "/hooks/", pluginDir + "/hooks-handlers/"} {
		if strings.Contains(command, dir) {
			return true
		}
		for _, arg := range args {
			path, _ := arg.(string)
			if strings.HasPrefix(ccHookPath(path), dir) {
				return true
			}
		}
	}
	return false
}

// 更新只替换独立 Hook，还原时还需清理旧版插件路径。
func ccRemoveHooks(events map[string]any, pluginDir string, matches func(map[string]any, string) bool) bool {
	root := ccHookPath(pluginDir)
	changed := false
	for event, raw := range events {
		entries, ok := raw.([]any)
		if !ok {
			continue
		}
		next := entries[:0]
		for _, value := range entries {
			entry, _ := value.(map[string]any)
			hooks, ok := entry["hooks"].([]any)
			if !ok {
				next = append(next, value)
				continue
			}
			kept := slices.DeleteFunc(hooks, func(raw any) bool {
				hook, ok := raw.(map[string]any)
				return ok && matches(hook, root)
			})
			if len(kept) != len(hooks) {
				entry["hooks"] = kept
				changed = true
			}
			if len(kept) > 0 {
				next = append(next, entry)
			}
		}
		if len(next) == 0 {
			delete(events, event)
		} else {
			events[event] = next
		}
	}
	return changed
}

func ccReconcileStandaloneHooks(settings map[string]any, pluginDir string) {
	events, _ := settings["hooks"].(map[string]any)
	if events == nil {
		events = map[string]any{}
	}
	ccRemoveHooks(events, pluginDir, ccIsStandaloneHook)
	for _, spec := range ccStandaloneHooks {
		hook := map[string]any{
			"type": "command", "command": "node", "async": false,
			"args": []any{filepath.Join(pluginDir, "hooks", spec.script), "--standalone"},
		}
		if spec.timeout != 0 {
			hook["timeout"] = spec.timeout
		}
		entries, _ := events[spec.event].([]any)
		events[spec.event] = append(entries, map[string]any{"matcher": spec.matcher, "hooks": []any{hook}})
	}
	settings["hooks"] = events
	plugins, _ := settings["enabledPlugins"].(map[string]any)
	if plugins == nil {
		plugins = map[string]any{}
	}
	plugins[ccOfficialPluginID] = false
	settings["enabledPlugins"] = plugins
}

func ccSettingsBackups(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "settings.json.zh-cn-backup.") {
			names = append(names, entry.Name())
		}
	}
	return names
}

func ccMergeSettings(patchesFS fs.FS, logFn func(string)) error {
	settingsPath := claudeCodeSettingsPath()
	data, err := os.ReadFile(settingsPath)
	if os.IsNotExist(err) {
		data = []byte("{}")
		if err := os.WriteFile(settingsPath, data, 0644); err != nil {
			return fmt.Errorf("创建 settings.json 失败: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("解析 settings.json 失败: %w", err)
	}
	settings, err := ccDecodeSettings(data)
	if err != nil {
		return fmt.Errorf("解析 settings.json 失败: %w", err)
	}
	backupPath := settingsPath + ".zh-cn-backup." + time.Now().Format("20060102150405")
	if err := os.WriteFile(backupPath, data, 0644); err == nil {
		logFn(fmt.Sprintf("    [+] 已备份 settings.json -> %s", backupPath))
	}
	dir := filepath.Dir(settingsPath)
	backups := ccSettingsBackups(dir)
	for len(backups) > 5 {
		_ = os.Remove(filepath.Join(dir, backups[0]))
		backups = backups[1:]
	}
	overlay, err := ccBuildSettingsOverlay(patchesFS)
	if err != nil {
		return err
	}
	ccMergeOverlay(settings, overlay)
	ccReconcileStandaloneHooks(settings, claudeCodePluginDir())
	if err := ccWriteSettings(settingsPath, settings); err != nil {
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
	removeKeys := func(obj map[string]any, keys ...string) {
		before := len(obj)
		for _, key := range keys {
			delete(obj, key)
		}
		if len(obj) != before {
			changed = true
		}
	}
	removeKeys(settings, "language", "spinnerTipsEnabled", "spinnerTipsOverride", "spinnerVerbs")
	if plugins, ok := settings["enabledPlugins"].(map[string]any); ok {
		removeKeys(plugins, ccOfficialPluginID, "claude-code-zh-cn@claude-code-zh-cn", "claude-code-zh-cn@local-zh-cn")
		if len(plugins) == 0 {
			delete(settings, "enabledPlugins")
		}
	}
	if markets, ok := settings["extraKnownMarketplaces"].(map[string]any); ok {
		removeKeys(markets, "claude-code-zh-cn", "local-zh-cn")
		if len(markets) == 0 {
			delete(settings, "extraKnownMarketplaces")
		}
	}
	if events, ok := settings["hooks"].(map[string]any); ok {
		if ccRemoveHooks(events, pluginDir, ccHookBelongsToPlugin) {
			changed = true
		}
		if len(events) == 0 {
			delete(settings, "hooks")
		}
	}
	if !changed {
		return nil
	}
	return ccWriteSettings(settingsPath, settings)
}
