package patcher

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"agenttocn/internal/asar"
)

const (
	capyPreloadMarker  = "// Capy Chinese Localization Engine"
	capyMainMarker     = "// Capy Chinese Localization Engine - Native Main Process Patch"
	capyZhScriptTag    = `<script src="/capy-zh/capy-zh.js"></script>`
	capyZhScriptDir    = "capy-zh"
	capyZhScriptFile   = "capy-zh.js"
	capyZhBackupSuffix = ".backup"
	capyZhSearchOld    = "let r=e=>{let t=e.toLowerCase();return n.every(e=>t.includes(e))}"
	capyZhSearchNew    = "let r=e=>{let t=e.toLowerCase();let z=window.__capyZhHaystack?window.__capyZhHaystack(e):``;return n.every(e=>t.includes(e)||z.includes(e))}"
)

// isLocalizedCapyAsar 检查 Capy 的 app.asar 是否已包含汉化标记。
func isLocalizedCapyAsar(filePath string) bool {
	file, err := os.Open(filePath)
	if err != nil {
		return false
	}
	defer file.Close()

	markers := [][]byte{
		[]byte(capyPreloadMarker),
		[]byte("capyNativeDictionary"),
		[]byte(capyMainMarker),
	}
	const overlap = 128
	buffer := make([]byte, 256*1024)
	var tail []byte

	for {
		n, readErr := file.Read(buffer)
		if n > 0 {
			chunk := make([]byte, 0, len(tail)+n)
			chunk = append(chunk, tail...)
			chunk = append(chunk, buffer[:n]...)
			for _, marker := range markers {
				if bytes.Contains(chunk, marker) {
					return true
				}
			}

			keep := overlap
			if len(chunk) < keep {
				keep = len(chunk)
			}
			tail = append(tail[:0], chunk[len(chunk)-keep:]...)
		}

		if readErr == io.EOF {
			return false
		}
		if readErr != nil {
			return false
		}
	}
}

// capyRendererDir 返回与 app.asar 同级的 Capy 渲染层目录。
func capyRendererDir(asarPath string) string {
	return filepath.Join(filepath.Dir(asarPath), "renderer")
}

// isLocalizedCapyRenderer 检查 Capy 渲染层入口是否已注入 capy-zh 脚本。
func isLocalizedCapyRenderer(asarPath string) bool {
	shellPath := filepath.Join(capyRendererDir(asarPath), "_shell.html")
	data, err := os.ReadFile(shellPath)
	if err != nil {
		return false
	}
	return strings.Contains(string(data), "/capy-zh/capy-zh.js")
}

// hasCapyRendererBackup 检查是否存在 Capy 渲染层备份。
func hasCapyRendererBackup(asarPath string) bool {
	rendererDir := capyRendererDir(asarPath)
	for _, name := range []string{"_shell.html" + capyZhBackupSuffix, "_shell.html.bak"} {
		if fi, err := os.Stat(filepath.Join(rendererDir, name)); err == nil && !fi.IsDir() {
			return true
		}
	}
	assetsDir := filepath.Join(rendererDir, "assets")
	entries, err := os.ReadDir(assetsDir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, "index-") && (strings.HasSuffix(name, ".js"+capyZhBackupSuffix) || strings.HasSuffix(name, ".js.bak")) {
			return true
		}
	}
	return false
}

func readCapyPatchFile(patchesFS fs.FS, name string) ([]byte, error) {
	data, err := fs.ReadFile(patchesFS, name)
	if err == nil {
		return data, nil
	}
	data, err = fs.ReadFile(patchesFS, "patches/"+name)
	if err != nil {
		return nil, fmt.Errorf("读取 patches/%s 失败: %w", name, err)
	}
	return data, nil
}

