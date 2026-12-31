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

type AppStatus struct {
	AsarExists   bool
	BackupExists bool
	IsLocalized  bool
	IsRunning    bool
}

type PatchOptions struct {
	AutoCloseProcess bool
	SkipProcessCheck bool
}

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

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func FindAppAsarFor(target string) string {
	target = NormalizeTarget(target)
	switch target {
	case TargetClaudeDesktop:
		return FindClaudeDesktopAppAsar()
	case TargetClaudeCode:
		return FindClaudeCodeCorePath()
	}

	local := os.Getenv("LOCALAPPDATA")
	name := "Antigravity"
	if target == TargetCapy {
		name = "Capy"
	}
	userPath := filepath.Join(local, "Programs", name, "resources", "app.asar")
	lowerPath := filepath.Join(local, "Programs", strings.ToLower(name), "resources", "app.asar")
	programFiles := filepath.Join(os.Getenv("ProgramFiles"), name, "resources", "app.asar")
	programFiles86 := filepath.Join(os.Getenv("ProgramFiles(x86)"), name, "resources", "app.asar")
	candidates := []string{lowerPath, programFiles, programFiles86, userPath}
	if target == TargetCapy {
		candidates = []string{userPath, lowerPath, programFiles, programFiles86}
	}
	for _, path := range candidates {
		if fileExists(path) {
			return path
		}
	}
	if local == "" {
		return ""
	}
	return candidates[0]
}

func GetExecutablePathFor(target, corePath string) string {
	name := "Antigravity.exe"
	switch NormalizeTarget(target) {
	case TargetCapy:
		name = "Capy.exe"
	case TargetClaudeDesktop:
		return claudeDesktopExePath(corePath)
	case TargetClaudeCode:
		return corePath
	}
	appDir := filepath.Dir(filepath.Dir(corePath))
	primary := filepath.Join(appDir, name)
	lower := filepath.Join(appDir, strings.ToLower(name))
	if !fileExists(primary) && fileExists(lower) {
		return lower
	}
	return primary
}

func LaunchAppFor(target, corePath string) error {
	if NormalizeTarget(target) == TargetClaudeCode {
		return launchClaudeCode(corePath)
	}
	exePath := GetExecutablePathFor(target, corePath)
	if !fileExists(exePath) {
		return fmt.Errorf("未找到 %s 可执行文件：%s", TargetDisplayName(target), exePath)
	}
	cmd := exec.Command(exePath)
	cmd.Dir = filepath.Dir(exePath)
	return cmd.Start()
}

func CheckStatusFor(target, corePath string) AppStatus {
	target = NormalizeTarget(target)
	status := AppStatus{AsarExists: fileExists(corePath)}
	switch target {
	case TargetClaudeCode:
		status.IsLocalized = isClaudeCodeLocalized(corePath)
		status.BackupExists = hasClaudeCodeBackup(corePath)
		return status
	case TargetClaudeDesktop:
		status.IsLocalized = isClaudeDesktopLocalized(corePath)
		status.BackupExists = hasClaudeDesktopBackup(corePath)
	default:
		status.IsLocalized = status.AsarExists && isLocalizedAsarFor(target, corePath)
		status.BackupExists = fileExists(GetBackupPath(corePath))
		if target == TargetCapy {
			status.IsLocalized = status.IsLocalized || isLocalizedCapyRenderer(corePath)
			status.BackupExists = status.BackupExists || hasCapyRendererBackup(corePath)
		}
	}
	status.IsRunning, _ = IsProcessRunning(processNameFor(target))
	if target == TargetClaudeDesktop && !status.IsRunning {
		status.IsRunning, _ = IsProcessRunning("cowork-svc.exe")
	}
	return status
}

