package patcher

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
)

var (
	modshell32        = syscall.NewLazyDLL("shell32.dll")
	procIsUserAnAdmin = modshell32.NewProc("IsUserAnAdmin")
)

func cdIsAdmin() bool {
	ret, _, _ := procIsUserAnAdmin.Call()
	return ret != 0
}

const cdCreateNoWindow = 0x08000000

// cdHiddenCmd 以隐藏窗口方式启动控制台程序，避免 GUI 进程弹出控制台窗口。
func cdHiddenCmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: cdCreateNoWindow}
	return cmd
}

var cdMsixVersionRe = regexp.MustCompile(`^(?:AnthropicPBC\.)?Claude_(\d+(?:\.\d+)+)_`)

// cdMsixPackageNames 从当前用户 AppX 仓库读取 Claude 包名，避免直接枚举受保护的 WindowsApps 目录。
func cdMsixPackageNames() []string {
	var names []string
	seen := map[string]bool{}
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			return
		}
		lower := strings.ToLower(name)
		if !strings.HasPrefix(lower, "claude_") && !strings.HasPrefix(lower, "anthropicpbc.claude_") {
			return
		}
		seen[name] = true
		names = append(names, name)
	}
	const regPath = `HKCU\Software\Classes\Local Settings\Software\Microsoft\Windows\CurrentVersion\AppModel\Repository\Packages`
	if out, err := cdHiddenCmd("reg.exe", "query", regPath).Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(strings.ToUpper(line), "HKEY_") {
				continue
			}
			if idx := strings.LastIndex(line, `\`); idx >= 0 {
				add(line[idx+1:])
			}
		}
	}
	if len(names) == 0 {
		const ps = `Get-AppxPackage | Where-Object { $_.Name -like '*Claude*' -or $_.Publisher -like '*Anthropic*' } | ForEach-Object { $_.PackageFullName }`
		if out, err := cdHiddenCmd("powershell.exe", "-NoProfile", "-Command", ps).Output(); err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				add(line)
			}
		}
	}
	return names
}

// cdMsixClaudeAppDirs 返回已安装的 Claude MSIX 包目录，优先官网版并取最新版本。
func cdMsixClaudeAppDirs() []string {
	names := cdMsixPackageNames()
	if len(names) == 0 {
		return nil
	}
	type pkg struct {
		dir     string
		store   bool
		version []int
	}
	programFiles := os.Getenv("ProgramFiles")
	if programFiles == "" {
		return nil
	}
	var pkgs []pkg
	for _, name := range names {
		dir := filepath.Join(programFiles, "WindowsApps", name)
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			continue
		}
		store := strings.HasPrefix(strings.ToLower(name), "anthropicpbc.claude_")
		var ver []int
		if m := cdMsixVersionRe.FindStringSubmatch(name); len(m) > 1 {
			for _, part := range strings.Split(m[1], ".") {
				n := 0
				fmt.Sscanf(part, "%d", &n)
				ver = append(ver, n)
			}
		}
		pkgs = append(pkgs, pkg{dir: dir, store: store, version: ver})
	}
	sort.SliceStable(pkgs, func(i, j int) bool {
		if pkgs[i].store != pkgs[j].store {
			return !pkgs[i].store
		}
		return cdCompareVersion(pkgs[i].version, pkgs[j].version) > 0
	})
	dirs := make([]string, 0, len(pkgs))
	for _, p := range pkgs {
		dirs = append(dirs, p.dir)
	}
	return dirs
}

func cdDirWritable(dir string) bool {
	fi, err := os.Stat(dir)
	if err != nil || !fi.IsDir() {
		return false
	}
	f, err := os.CreateTemp(dir, ".zh-cn-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func cdFileWritable(path string) bool {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

func cdCurrentUserSID() string {
	out, err := cdHiddenCmd("whoami.exe", "/user", "/fo", "csv", "/nh").Output()
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.TrimSpace(string(out)), ",")
	if len(parts) < 2 {
		return ""
	}
	sid := strings.Trim(strings.TrimSpace(parts[len(parts)-1]), `"`)
	if strings.HasPrefix(sid, "S-") {
		return sid
	}
	return ""
}

