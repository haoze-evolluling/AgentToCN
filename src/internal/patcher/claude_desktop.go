package patcher

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"agenttocn/internal/asar"
)

// 本文件移植 javaht/claude-desktop-zh-cn 的 Windows 安装/卸载主流程：
// 路径探测、备份集、语言资源部署、app.asar 壳层词库改写、Claude.exe 哈希同步与还原。

func claudeDesktopFrontendMode(resourcesDir string) string {
	if fi, err := os.Stat(filepath.Join(resourcesDir, "ion-dist.asar")); err == nil && !fi.IsDir() {
		return "asar"
	}
	if fi, err := os.Stat(filepath.Join(resourcesDir, "ion-dist")); err == nil && fi.IsDir() {
		return "dir"
	}
	return ""
}

func claudeDesktopExePathFromResources(resourcesDir string) string {
	appDir := filepath.Dir(resourcesDir)
	for _, candidate := range []string{
		filepath.Join(appDir, "Claude.exe"),
		filepath.Join(appDir, "claude.exe"),
		filepath.Join(appDir, "app", "Claude.exe"),
		filepath.Join(appDir, "app", "claude.exe"),
	} {
		if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
			return candidate
		}
	}
	return ""
}

func claudeDesktopExePath(asarPath string) string {
	resourcesDir := filepath.Dir(asarPath)
	if exe := claudeDesktopExePathFromResources(resourcesDir); exe != "" {
		return exe
	}
	return filepath.Join(filepath.Dir(resourcesDir), "Claude.exe")
}

func cdAppDirHasFrontend(appDir string) (string, bool) {
	for _, resources := range []string{
		filepath.Join(appDir, "resources"),
		filepath.Join(appDir, "app", "resources"),
	} {
		if fi, err := os.Stat(resources); err == nil && fi.IsDir() && claudeDesktopFrontendMode(resources) != "" {
			return resources, true
		}
	}
	return "", false
}

func cdVersionFromAppDir(name string) []int {
	re := regexp.MustCompile(`^app-(\d+(?:\.\d+){1,3})$`)
	m := re.FindStringSubmatch(name)
	if len(m) < 2 {
		return nil
	}
	parts := strings.Split(m[1], ".")
	nums := make([]int, len(parts))
	for i, p := range parts {
		n, _ := strconv.Atoi(p)
		nums[i] = n
	}
	return nums
}

func cdCompareVersion(a, b []int) int {
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		av, bv := 0, 0
		if i < len(a) {
			av = a[i]
		}
		if i < len(b) {
			bv = b[i]
		}
		if av > bv {
			return 1
		}
		if av < bv {
			return -1
		}
	}
	return 0
}

