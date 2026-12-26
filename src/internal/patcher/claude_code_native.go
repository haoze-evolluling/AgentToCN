package patcher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func isClaudeCodeNativeExe(corePath string) bool {
	return strings.EqualFold(filepath.Ext(corePath), ".exe")
}

func ccNativeRepairScript() (string, string, error) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		return "", "", fmt.Errorf("未找到 Node.js")
	}
	script := filepath.Join(claudeCodePluginDir(), "scripts", "native-repair.js")
	if fi, err := os.Stat(script); err != nil || fi.IsDir() {
		return "", "", fmt.Errorf("未找到原生修补脚本：%s", script)
	}
	return nodePath, script, nil
}

// ccPatchNativeBinary 调用插件自带的 native-repair.js 修补原生 Claude Code 可执行文件。
func ccPatchNativeBinary(corePath string, logFn func(string)) {
	if logFn == nil {
		logFn = func(string) {}
	}
	nodePath, script, err := ccNativeRepairScript()
	if err != nil {
		logFn(fmt.Sprintf("    [!] %v，跳过原生 Claude Code 界面修补（插件与中文设置仍生效）。", err))
		return
	}
	logFn("[*] 正在修补原生 Claude Code 可执行文件（首次可能需要数十秒）...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, nodePath, script, corePath, claudeCodePluginDir())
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
	if logFn == nil {
		logFn = func(string) {}
	}
	backup := corePath + ".zh-cn-backup"
	if fi, err := os.Stat(backup); err != nil || fi.IsDir() {
		return
	}
	nodePath, script, err := ccNativeRepairScript()
	if err != nil {
		logFn(fmt.Sprintf("    [!] %v，无法还原原生 Claude Code 可执行文件。", err))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, nodePath, script, "restore", corePath, claudeCodePluginDir())
	cmd.Dir = claudeCodePluginDir()
	out, err := cmd.CombinedOutput()
	if err != nil {
		logFn(fmt.Sprintf("    [!] 还原原生 Claude Code 失败：%s", strings.TrimSpace(string(out))))
		return
	}
	logFn("    [+] 已还原原生 Claude Code 可执行文件。")
}
