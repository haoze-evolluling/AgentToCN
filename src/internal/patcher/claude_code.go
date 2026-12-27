package patcher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	ccPluginDirName    = "claude-code-zh-cn"
	ccPluginRoot       = "claude-code/plugin"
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

func FindClaudeCodeCorePath() string {
	if explicit := os.Getenv("ZH_CN_REAL_CLAUDE"); explicit != "" && fileExists(explicit) {
		return explicit
	}
	appData := os.Getenv("APPDATA")
	home := claudeUserHome()
	var npmCandidates []string
	addNpmRoot := func(root string) {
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
		if isClaudeCodeNativeExe(exe) {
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
	for _, path := range append(npmCandidates, nativeCandidates...) {
		if fileExists(path) {
			return filepath.Clean(path)
		}
	}
	return filepath.Clean(npmCandidates[0])
}

func isClaudeCodeNpmCLI(corePath string) bool {
	return strings.EqualFold(filepath.Base(corePath), "cli.js")
}

func isClaudeCodeNativeExe(corePath string) bool {
	return strings.EqualFold(filepath.Ext(corePath), ".exe")
}

func isClaudeCodeLocalized(corePath string) bool {
	if fileExists(filepath.Join(claudeCodePluginDir(), "manifest.json")) ||
		corePath != "" && fileExists(corePath+".zh-cn-repair.json") {
		return true
	}
	if isClaudeCodeNpmCLI(corePath) {
		if data, err := os.ReadFile(corePath); err == nil && ccLooksPatched(string(data)) {
			return true
		}
	}
	settings, err := ccReadSettings(claudeCodeSettingsPath())
	return err == nil && settings["language"] == "Chinese"
}

func hasClaudeCodeBackup(corePath string) bool {
	if fi, err := os.Stat(claudeCodePluginDir()); err == nil && fi.IsDir() {
		return true
	}
	return corePath != "" && fileExists(corePath+".zh-cn-backup") || len(ccSettingsBackups(claudeConfigDir())) > 0
}

func ccCopyPlugin(patchesFS fs.FS, dstRoot string) error {
	return fs.WalkDir(patchesFS, ccPluginRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == ccPluginRoot {
			return nil
		}
		rel := strings.TrimPrefix(p, ccPluginRoot+"/")
		target := filepath.Join(dstRoot, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := fs.ReadFile(patchesFS, p)
		if err != nil {
			return err
		}
		if rel == "hooks.json" {
			// 兼容仍引用无扩展名入口的旧版插件。
			for _, name := range []string{"session-start", "notification"} {
				path := "/hooks/" + name
				data = bytes.ReplaceAll(data, []byte(path+"'"), []byte(path+".cmd'"))
			}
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
	if err := ccCopyPlugin(patchesFS, pluginDir); err != nil {
		return fmt.Errorf("复制 Claude Code 插件失败: %w", err)
	}
	logFn(fmt.Sprintf("    [+] 已安装 Claude Code 中文插件：%s", pluginDir))
	return nil
}

var ccCommands = []string{"chinese", "english", "zh", "en"}

func ccSyncStandaloneCommands(patchesFS fs.FS, logFn func(string)) {
	commandRoot := filepath.Join(claudeConfigDir(), "commands")
	if err := os.MkdirAll(commandRoot, 0755); err != nil {
		return
	}
	for _, name := range ccCommands {
		dest := filepath.Join(commandRoot, name+".md")
		owned := false
		if data, err := os.ReadFile(dest); err == nil {
			owned = bytes.Contains(data, []byte(ccOwnedCommandText))
		}
		if _, err := os.Stat(dest); err == nil && !owned {
			logFn(fmt.Sprintf("    [!] 保留已有用户命令：%s", dest))
			continue
		}
		data, err := fs.ReadFile(patchesFS, ccPluginRoot+"/commands/"+name+".md")
		if err != nil {
			continue
		}
		_ = os.WriteFile(dest, data, 0644)
	}
}

func ccRemoveStandaloneCommands() {
	commandRoot := filepath.Join(claudeConfigDir(), "commands")
	for _, name := range ccCommands {
		dest := filepath.Join(commandRoot, name+".md")
		if data, err := os.ReadFile(dest); err == nil && bytes.Contains(data, []byte(ccOwnedCommandText)) {
			_ = os.Remove(dest)
		}
	}
}

func applyClaudeCodePatch(corePath string, patchesFS fs.FS, logFn func(string)) error {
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

	switch {
	case corePath == "":
	case !fileExists(corePath):
		logFn(fmt.Sprintf("    [!] 未找到 Claude Code 核心文件：%s，已跳过 CLI 界面补丁。", corePath))
	case isClaudeCodeNpmCLI(corePath):
		ccPatchNpmCLI(corePath, patchesFS, logFn)
	case isClaudeCodeNativeExe(corePath):
		ccPatchNativeBinary(corePath, logFn)
	default:
		logFn("[!] 未识别的 Claude Code 核心文件类型，已跳过 CLI 界面补丁。")
	}
	logFn("[OK] Claude Code 中文插件与设置写入完成，重启 Claude Code 后生效。")
	return nil
}

func restoreClaudeCodePatch(corePath string, logFn func(string)) error {
	restored := false
	if isClaudeCodeNpmCLI(corePath) {
		backup := corePath + ".zh-cn-backup"
		if fileExists(backup) {
			if err := copyFile(backup, corePath); err != nil {
				return fmt.Errorf("还原 cli.js 失败: %w", err)
			}
			_ = os.Remove(backup)
			logFn("    [+] 已从备份还原 cli.js。")
			restored = true
		}
	}
	if isClaudeCodeNativeExe(corePath) {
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
	if !restored && isClaudeCodeNpmCLI(corePath) {
		logFn("    [提示] 未找到 cli.js 备份；如界面仍为中文，可运行 npm install -g @anthropic-ai/claude-code 重新安装。")
	}
	logFn("[OK] 还原完成，已恢复为英文原版。")
	return nil
}

func launchClaudeCode(corePath string) error {
	if isClaudeCodeNativeExe(corePath) && fileExists(corePath) {
		return exec.Command("cmd.exe", "/c", "start", "Claude Code", corePath).Start()
	}
	return exec.Command("cmd.exe", "/c", "start", "Claude Code", "cmd.exe", "/k", "claude").Start()
}

func ccNativeRepairScript() (string, string, error) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		return "", "", fmt.Errorf("未找到 Node.js")
	}
	script := filepath.Join(claudeCodePluginDir(), "scripts", "native-repair.js")
	if !fileExists(script) {
		return "", "", fmt.Errorf("未找到原生修补脚本：%s", script)
	}
	return nodePath, script, nil
}

// ccPatchNativeBinary 调用插件自带的 native-repair.js 修补原生 Claude Code 可执行文件。
func ccPatchNativeBinary(corePath string, logFn func(string)) {
	nodePath, script, err := ccNativeRepairScript()
	if err != nil {
		logFn(fmt.Sprintf("    [!] %v，跳过原生 Claude Code 界面修补（插件与中文设置仍生效）。", err))
		return
	}
	logFn("[*] 正在修补原生 Claude Code 可执行文件（首次可能需要数十秒）...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := hiddenCmdContext(ctx, nodePath, script, corePath, claudeCodePluginDir())
	cmd.Dir = claudeCodePluginDir()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		logFn(fmt.Sprintf("    [!] 原生 Claude Code 界面修补失败：%s", msg))
		logFn("    [提示] 中文插件与设置已生效；请关闭所有 Claude Code 窗口后重试。")
		return
	}
	var result struct {
		Version string `json:"version"`
		Patched int    `json:"patched"`
		Changed bool   `json:"changed"`
	}
	out := strings.TrimSpace(stdout.String())
	if idx := strings.LastIndex(out, "\n"); idx >= 0 {
		out = strings.TrimSpace(out[idx+1:])
	}
	_ = json.Unmarshal([]byte(out), &result)
	switch {
	case result.Version != "" && result.Changed:
		logFn(fmt.Sprintf("    [+] 已修补原生 Claude Code（版本 %s，%d 处界面文案）。", result.Version, result.Patched))
	case result.Version != "":
		logFn(fmt.Sprintf("    [OK] 原生 Claude Code（版本 %s）已是最新汉化状态。", result.Version))
	default:
		logFn("    [+] 原生 Claude Code 界面修补完成。")
	}
}

// ccRestoreNativeBinary 调用 native-repair.js 从备份还原原生 Claude Code 可执行文件。
func ccRestoreNativeBinary(corePath string, logFn func(string)) {
	backup := corePath + ".zh-cn-backup"
	if !fileExists(backup) {
		return
	}
	nodePath, script, err := ccNativeRepairScript()
	if err != nil {
		logFn(fmt.Sprintf("    [!] %v，无法还原原生 Claude Code 可执行文件。", err))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := hiddenCmdContext(ctx, nodePath, script, "restore", corePath, claudeCodePluginDir())
	cmd.Dir = claudeCodePluginDir()
	out, err := cmd.CombinedOutput()
	if err != nil {
		logFn(fmt.Sprintf("    [!] 还原原生 Claude Code 失败：%s", strings.TrimSpace(string(out))))
		return
	}
	logFn("    [+] 已还原原生 Claude Code 可执行文件。")
}