// FindClaudeDesktopAppAsar 探测 Claude Desktop 的 resources/app.asar 路径。
func FindClaudeDesktopAppAsar() string {
	// 1. 显式自定义路径
	for _, envName := range []string{"CLAUDE_PATH", "CLAUDE_ZH_CUSTOM_PATH"} {
		custom := strings.TrimSpace(os.Getenv(envName))
		if custom == "" {
			continue
		}
		if fi, err := os.Stat(custom); err == nil && !fi.IsDir() {
			if strings.EqualFold(filepath.Base(custom), "app.asar") {
				return custom
			}
		}
		for _, resources := range []string{custom, filepath.Join(custom, "resources"), filepath.Join(custom, "app", "resources")} {
			if fi, err := os.Stat(resources); err == nil && fi.IsDir() && claudeDesktopFrontendMode(resources) != "" {
				return filepath.Join(resources, "app.asar")
			}
		}
	}

	// 2. 官方 Squirrel 解包目录 %LOCALAPPDATA%\AnthropicClaude\app-*
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData != "" {
		base := filepath.Join(localAppData, "AnthropicClaude")
		if entries, err := os.ReadDir(base); err == nil {
			type candidate struct {
				path string
				ver  []int
			}
			var candidates []candidate
			for _, entry := range entries {
				if !entry.IsDir() {
					continue
				}
				ver := cdVersionFromAppDir(entry.Name())
				if ver == nil {
					continue
				}
				appDir := filepath.Join(base, entry.Name())
				if _, err := os.Stat(filepath.Join(appDir, ".dead")); err == nil {
					continue
				}
				if _, err := os.Stat(filepath.Join(appDir, "Claude.exe")); err != nil {
					continue
				}
				if _, ok := cdAppDirHasFrontend(appDir); !ok {
					continue
				}
				candidates = append(candidates, candidate{path: appDir, ver: ver})
			}
			sort.SliceStable(candidates, func(i, j int) bool {
				return cdCompareVersion(candidates[i].ver, candidates[j].ver) > 0
			})
			if len(candidates) > 0 {
				if resources, ok := cdAppDirHasFrontend(candidates[0].path); ok {
					return filepath.Join(resources, "app.asar")
				}
			}
		}
	}

	// 3. Scoop 安装目录
	home := claudeUserHome()
	scoopRoots := []string{os.Getenv("SCOOP"), os.Getenv("SCOOP_GLOBAL"), filepath.Join(home, "scoop")}
	for _, root := range scoopRoots {
		if root == "" {
			continue
		}
		for _, appName := range []string{"claude", "claude-desktop", "AnthropicClaude"} {
			appBase := filepath.Join(root, "apps", appName)
			for _, candidate := range []string{filepath.Join(appBase, "current")} {
				if resources, ok := cdAppDirHasFrontend(candidate); ok {
					return filepath.Join(resources, "app.asar")
				}
			}
			if entries, err := os.ReadDir(appBase); err == nil {
				var dirs []string
				for _, entry := range entries {
					if entry.IsDir() && entry.Name() != "current" {
						dirs = append(dirs, filepath.Join(appBase, entry.Name()))
					}
				}
				sort.Sort(sort.Reverse(sort.StringSlice(dirs)))
				for _, dir := range dirs {
					if resources, ok := cdAppDirHasFrontend(dir); ok {
						return filepath.Join(resources, "app.asar")
					}
				}
			}
		}
	}

	// 4. 官网 MSIX / 商店版 / 常见安装目录
	var otherCandidates []string
	if localAppData != "" {
		otherCandidates = append(otherCandidates,
			filepath.Join(localAppData, "Programs", "Claude"),
			filepath.Join(localAppData, "AnthropicClaude", "app"),
		)
	}
	otherCandidates = append(otherCandidates, cdMsixClaudeAppDirs()...)
	if programFiles := os.Getenv("ProgramFiles"); programFiles != "" {
		otherCandidates = append(otherCandidates, filepath.Join(programFiles, "Claude"))
		windowsApps := filepath.Join(programFiles, "WindowsApps")
		if entries, err := os.ReadDir(windowsApps); err == nil {
			for _, entry := range entries {
				if entry.IsDir() && strings.Contains(strings.ToLower(entry.Name()), "claude") {
					otherCandidates = append(otherCandidates, filepath.Join(windowsApps, entry.Name()))
				}
			}
		}
	}
	for _, candidate := range otherCandidates {
		if resources, ok := cdAppDirHasFrontend(candidate); ok {
			return filepath.Join(resources, "app.asar")
		}
	}

	if localAppData != "" {
		return filepath.Join(localAppData, "AnthropicClaude", "app", "resources", "app.asar")
	}
	return ""
}

func cdBackupRoot(resourcesDir string) string {
	return filepath.Join(resourcesDir, ".zh-cn-backups")
}

func isClaudeDesktopLocalized(asarPath string) bool {
	resourcesDir := filepath.Dir(asarPath)
	if fi, err := os.Stat(filepath.Join(resourcesDir, "zh-CN.json")); err == nil && !fi.IsDir() {
		return true
	}
	if fi, err := os.Stat(filepath.Join(resourcesDir, "ion-dist", "i18n", "zh-CN.json")); err == nil && !fi.IsDir() {
		return true
	}
	return false
}

func hasClaudeDesktopBackup(asarPath string) bool {
	root := cdBackupRoot(filepath.Dir(asarPath))
	entries, err := os.ReadDir(root)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.IsDir() {
			return true
		}
	}
	return false
}