// applyCapySurgicalPatches 清理旧版 preload 引擎并注入主进程原生补丁。
func applyCapySurgicalPatches(extractDir string, mainPatchData []byte, logFn func(string)) (int, error) {
	patchedCount := 0

	preloadPath := filepath.Join(extractDir, "out", "preload", "index.cjs")
	if _, err := os.Stat(preloadPath); err == nil {
		removed, err := removeInjected(preloadPath, capyPreloadMarker)
		if err != nil {
			return 0, fmt.Errorf("清理旧版 Capy preload 引擎失败: %w", err)
		}
		if removed {
			logFn("    [+] 已移除旧版 out/preload/index.cjs 汉化引擎（改用 capy-zh 渲染层注入）")
			patchedCount++
		}
	}

	mainPath := filepath.Join(extractDir, "out", "main", "main.js")
	if _, err := os.Stat(mainPath); err == nil {
		if err := injectOrUpdate(mainPath, string(mainPatchData), capyMainMarker); err != nil {
			return 0, fmt.Errorf("注入 Capy 主进程补丁失败: %w", err)
		}
		logFn("    [+] 已更新 out/main/main.js (原生菜单、托盘与系统弹窗汉化)")
		patchedCount++
	} else {
		logFn("    [!] 未找到 out/main/main.js，跳过原生菜单与弹窗汉化")
	}

	return patchedCount, nil
}

// applyCapyRendererPatch 将 capy-zh 运行时脚本注入 Capy 渲染层，并启用中文设置搜索。
func applyCapyRendererPatch(asarPath string, patchesFS fs.FS, logFn func(string)) (int, error) {
	rendererDir := capyRendererDir(asarPath)
	if fi, err := os.Stat(rendererDir); err != nil || !fi.IsDir() {
		return 0, fmt.Errorf("未找到 Capy 渲染层目录：%s", rendererDir)
	}
	shellPath := filepath.Join(rendererDir, "_shell.html")
	if fi, err := os.Stat(shellPath); err != nil || fi.IsDir() {
		return 0, fmt.Errorf("未找到 Capy 渲染层入口：%s", shellPath)
	}

	scriptData, err := readCapyPatchFile(patchesFS, "capy/"+capyZhScriptFile)
	if err != nil {
		return 0, err
	}

	patchedCount := 0
	zhDir := filepath.Join(rendererDir, capyZhScriptDir)
	if err := os.MkdirAll(zhDir, 0755); err != nil {
		return 0, fmt.Errorf("创建 Capy 汉化脚本目录失败: %w", err)
	}
	zhScriptPath := filepath.Join(zhDir, capyZhScriptFile)
	if err := os.WriteFile(zhScriptPath, scriptData, 0644); err != nil {
		return 0, fmt.Errorf("写入 Capy 汉化脚本失败: %w", err)
	}
	logFn(fmt.Sprintf("    [+] 已部署 capy-zh 运行时汉化脚本：%s", zhScriptPath))
	patchedCount++

	shellData, err := os.ReadFile(shellPath)
	if err != nil {
		return 0, fmt.Errorf("读取 _shell.html 失败: %w", err)
	}
	shellContent := string(shellData)
	if strings.Contains(shellContent, "/capy-zh/capy-zh.js") {
		logFn("    [OK] _shell.html 已包含 capy-zh 注入标签，跳过重复注入。")
	} else {
		backupPath := shellPath + capyZhBackupSuffix
		if _, err := os.Stat(backupPath); os.IsNotExist(err) {
			if err := copyFile(shellPath, backupPath); err != nil {
				return 0, fmt.Errorf("备份 _shell.html 失败: %w", err)
			}
			logFn(fmt.Sprintf("    [+] 已备份原始 _shell.html：%s", backupPath))
		}
		bodyClose := strings.LastIndex(strings.ToLower(shellContent), "</body>")
		if bodyClose == -1 {
			return 0, fmt.Errorf("_shell.html 中未找到 </body>，无法注入 capy-zh 脚本")
		}
		shellContent = shellContent[:bodyClose] + capyZhScriptTag + shellContent[bodyClose:]
		if err := os.WriteFile(shellPath, []byte(shellContent), 0644); err != nil {
			return 0, fmt.Errorf("写入 _shell.html 失败: %w", err)
		}
		logFn("    [+] 已向 _shell.html 注入 capy-zh 运行时脚本标签。")
		patchedCount++
	}

	assetsDir := filepath.Join(rendererDir, "assets")
	entries, err := os.ReadDir(assetsDir)
	if err != nil {
		logFn(fmt.Sprintf("    [!] 未找到 Capy 渲染资源目录，跳过中文搜索增强：%v", err))
		return patchedCount, nil
	}
	searchPatched := false
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "index-") || !strings.HasSuffix(name, ".js") {
			continue
		}
		filePath := filepath.Join(assetsDir, name)
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}
		content := string(data)
		if strings.Contains(content, capyZhSearchNew) {
			searchPatched = true
			continue
		}
		if !strings.Contains(content, capyZhSearchOld) {
			continue
		}
		backupPath := filePath + capyZhBackupSuffix
		if _, err := os.Stat(backupPath); os.IsNotExist(err) {
			if err := copyFile(filePath, backupPath); err != nil {
				logFn(fmt.Sprintf("    [!] 备份 %s 失败: %v", name, err))
				continue
			}
		}
		updated := strings.ReplaceAll(content, capyZhSearchOld, capyZhSearchNew)
		if err := os.WriteFile(filePath, []byte(updated), 0644); err != nil {
			logFn(fmt.Sprintf("    [!] 写入 %s 失败: %v", name, err))
			continue
		}
		logFn(fmt.Sprintf("    [+] 已为 %s 启用中文设置搜索。", name))
		searchPatched = true
		patchedCount++
	}
	if !searchPatched {
		logFn("    [!] 未找到设置搜索函数，中文搜索未启用（界面翻译不受影响）。")
	}

	return patchedCount, nil
}