// cdEnsureWriteAccess 确保当前用户可写入 Claude Desktop 的 resources 与 app 目录。
// MSIX/WindowsApps 安装默认只读，需要一次 UAC 提权接管所有权并授予当前用户完全控制。
func cdEnsureWriteAccess(resourcesDir string, logFn func(string)) error {
	if logFn == nil {
		logFn = func(string) {}
	}
	appDir := filepath.Dir(resourcesDir)
	var candidates []string
	candidates = append(candidates, resourcesDir, appDir)
	if fi, err := os.Stat(filepath.Join(resourcesDir, "ion-dist")); err == nil && fi.IsDir() {
		candidates = append(candidates, filepath.Join(resourcesDir, "ion-dist"))
	}
	var needGrant []string
	for _, p := range candidates {
		if fi, err := os.Stat(p); err == nil && fi.IsDir() && !cdDirWritable(p) {
			needGrant = append(needGrant, p)
		}
	}
	if len(needGrant) == 0 {
		return nil
	}
	logFn("[*] 检测到 Claude Desktop 位于受保护目录（MSIX/WindowsApps），正在请求管理员权限以获取写入权限...")
	logFn("    [提示] 将接管安装目录所有权并授予当前用户完全控制；Claude 升级或重装后系统会重置。")
	if err := cdGrantWriteAccess(needGrant); err != nil {
		return err
	}
	for _, p := range needGrant {
		if !cdDirWritable(p) {
			return fmt.Errorf("已尝试获取写入权限，但仍无法写入：%s", p)
		}
	}
	for _, f := range []string{
		filepath.Join(resourcesDir, "app.asar"),
		filepath.Join(resourcesDir, "ion-dist.asar"),
		filepath.Join(resourcesDir, "cowork-svc.exe"),
		claudeDesktopExePathFromResources(resourcesDir),
	} {
		if f == "" {
			continue
		}
		if fi, err := os.Stat(f); err == nil && !fi.IsDir() && !cdFileWritable(f) {
			return fmt.Errorf("已尝试获取写入权限，但仍无法写入：%s", f)
		}
	}
	logFn("[+] 已获取 Claude Desktop 安装目录写入权限。")
	return nil
}

func cdGrantWriteAccess(paths []string) error {
	sid := cdCurrentUserSID()
	if sid == "" {
		return fmt.Errorf("无法获取当前用户 SID，无法提升 Claude Desktop 目录写入权限")
	}
	var sb strings.Builder
	sb.WriteString("$ErrorActionPreference = 'SilentlyContinue'\n")
	sb.WriteString("$sid = '*" + sid + "'\n")
	sb.WriteString("$paths = @(\n")
	for _, p := range paths {
		sb.WriteString("  '" + strings.ReplaceAll(p, "'", "''") + "'\n")
	}
	sb.WriteString(")\n")
	sb.WriteString(`function Test-Writable($dir) {
  try {
    $probe = Join-Path $dir ('.zh-cn-write-test-' + [guid]::NewGuid().ToString('N'))
    [IO.File]::WriteAllText($probe, 'probe')
    [IO.File]::Delete($probe)
    return $true
  } catch { return $false }
}
function Test-FileWritable($file) {
  try {
    $fs = [IO.File]::Open($file, 'Open', 'ReadWrite', 'Read')
    $fs.Dispose()
    return $true
  } catch { return $false }
}
foreach ($p in $paths) {
  if (-not (Test-Path -LiteralPath $p)) { continue }
  if (Test-Path -LiteralPath $p -PathType Container) {
    & takeown.exe /f $p /a 2>&1 | Out-Null
    & icacls.exe $p /grant "${sid}:(OI)(CI)F" /C 2>&1 | Out-Null
    $ok = (Test-Writable $p)
    if ($ok) {
      foreach ($f in @(Get-ChildItem -LiteralPath $p -File -ErrorAction SilentlyContinue)) {
        if (-not (Test-FileWritable $f.FullName)) { $ok = $false; break }
      }
    }
    if (-not $ok) {
      & takeown.exe /f $p /r /d y 2>&1 | Out-Null
      & icacls.exe $p /grant "${sid}:(OI)(CI)F" /T /C 2>&1 | Out-Null
    }
  } else {
    & takeown.exe /f $p /a 2>&1 | Out-Null
    & icacls.exe $p /grant "${sid}:F" /C 2>&1 | Out-Null
  }
}
`)
	scriptFile, err := os.CreateTemp("", "agenttocn-acl-*.ps1")
	if err != nil {
		return fmt.Errorf("创建权限脚本失败: %w", err)
	}
	scriptPath := scriptFile.Name()
	defer os.Remove(scriptPath)
	if _, err := scriptFile.WriteString("\ufeff" + sb.String()); err != nil {
		scriptFile.Close()
		return fmt.Errorf("写入权限脚本失败: %w", err)
	}
	if err := scriptFile.Close(); err != nil {
		return fmt.Errorf("写入权限脚本失败: %w", err)
	}

	var cmd *exec.Cmd
	if cdIsAdmin() {
		cmd = cdHiddenCmd("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath)
	} else {
		argLine := fmt.Sprintf(`-NoProfile -ExecutionPolicy Bypass -File "%s"`, scriptPath)
		launcher := fmt.Sprintf("try { $p = Start-Process -FilePath 'powershell.exe' -Verb RunAs -Wait -PassThru -WindowStyle Hidden -ErrorAction Stop -ArgumentList '%s' } catch { Write-Output $_.Exception.Message; exit 1 }; if ($null -eq $p) { exit 1 }; exit $p.ExitCode", strings.ReplaceAll(argLine, "'", "''"))
		cmd = cdHiddenCmd("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", launcher)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("获取管理员权限失败（可能已取消 UAC 授权）: %s", msg)
	}
	return nil
}