func closeClaudeDesktopProcesses() error {
	return enumProcesses(func(pid uint32, name string) bool {
		lower := strings.ToLower(name)
		if lower == "claude.exe" || lower == "cowork-svc.exe" {
			hProcess, _, _ := procOpenProcess.Call(uintptr(PROCESS_TERMINATE), 0, uintptr(pid))
			if hProcess != 0 {
				procTerminateProcess.Call(hProcess, 1)
				procCloseHandle.Call(hProcess)
			}
		}
		return true
	})
}

func launchClaudeDesktop(asarPath string) error {
	exePath := claudeDesktopExePath(asarPath)
	if fi, err := os.Stat(exePath); err != nil || fi.IsDir() {
		return fmt.Errorf("未找到 Claude Desktop 可执行文件：%s", exePath)
	}
	cmd := exec.Command(exePath)
	cmd.Dir = filepath.Dir(exePath)
	return cmd.Start()
}

func cleanClaudeDesktopCache(logFn func(string)) (int, error) {
	if logFn == nil {
		logFn = func(string) {}
	}
	logFn("[*] 正在扫描并安全清理 Claude Desktop 临时缓存...")
	appData := os.Getenv("APPDATA")
	localAppData := os.Getenv("LOCALAPPDATA")
	roots := []string{
		filepath.Join(appData, "Claude"),
		filepath.Join(appData, "Claude-3p"),
		filepath.Join(localAppData, "AnthropicClaude"),
	}
	subDirs := []string{"Cache", "Code Cache", "GPUCache", "DawnGraphiteCache", "DawnWebGPUCache", "GrShaderCache", "ShaderCache", "blob_storage"}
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

// ---- 备份集 ----

type cdBackupSet struct {
	resourcesDir string
	appDir       string
	root         string
}

func cdNewBackupSet(resourcesDir string) (*cdBackupSet, error) {
	root := cdBackupRoot(resourcesDir)
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, fmt.Errorf("创建备份根目录失败: %w", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, entry.Name())
		}
	}
	sort.Strings(dirs)
	setPath := ""
	if len(dirs) > 0 {
		setPath = filepath.Join(root, dirs[0])
	} else {
		stamp := time.Now().Format("20060102-150405")
		setPath = filepath.Join(root, stamp)
		for suffix := 1; ; suffix++ {
			if _, err := os.Stat(setPath); os.IsNotExist(err) {
				break
			}
			setPath = filepath.Join(root, fmt.Sprintf("%s-%d", stamp, suffix))
		}
		if err := os.MkdirAll(setPath, 0755); err != nil {
			return nil, fmt.Errorf("创建备份集失败: %w", err)
		}
	}
	return &cdBackupSet{resourcesDir: resourcesDir, appDir: filepath.Dir(resourcesDir), root: setPath}, nil
}

func (b *cdBackupSet) backupResourceFile(rel string) error {
	src := filepath.Join(b.resourcesDir, filepath.FromSlash(rel))
	if fi, err := os.Stat(src); err != nil || fi.IsDir() {
		return nil
	}
	dst := filepath.Join(b.root, filepath.FromSlash(rel))
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return copyFile(src, dst)
}

func (b *cdBackupSet) backupAppFile(absPath string) error {
	rel, err := filepath.Rel(b.appDir, absPath)
	if err != nil || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("备份目标不在 Claude app 目录内: %s", absPath)
	}
	dst := filepath.Join(b.root, "_app", rel)
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return copyFile(absPath, dst)
}

func cdFilesEqual(a, b string) bool {
	fa, err := os.Open(a)
	if err != nil {
		return false
	}
	defer fa.Close()
	fb, err := os.Open(b)
	if err != nil {
		return false
	}
	defer fb.Close()
	ia, err := fa.Stat()
	if err != nil {
		return false
	}
	ib, err := fb.Stat()
	if err != nil || ia.Size() != ib.Size() {
		return false
	}
	bufA := make([]byte, 1024*1024)
	bufB := make([]byte, 1024*1024)
	for {
		na, errA := io.ReadFull(fa, bufA)
		nb, errB := io.ReadFull(fb, bufB)
		if na != nb || !bytes.Equal(bufA[:na], bufB[:nb]) {
			return false
		}
		if errA == io.EOF || errA == io.ErrUnexpectedEOF {
			return errB == io.EOF || errB == io.ErrUnexpectedEOF
		}
		if errA != nil || errB != nil {
			return false
		}
	}
}