// restoreCapyRendererPatch 还原 Capy 渲染层入口、搜索补丁与 capy-zh 脚本目录。
func restoreCapyRendererPatch(asarPath string, logFn func(string)) error {
	rendererDir := capyRendererDir(asarPath)
	if fi, err := os.Stat(rendererDir); err != nil || !fi.IsDir() {
		logFn("    [!] 未找到 Capy 渲染层目录，跳过渲染层还原。")
		return nil
	}

	shellPath := filepath.Join(rendererDir, "_shell.html")
	restoredShell := false
	for _, backupPath := range []string{shellPath + capyZhBackupSuffix, shellPath + ".bak"} {
		if fi, err := os.Stat(backupPath); err == nil && !fi.IsDir() {
			if err := copyFile(backupPath, shellPath); err != nil {
				return fmt.Errorf("还原 _shell.html 失败: %w", err)
			}
			_ = os.Remove(backupPath)
			logFn(fmt.Sprintf("    [+] 已从 %s 还原 _shell.html。", filepath.Base(backupPath)))
			restoredShell = true
			break
		}
	}
	if !restoredShell {
		if data, err := os.ReadFile(shellPath); err == nil && strings.Contains(string(data), "/capy-zh/capy-zh.js") {
			logFn("    [!] 未找到 _shell.html 备份，无法还原渲染层入口。")
		}
	}

	assetsDir := filepath.Join(rendererDir, "assets")
	if entries, err := os.ReadDir(assetsDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			var backupPath, originalPath string
			if strings.HasPrefix(name, "index-") && strings.HasSuffix(name, ".js"+capyZhBackupSuffix) {
				backupPath = filepath.Join(assetsDir, name)
				originalPath = strings.TrimSuffix(backupPath, capyZhBackupSuffix)
			} else if strings.HasPrefix(name, "index-") && strings.HasSuffix(name, ".js.bak") {
				backupPath = filepath.Join(assetsDir, name)
				originalPath = strings.TrimSuffix(backupPath, ".bak")
				if data, err := os.ReadFile(originalPath); err != nil || !strings.Contains(string(data), capyZhSearchNew) {
					continue
				}
			} else {
				continue
			}
			if err := copyFile(backupPath, originalPath); err != nil {
				logFn(fmt.Sprintf("    [!] 还原 %s 失败: %v", filepath.Base(originalPath), err))
				continue
			}
			_ = os.Remove(backupPath)
			logFn(fmt.Sprintf("    [+] 已还原 %s。", filepath.Base(originalPath)))
		}
	}

	zhDir := filepath.Join(rendererDir, capyZhScriptDir)
	if _, err := os.Stat(zhDir); err == nil {
		if err := os.RemoveAll(zhDir); err != nil {
			logFn(fmt.Sprintf("    [!] 删除 capy-zh 目录失败: %v", err))
		} else {
			logFn("    [+] 已移除 capy-zh 运行时脚本目录。")
		}
	}
	return nil
}