func ApplyPatchFor(target, corePath string, patchesFS fs.FS, logFn func(string), opts *PatchOptions) error {
	if logFn == nil {
		logFn = func(string) {}
	}
	target = NormalizeTarget(target)
	if target != TargetClaudeCode && !fileExists(corePath) {
		return fmt.Errorf("未找到 app.asar 文件：%s", corePath)
	}
	if target == TargetClaudeDesktop && claudeDesktopFrontendMode(filepath.Dir(corePath)) == "" {
		return fmt.Errorf("未找到 Claude 前端资源（ion-dist 或 ion-dist.asar）：%s", filepath.Dir(corePath))
	}
	if target == TargetCapy {
		if err := checkCapyRenderer(capyRendererDir(corePath)); err != nil {
			return err
		}
	}
	// 发布版只在安装时准备当前目标的词典，且必须先于关闭进程、提权、备份和插件同步。
	if source, ok := patchesFS.(interface {
		ForTarget(string, func(string)) (fs.FS, error)
	}); ok {
		var err error
		patchesFS, err = source.ForTarget(target, logFn)
		if err != nil {
			return err
		}
	}
	if target == TargetClaudeCode {
		return applyClaudeCodePatch(corePath, patchesFS, logFn)
	}
	if target == TargetClaudeDesktop {
		return applyClaudeDesktopPatch(corePath, patchesFS, logFn, opts)
	}
	if err := ensureProcessClosedFor(target, logFn, opts); err != nil {
		return err
	}
	if target == TargetCapy {
		return applyCapyPatch(corePath, patchesFS, logFn)
	}
	return applyAntigravityPatch(corePath, patchesFS, logFn)
}

func RestoreOriginalFor(target, corePath string, logFn func(string), opts *PatchOptions) error {
	if logFn == nil {
		logFn = func(string) {}
	}
	target = NormalizeTarget(target)
	switch target {
	case TargetClaudeDesktop:
		return restoreClaudeDesktopPatch(corePath, logFn, opts)
	case TargetClaudeCode:
		return restoreClaudeCodePatch(corePath, logFn)
	default:
		return restoreAsar(target, corePath, logFn, opts)
	}
}

func CleanAppCacheFor(target string, logFn func(string)) (int, error) {
	if logFn == nil {
		logFn = func(string) {}
	}
	target = NormalizeTarget(target)
	roaming, local := os.Getenv("APPDATA"), os.Getenv("LOCALAPPDATA")
	var roots []string
	dirs := []string{"Cache", "Code Cache", "GPUCache", "DawnGraphiteCache", "DawnWebGPUCache"}
	switch target {
	case TargetCapy:
		roots = []string{filepath.Join(roaming, "Capy"), filepath.Join(roaming, "capy"), filepath.Join(local, "Capy")}
		dirs = append(dirs, "GrShaderCache", "ShaderCache", "GPUPersistentCache")
	case TargetClaudeDesktop:
		roots = []string{filepath.Join(roaming, "Claude"), filepath.Join(roaming, "Claude-3p"), filepath.Join(local, "AnthropicClaude")}
		dirs = append(dirs, "GrShaderCache", "ShaderCache")
	case TargetClaudeCode:
		roots = []string{filepath.Join(local, "claude-cli-nodejs"), filepath.Join(os.Getenv("TEMP"), "claude-zh-cn")}
	default:
		roots = []string{filepath.Join(roaming, "Antigravity"), filepath.Join(roaming, "antigravity"), filepath.Join(local, "antigravity")}
	}
	dirs = append(dirs, "blob_storage")
	reportSkipped := target == TargetAntigravity || target == TargetCapy
	if reportSkipped {
		logFn(fmt.Sprintf("[*] 正在扫描并安全清理 %s 临时渲染与编译缓存...", TargetDisplayName(target)))
	} else {
		logFn(fmt.Sprintf("[*] 正在扫描并安全清理 %s 临时缓存...", TargetDisplayName(target)))
	}

	cleaned := 0
	for _, root := range roots {
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			continue
		}
		for _, dir := range dirs {
			path := filepath.Join(root, dir)
			if info, err := os.Stat(path); err != nil || !info.IsDir() {
				continue
			}
			if err := os.RemoveAll(path); err == nil {
				logFn(fmt.Sprintf("    [+] 已清理临时缓存: %s (%s)", dir, root))
				cleaned++
			} else if reportSkipped {
				logFn(fmt.Sprintf("    [!] 缓存可能被占用，已跳过: %s", dir))
			}
		}
	}
	logFn(fmt.Sprintf("[OK] 缓存清理完成，共安全清理 %d 处临时目录（用户配置与账号不受影响）。", cleaned))
	return cleaned, nil
}