func cdRestoreLatestBackup(resourcesDir string, logFn func(string)) error {
	root := cdBackupRoot(resourcesDir)
	entries, err := os.ReadDir(root)
	if err != nil {
		logFn("    [!] 未找到中文补丁备份，跳过文件还原。")
		return nil
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, entry.Name())
		}
	}
	if len(dirs) == 0 {
		logFn("    [!] 未找到中文补丁备份，跳过文件还原。")
		return nil
	}
	sort.Strings(dirs)
	backupDir := filepath.Join(root, dirs[0])
	appDir := filepath.Dir(resourcesDir)
	type item struct {
		src   string
		dst   string
		rel   string
		isApp bool
	}
	var items []item
	err = filepath.WalkDir(backupDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(backupDir, p)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		it := item{src: p, rel: relSlash}
		if strings.HasPrefix(relSlash, "_app/") {
			it.isApp = true
			it.dst = filepath.Join(appDir, filepath.FromSlash(strings.TrimPrefix(relSlash, "_app/")))
		} else {
			it.dst = filepath.Join(resourcesDir, rel)
		}
		items = append(items, it)
		return nil
	})
	if err != nil {
		return err
	}
	for _, it := range items {
		if fi, err := os.Stat(it.src); err != nil || fi.Size() == 0 {
			return fmt.Errorf("备份文件不完整，已中止恢复: %s", it.src)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		return !items[i].isApp && items[j].isApp
	})
	for _, it := range items {
		if fi, err := os.Stat(it.dst); err == nil && !fi.IsDir() && cdFilesEqual(it.dst, it.src) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(it.dst), 0755); err != nil {
			return err
		}
		if err := copyFile(it.src, it.dst); err != nil {
			return fmt.Errorf("还原 %s 失败: %w", it.rel, err)
		}
		logFn(fmt.Sprintf("    [+] 已还原: %s", it.rel))
	}
	return nil
}

// ---- app.asar 壳层词库改写 ----