// applyCapyPatch 为 Capy 桌面版安装简体中文汉化补丁。
func applyCapyPatch(asarPath string, patchesFS fs.FS, logFn func(string), opts *PatchOptions) error {
	if logFn == nil {
		logFn = func(string) {}
	}

	if fi, err := os.Stat(asarPath); err != nil || fi.IsDir() {
		return fmt.Errorf("未找到 app.asar 文件：%s", asarPath)
	}

	if err := ensureProcessClosedFor(TargetCapy, logFn, opts); err != nil {
		return err
	}

	// 预校验渲染层与补丁文件，避免 app.asar 写入后才发现渲染层缺失。
	rendererDir := capyRendererDir(asarPath)
	if fi, err := os.Stat(rendererDir); err != nil || !fi.IsDir() {
		return fmt.Errorf("未找到 Capy 渲染层目录：%s", rendererDir)
	}
	if fi, err := os.Stat(filepath.Join(rendererDir, "_shell.html")); err != nil || fi.IsDir() {
		return fmt.Errorf("未找到 Capy 渲染层入口：%s", filepath.Join(rendererDir, "_shell.html"))
	}
	if _, err := readCapyPatchFile(patchesFS, "capy/"+capyZhScriptFile); err != nil {
		return err
	}
	mainPatchData, err := readCapyPatchFile(patchesFS, "capy/main_patch.js")
	if err != nil {
		return err
	}

	// 1. 备份原始 app.asar
	backupPath := GetBackupPath(asarPath)
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		if isLocalizedCapyAsar(asarPath) {
			logFn("[!] 警告：当前 app.asar 已包含汉化标记，跳过备份以避免污染英文原版。")
		} else {
			logFn("[*] 正在备份原始 app.asar...")
			if err := copyFile(asarPath, backupPath); err != nil {
				return fmt.Errorf("备份 app.asar 失败: %w", err)
			}
			logFn(fmt.Sprintf("[OK] 原始官方备份已创建：%s", backupPath))
		}
	} else {
		logFn("[OK] 已检测到原始备份文件，跳过备份。")
	}

	// 2. 解包 app.asar
	tempExtractDir, err := os.MkdirTemp("", "capy_cn_ext_*")
	if err != nil {
		return fmt.Errorf("创建临时解包目录失败: %w", err)
	}
	defer os.RemoveAll(tempExtractDir)

	logFn("[*] 正在解析并解包 app.asar...")
	if err := asar.Extract(asarPath, tempExtractDir); err != nil {
		return fmt.Errorf("解包 app.asar 失败: %w", err)
	}
	logFn("[OK] app.asar 解包完成。")

	// 3. 注入主进程补丁并清理旧版 preload 引擎
	logFn("[*] 正在执行 Capy 精准注入与汉化修补...")
	patchedCount, err := applyCapySurgicalPatches(tempExtractDir, mainPatchData, logFn)
	if err != nil {
		return fmt.Errorf("应用 Capy 汉化补丁失败: %w", err)
	}
	logFn(fmt.Sprintf("[OK] 针对性修补已完成，共更新 %d 个核心模块。", patchedCount))

	// 4. 重新封装 app.asar
	logFn("[*] 正在重新封装 app.asar...")
	tempAsarFile, err := os.CreateTemp("", "capy_cn_*.asar")
	if err != nil {
		return fmt.Errorf("创建临时 asar 失败: %w", err)
	}
	tempAsarPath := tempAsarFile.Name()
	_ = tempAsarFile.Close()
	defer os.Remove(tempAsarPath)

	if err := asar.Pack(tempExtractDir, tempAsarPath); err != nil {
		return fmt.Errorf("重新封装 app.asar 失败: %w", err)
	}
	logFn("[OK] app.asar 封装完成。")

	// 5. 覆盖写入目标文件
	logFn("[*] 正在部署汉化版文件...")
	if err := copyFile(tempAsarPath, asarPath); err != nil {
		return fmt.Errorf("覆盖写入 app.asar 失败: %w", err)
	}
	logFn("[OK] app.asar 写入成功。")

	// 6. 注入渲染层 capy-zh 脚本与中文搜索
	logFn("[*] 正在部署 capy-zh 渲染层汉化引擎...")
	rendererCount, err := applyCapyRendererPatch(asarPath, patchesFS, logFn)
	if err != nil {
		return fmt.Errorf("应用 Capy 渲染层汉化失败: %w", err)
	}
	logFn(fmt.Sprintf("[OK] Capy 汉化补丁写入成功！共更新 %d 个核心模块与 %d 个渲染层文件。", patchedCount, rendererCount))

	return nil
}
