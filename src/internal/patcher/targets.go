package patcher

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	TargetAntigravity   = "antigravity"
	TargetCapy          = "capy"
	TargetClaudeDesktop = "claude-desktop"
	TargetClaudeCode    = "claude-code"
)

// NormalizeTarget 将目标名称规范化为受支持的目标应用。
func NormalizeTarget(target string) string {
	switch strings.ToLower(strings.TrimSpace(target)) {
	case TargetCapy, "capy-desktop", "capydesktop":
		return TargetCapy
	case TargetClaudeDesktop, "claude", "claude desktop", "claude-desktop-zh-cn", "claudedesktop":
		return TargetClaudeDesktop
	case TargetClaudeCode, "claude code", "claudecode", "claude-code-cli", "claude-code-zh-cn":
		return TargetClaudeCode
	default:
		return TargetAntigravity
	}
}

// TargetDisplayName 返回目标应用的展示名称。
func TargetDisplayName(target string) string {
	switch NormalizeTarget(target) {
	case TargetCapy:
		return "Capy"
	case TargetClaudeDesktop:
		return "Claude Desktop"
	case TargetClaudeCode:
		return "Claude Code"
	default:
		return "Antigravity"
	}
}

// FindCapyAppAsar 尝试探测 Capy 桌面版的默认 app.asar 路径。
func FindCapyAppAsar() string {
	localAppData := os.Getenv("LOCALAPPDATA")
	candidates := []string{
		filepath.Join(localAppData, "Programs", "Capy", "resources", "app.asar"),
		filepath.Join(localAppData, "Programs", "capy", "resources", "app.asar"),
		filepath.Join(os.Getenv("ProgramFiles"), "Capy", "resources", "app.asar"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Capy", "resources", "app.asar"),
	}

	for _, p := range candidates {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}

	if localAppData != "" {
		return filepath.Join(localAppData, "Programs", "Capy", "resources", "app.asar")
	}
	return ""
}

// FindAppAsarFor 按目标应用探测默认核心文件路径。
func FindAppAsarFor(target string) string {
	switch NormalizeTarget(target) {
	case TargetCapy:
		return FindCapyAppAsar()
	case TargetClaudeDesktop:
		return FindClaudeDesktopAppAsar()
	case TargetClaudeCode:
		return FindClaudeCodeCorePath()
	default:
		return FindAppAsar()
	}
}

// GetExecutablePathFor 按目标应用返回可执行文件路径。
func GetExecutablePathFor(target, asarPath string) string {
	appDir := filepath.Dir(filepath.Dir(asarPath))
	if NormalizeTarget(target) == TargetClaudeDesktop {
		return claudeDesktopExePath(asarPath)
	}
	if NormalizeTarget(target) == TargetClaudeCode {
		return asarPath
	}
	if NormalizeTarget(target) == TargetCapy {
		for _, name := range []string{"Capy.exe", "capy.exe"} {
			exe := filepath.Join(appDir, name)
			if fi, err := os.Stat(exe); err == nil && !fi.IsDir() {
				return exe
			}
		}
		return filepath.Join(appDir, "Capy.exe")
	}
	for _, name := range []string{"Antigravity.exe", "antigravity.exe"} {
		exe := filepath.Join(appDir, name)
		if fi, err := os.Stat(exe); err == nil && !fi.IsDir() {
			return exe
		}
	}
	return filepath.Join(appDir, "Antigravity.exe")
}

func processNameFor(target string) string {
	switch NormalizeTarget(target) {
	case TargetCapy:
		return "capy.exe"
	case TargetClaudeDesktop:
		return "claude.exe"
	case TargetClaudeCode:
		return "claude.exe"
	default:
		return "antigravity.exe"
	}
}

// CloseProcessFor 关闭目标应用正在运行的进程。
func CloseProcessFor(target string) error {
	if NormalizeTarget(target) == TargetClaudeDesktop {
		return closeClaudeDesktopProcesses()
	}
	if NormalizeTarget(target) == TargetClaudeCode {
		return nil
	}
	if NormalizeTarget(target) == TargetCapy {
		return enumProcesses(func(pid uint32, name string) bool {
			if strings.EqualFold(name, "capy.exe") {
				hProcess, _, _ := procOpenProcess.Call(uintptr(PROCESS_TERMINATE), 0, uintptr(pid))
				if hProcess != 0 {
					procTerminateProcess.Call(hProcess, 1)
					procCloseHandle.Call(hProcess)
				}
			}
			return true
		})
	}
	return CloseAntigravityProcess()
}

// CheckStatusFor 按目标应用检查核心文件状态。
func CheckStatusFor(target, asarPath string) AppStatus {
	status := AppStatus{}
	normalized := NormalizeTarget(target)
	if normalized == TargetClaudeDesktop {
		if fi, err := os.Stat(asarPath); err == nil && !fi.IsDir() {
			status.AsarExists = true
		}
		status.IsLocalized = isClaudeDesktopLocalized(asarPath)
		status.BackupExists = hasClaudeDesktopBackup(asarPath)
		status.IsRunning, _ = IsProcessRunning("claude.exe")
		if !status.IsRunning {
			status.IsRunning, _ = IsProcessRunning("cowork-svc.exe")
		}
		return status
	}
	if normalized == TargetClaudeCode {
		if fi, err := os.Stat(asarPath); err == nil && !fi.IsDir() {
			status.AsarExists = true
		}
		status.IsLocalized = isClaudeCodeLocalized(asarPath)
		status.BackupExists = hasClaudeCodeBackup(asarPath)
		status.IsRunning = false
		return status
	}
	if fi, err := os.Stat(asarPath); err == nil && !fi.IsDir() {
		status.AsarExists = true
		status.IsLocalized = isLocalizedAsarFor(target, asarPath)
	}
	if normalized == TargetCapy && isLocalizedCapyRenderer(asarPath) {
		status.IsLocalized = true
	}
	if fi, err := os.Stat(GetBackupPath(asarPath)); err == nil && !fi.IsDir() {
		status.BackupExists = true
	}
	if normalized == TargetCapy && hasCapyRendererBackup(asarPath) {
		status.BackupExists = true
	}
	status.IsRunning, _ = IsProcessRunning(processNameFor(target))
	return status
}

func isLocalizedAsarFor(target, filePath string) bool {
	switch NormalizeTarget(target) {
	case TargetCapy:
		return isLocalizedCapyAsar(filePath)
	case TargetClaudeDesktop:
		return isClaudeDesktopLocalized(filePath)
	case TargetClaudeCode:
		return isClaudeCodeLocalized(filePath)
	default:
		return isLocalizedAsar(filePath)
	}
}

func ensureProcessClosedFor(target string, logFn func(string), opts *PatchOptions) error {
	if opts != nil && opts.SkipProcessCheck {
		return nil
	}
	if NormalizeTarget(target) == TargetClaudeCode {
		return nil
	}

	display := TargetDisplayName(target)
	running, _ := IsProcessRunning(processNameFor(target))
	if !running {
		return nil
	}

	if opts != nil && opts.AutoCloseProcess {
		logFn(fmt.Sprintf("[*] 检测到 %s 正在运行，正在关闭进程以防文件被占用...", display))
		_ = CloseProcessFor(target)
		logFn("[OK] 进程已关闭。")
		return nil
	}

	return fmt.Errorf("检测到 %s 正在运行中！\n请先保存工作并退出 %s，再执行汉化或还原操作（避免文件锁定冲突）。", display, display)
}

// ApplyPatchFor 按目标应用安装汉化补丁。
func ApplyPatchFor(target, asarPath string, patchesFS fs.FS, logFn func(string), opts *PatchOptions) error {
	switch NormalizeTarget(target) {
	case TargetCapy:
		return applyCapyPatch(asarPath, patchesFS, logFn, opts)
	case TargetClaudeDesktop:
		return applyClaudeDesktopPatch(asarPath, patchesFS, logFn, opts)
	case TargetClaudeCode:
		return applyClaudeCodePatch(asarPath, patchesFS, logFn, opts)
	default:
		return ApplyPatch(asarPath, patchesFS, logFn, opts)
	}
}

// RestoreOriginalFor 按目标应用从备份还原英文原版。
func RestoreOriginalFor(target, asarPath string, logFn func(string), opts *PatchOptions) error {
	if logFn == nil {
		logFn = func(string) {}
	}
	if NormalizeTarget(target) == TargetClaudeDesktop {
		return restoreClaudeDesktopPatch(asarPath, logFn, opts)
	}
	if NormalizeTarget(target) == TargetClaudeCode {
		return restoreClaudeCodePatch(asarPath, logFn, opts)
	}

	backupPath := GetBackupPath(asarPath)
	backupExists := false
	if fi, err := os.Stat(backupPath); err == nil && !fi.IsDir() {
		backupExists = true
	}
	if !backupExists {
		if NormalizeTarget(target) == TargetCapy && !isLocalizedCapyAsar(asarPath) && isLocalizedCapyRenderer(asarPath) {
			if err := ensureProcessClosedFor(target, logFn, opts); err != nil {
				return err
			}
			logFn("[!] 未找到 app.asar 备份，仅还原 Capy 渲染层汉化...")
			if err := restoreCapyRendererPatch(asarPath, logFn); err != nil {
				return err
			}
			logFn("[OK] Capy 渲染层汉化已还原。")
			return nil
		}
		return fmt.Errorf("未找到备份文件：%s\n无法进行还原。", backupPath)
	}

	if isLocalizedAsarFor(target, backupPath) {
		return fmt.Errorf("检测到备份文件 %s 本身包含汉化代码，无法直接还原！", backupPath)
	}

	if err := ensureProcessClosedFor(target, logFn, opts); err != nil {
		return err
	}

	logFn("[*] 正在从安全备份还原原始官方 app.asar...")
	if err := copyFile(backupPath, asarPath); err != nil {
		return fmt.Errorf("还原文件失败: %w", err)
	}

	if NormalizeTarget(target) == TargetCapy {
		if err := restoreCapyRendererPatch(asarPath, logFn); err != nil {
			logFn(fmt.Sprintf("[!] 渲染层还原出现警告: %v", err))
		}
	}

	logFn("[OK] 还原成功！已恢复为官方英文原版。")
	return nil
}

// LaunchAppFor 按目标应用启动主程序。
func LaunchAppFor(target, asarPath string) error {
	if NormalizeTarget(target) == TargetClaudeCode {
		return launchClaudeCode(asarPath)
	}
	exePath := GetExecutablePathFor(target, asarPath)
	if fi, err := os.Stat(exePath); err != nil || fi.IsDir() {
		return fmt.Errorf("未找到 %s 可执行文件：%s", TargetDisplayName(target), exePath)
	}

	cmd := exec.Command(exePath)
	cmd.Dir = filepath.Dir(exePath)
	return cmd.Start()
}

// CleanAppCacheFor 按目标应用清理临时缓存。
func CleanAppCacheFor(target string, logFn func(string)) (int, error) {
	switch NormalizeTarget(target) {
	case TargetCapy:
		return cleanCapyCache(logFn)
	case TargetClaudeDesktop:
		return cleanClaudeDesktopCache(logFn)
	case TargetClaudeCode:
		return cleanClaudeCodeCache(logFn)
	default:
		return CleanAppCache(logFn)
	}
}

func cleanCapyCache(logFn func(string)) (int, error) {
	if logFn == nil {
		logFn = func(string) {}
	}
	logFn("[*] 正在扫描并安全清理 Capy 临时渲染与编译缓存...")

	appData := os.Getenv("APPDATA")
	localAppData := os.Getenv("LOCALAPPDATA")

	cacheRoots := []string{
		filepath.Join(appData, "Capy"),
		filepath.Join(appData, "capy"),
		filepath.Join(localAppData, "Capy"),
	}

	targetSubDirs := []string{
		"Cache",
		"Code Cache",
		"GPUCache",
		"DawnGraphiteCache",
		"DawnWebGPUCache",
		"GrShaderCache",
		"ShaderCache",
		"GPUPersistentCache",
		"blob_storage",
	}

	cleanedCount := 0
	for _, root := range cacheRoots {
		if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
			continue
		}
		for _, sub := range targetSubDirs {
			targetPath := filepath.Join(root, sub)
			if fi, err := os.Stat(targetPath); err == nil && fi.IsDir() {
				if err := os.RemoveAll(targetPath); err == nil {
					logFn(fmt.Sprintf("    [+] 已清理临时缓存: %s (%s)", sub, root))
					cleanedCount++
				} else {
					logFn(fmt.Sprintf("    [!] 缓存可能被占用，已跳过: %s", sub))
				}
			}
		}
	}

	logFn(fmt.Sprintf("[OK] 缓存清理完成，共安全清理 %d 处临时目录（用户配置与账号不受影响）。", cleanedCount))
	return cleanedCount, nil
}