func cdPatchDesktopShellLocale(resourcesDir string, backupSet *cdBackupSet, logFn func(string)) error {
	asarPath := filepath.Join(resourcesDir, "app.asar")
	if fi, err := os.Stat(asarPath); err != nil || fi.IsDir() {
		logFn("    [*] 未找到 app.asar，跳过主进程菜单汉化。")
		return nil
	}
	desktopPack, err := os.ReadFile(filepath.Join(resourcesDir, "zh-CN.json"))
	if err != nil {
		logFn("    [*] 未找到桌面词库 zh-CN.json，跳过主进程菜单汉化。")
		return nil
	}
	raw, err := cdReadRawAsar(asarPath)
	if err != nil {
		return err
	}
	fileData, err := os.ReadFile(asarPath)
	if err != nil {
		return err
	}
	entryPaths := cdAsarEntryPaths(raw.header)
	hasEntry := func(p string) bool {
		for _, e := range entryPaths {
			if e == p {
				return true
			}
		}
		return false
	}
	basePath := "resources/i18n/en-US.json"
	if !hasEntry(basePath) {
		logFn("    [*] app.asar 内未找到 resources/i18n/en-US.json，跳过主进程菜单汉化。")
		return nil
	}
	nativeLocalePath := "resources/i18n/zh-CN.json"
	setEntries := map[string][]byte{}
	addEntries := map[string][]byte{}
	changed := 0

	if hasEntry(nativeLocalePath) {
		baseBytes, _ := cdAsarEntryBytes(raw, fileData, basePath)
		nativeBytes, _ := cdAsarEntryBytes(raw, fileData, nativeLocalePath)
		baseObj, err1 := cdParseJSONObject(baseBytes)
		nativeObj, err2 := cdParseJSONObject(nativeBytes)
		overlayObj, err3 := cdParseJSONObject(desktopPack)
		if err1 != nil || err2 != nil || err3 != nil {
			logFn("    [!] 词库不是有效 JSON，跳过主进程菜单汉化。")
			return nil
		}
		additions := map[string]any{}
		for key, rawVal := range overlayObj {
			val, ok := rawVal.(string)
			if !ok || strings.TrimSpace(val) == "" {
				continue
			}
			existingNative, hasNative := nativeObj[key]
			baseVal, hasBase := baseObj[key]
			baseStr := ""
			if hasBase {
				baseStr, _ = baseVal.(string)
			}
			if hasNative {
				if nativeStr, ok := existingNative.(string); ok && strings.TrimSpace(nativeStr) != "" {
					if !hasBase || nativeStr != baseStr {
						continue
					}
				}
			}
			if hasBase && baseStr == val {
				continue
			}
			additions[key] = val
		}
		if len(additions) == 0 {
			logFn("    [OK] app.asar 的 zh-CN 词库已是最新。")
			return nil
		}
		additionsJSON, _ := cdMarshalCompact(additions)
		merged, n, err := cdMergeLocaleJSON(nativeBytes, additionsJSON)
		if err != nil {
			logFn(fmt.Sprintf("    [!] 合并主进程词库失败: %v", err))
			return nil
		}
		if n <= 0 {
			logFn("    [OK] app.asar 的 zh-CN 词库已是最新。")
			return nil
		}
		setEntries[nativeLocalePath] = merged
		changed = n
	} else {
		baseBytes, _ := cdAsarEntryBytes(raw, fileData, basePath)
		merged, n, err := cdMergeLocaleJSON(baseBytes, desktopPack)
		if err != nil {
			logFn(fmt.Sprintf("    [!] 合并主进程词库失败: %v", err))
			return nil
		}
		if n > 0 {
			setEntries[basePath] = merged
			changed = n
		}
		addEntries[nativeLocalePath] = desktopPack
		changed++
	}
	if len(setEntries) == 0 && len(addEntries) == 0 {
		return nil
	}
	if backupSet != nil {
		if err := backupSet.backupResourceFile("app.asar"); err != nil {
			return fmt.Errorf("备份 app.asar 失败: %w", err)
		}
	}
	tempPath := asarPath + ".zh-cn-new"
	_ = os.Remove(tempPath)
	applied, err := cdUpdateAsarEntries(asarPath, tempPath, setEntries, addEntries)
	if err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("改写 app.asar 失败: %w", err)
	}
	if applied > 0 {
		if err := copyFile(tempPath, asarPath); err != nil {
			_ = os.Remove(tempPath)
			return fmt.Errorf("写入 app.asar 失败: %w", err)
		}
	}
	_ = os.Remove(tempPath)
	logFn(fmt.Sprintf("    [+] app.asar 主进程词库已更新（%d 条）。", changed))
	return nil
}

// ---- 安装 / 还原主流程 ----

func cdValidatePatchResources(patchesFS fs.FS) error {
	for _, name := range []string{
		"frontend-zh-CN.json", "frontend-js-zh-CN.json", "frontend-hardcoded-zh-CN.json",
		"desktop-zh-CN.json", "desktop-extra-zh-CN.json", "statsig-zh-CN.json",
		"frame-shell-zh-CN.json", "dynamic-zh-CN.js", "dynamic-zh-CN.json",
		"reverse-zh-CN.js", "frontend-runtime-zh.json", "slash-command-glosses.json",
		"slash-command-menu-patch.json", "frontend-locale-patches.json", "frontend-locale-runtime.js",
	} {
		if _, err := cdReadPatchFile(patchesFS, name); err != nil {
			return err
		}
	}
	return nil
}

func applyClaudeDesktopPatch(asarPath string, patchesFS fs.FS, logFn func(string), opts *PatchOptions) error {
	if logFn == nil {
		logFn = func(string) {}
	}
	if fi, err := os.Stat(asarPath); err != nil || fi.IsDir() {
		return fmt.Errorf("未找到 app.asar 文件：%s", asarPath)
	}
	resourcesDir := filepath.Dir(asarPath)
	mode := claudeDesktopFrontendMode(resourcesDir)
	if mode == "" {
		return fmt.Errorf("未找到 Claude 前端资源（ion-dist 或 ion-dist.asar）：%s", resourcesDir)
	}
	if err := ensureProcessClosedFor(TargetClaudeDesktop, logFn, opts); err != nil {
		return err
	}
	if err := cdEnsureWriteAccess(resourcesDir, logFn); err != nil {
		return err
	}
	if err := cdValidatePatchResources(patchesFS); err != nil {
		return err
	}
	backupSet, err := cdNewBackupSet(resourcesDir)
	if err != nil {
		return err
	}
	logFn(fmt.Sprintf("    [*] 备份集：%s", backupSet.root))

	if mode == "asar" {
		ionAsar := filepath.Join(resourcesDir, "ion-dist.asar")
		logFn("[*] 正在解包 ion-dist.asar 并汉化前端资源...")
		tempDir, err := os.MkdirTemp("", "claude_ion_*")
		if err != nil {
			return fmt.Errorf("创建临时解包目录失败: %w", err)
		}
		defer os.RemoveAll(tempDir)
		if err := asar.Extract(ionAsar, tempDir); err != nil {
			return fmt.Errorf("解包 ion-dist.asar 失败: %w", err)
		}
		if err := cdPatchFrontendTree(tempDir, resourcesDir, patchesFS, nil, logFn); err != nil {
			return err
		}
		if err := cdInstallLanguageFiles(resourcesDir, tempDir, patchesFS, nil, logFn); err != nil {
			return err
		}
		logFn("[*] 正在重新封装 ion-dist.asar...")
		tempAsar := ionAsar + ".zh-cn-new"
		_ = os.Remove(tempAsar)
		if err := asar.Pack(tempDir, tempAsar); err != nil {
			_ = os.Remove(tempAsar)
			return fmt.Errorf("重新封装 ion-dist.asar 失败: %w", err)
		}
		if err := backupSet.backupResourceFile("ion-dist.asar"); err != nil {
			_ = os.Remove(tempAsar)
			return fmt.Errorf("备份 ion-dist.asar 失败: %w", err)
		}
		if err := copyFile(tempAsar, ionAsar); err != nil {
			_ = os.Remove(tempAsar)
			return fmt.Errorf("写入 ion-dist.asar 失败: %w", err)
		}
		_ = os.Remove(tempAsar)
		logFn("    [+] ion-dist.asar 已更新。")
	} else {
		ionDir := filepath.Join(resourcesDir, "ion-dist")
		logFn("[*] 正在汉化 ion-dist 前端资源...")
		if err := cdPatchFrontendTree(ionDir, resourcesDir, patchesFS, backupSet, logFn); err != nil {
			return err
		}
		if err := cdInstallLanguageFiles(resourcesDir, ionDir, patchesFS, backupSet, logFn); err != nil {
			return err
		}
	}

	logFn("[*] 正在汉化主进程菜单词库...")
	if err := cdPatchDesktopShellLocale(resourcesDir, backupSet, logFn); err != nil {
		return err
	}
	logFn("[*] 正在同步 Claude.exe 完整性哈希...")
	if err := cdSyncClaudeExeIntegrity(resourcesDir, backupSet, logFn); err != nil {
		return err
	}
	cdPatchCoworkService(resourcesDir, backupSet, logFn)
	cdSetClaudeLocale(cdRuntimeLocale, logFn)
	logFn("[OK] Claude Desktop 汉化补丁写入完成。")
	return nil
}

func restoreClaudeDesktopPatch(asarPath string, logFn func(string), opts *PatchOptions) error {
	if logFn == nil {
		logFn = func(string) {}
	}
	resourcesDir := filepath.Dir(asarPath)
	if err := ensureProcessClosedFor(TargetClaudeDesktop, logFn, opts); err != nil {
		return err
	}
	if err := cdEnsureWriteAccess(resourcesDir, logFn); err != nil {
		return err
	}
	logFn("[*] 正在从备份还原 Claude Desktop 原始文件...")
	if err := cdRestoreLatestBackup(resourcesDir, logFn); err != nil {
		return err
	}
	cdRemoveLanguageFiles(resourcesDir, logFn)
	cdUnregisterLanguage(resourcesDir, logFn)
	if err := cdSyncClaudeExeIntegrity(resourcesDir, nil, logFn); err != nil {
		logFn(fmt.Sprintf("    [!] 同步 Claude.exe 完整性哈希出现警告: %v", err))
	}
	cdSetClaudeLocale("en-US", logFn)
	logFn("[OK] 还原完成，已恢复为英文原版。")
	return nil
}

// cdResolveFrontendAssetsDir 在 ion-dist 目录中定位前端 JS bundle 目录。
func cdResolveFrontendAssetsDir(resourcesDir string) string {
	ionDist := filepath.Join(resourcesDir, "ion-dist")
	known := filepath.Join(ionDist, "assets", "v1")
	if entries, err := os.ReadDir(known); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".js") {
				return known
			}
		}
	}
	if fi, err := os.Stat(ionDist); err != nil || !fi.IsDir() {
		return ""
	}
	type dirInfo struct {
		path     string
		hasIndex bool
	}
	var candidates []dirInfo
	_ = filepath.WalkDir(ionDist, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(ionDist, p)
		depth := 0
		if rel != "." {
			depth = len(strings.Split(filepath.ToSlash(rel), "/"))
		}
		if depth > 3 {
			return filepath.SkipDir
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			return nil
		}
		hasJS := false
		hasIndex := false
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if strings.HasSuffix(strings.ToLower(name), ".js") {
				hasJS = true
				if strings.HasPrefix(strings.ToLower(name), "index-") {
					hasIndex = true
				}
			}
		}
		if hasJS {
			candidates = append(candidates, dirInfo{path: p, hasIndex: hasIndex})
		}
		return nil
	})
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].hasIndex != candidates[j].hasIndex {
			return candidates[i].hasIndex
		}
		return candidates[i].path < candidates[j].path
	})
	probe := `"en-US","de-DE","fr-FR","ko-KR","ja-JP"`
	for _, candidate := range candidates {
		entries, err := os.ReadDir(candidate.path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".js") {
				continue
			}
			if data, err := os.ReadFile(filepath.Join(candidate.path, entry.Name())); err == nil && strings.Contains(string(data), probe) {
				return candidate.path
			}
		}
	}
	for _, candidate := range candidates {
		if candidate.hasIndex {
			return candidate.path
		}
	}
	return ""
}

// cdResolveFrontendAssetsDirInTree 在解包后的 ion-dist 根目录（或 ion-dist 目录）中定位 assets 目录。
func cdResolveFrontendAssetsDirInTree(ionDistRoot string) string {
	known := filepath.Join(ionDistRoot, "assets", "v1")
	if entries, err := os.ReadDir(known); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".js") {
				return known
			}
		}
	}
	probe := `"en-US","de-DE","fr-FR","ko-KR","ja-JP"`
	type dirInfo struct {
		path     string
		hasIndex bool
	}
	var candidates []dirInfo
	_ = filepath.WalkDir(ionDistRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(ionDistRoot, p)
		depth := 0
		if rel != "." {
			depth = len(strings.Split(filepath.ToSlash(rel), "/"))
		}
		if depth > 3 {
			return filepath.SkipDir
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			return nil
		}
		hasJS := false
		hasIndex := false
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if strings.HasSuffix(strings.ToLower(name), ".js") {
				hasJS = true
				if strings.HasPrefix(strings.ToLower(name), "index-") {
					hasIndex = true
				}
			}
		}
		if hasJS {
			candidates = append(candidates, dirInfo{path: p, hasIndex: hasIndex})
		}
		return nil
	})
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].hasIndex != candidates[j].hasIndex {
			return candidates[i].hasIndex
		}
		return candidates[i].path < candidates[j].path
	})
	for _, candidate := range candidates {
		entries, err := os.ReadDir(candidate.path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".js") {
				continue
			}
			if data, err := os.ReadFile(filepath.Join(candidate.path, entry.Name())); err == nil && strings.Contains(string(data), probe) {
				return candidate.path
			}
		}
	}
	for _, candidate := range candidates {
		if candidate.hasIndex {
			return candidate.path
		}
	}
	return ""
}

func cdJSONNumberOrString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case json.Number:
		return t.String()
	}
	return ""
}
