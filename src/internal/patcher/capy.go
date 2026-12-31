package patcher

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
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

func removeInjected(filePath, startMarker string) (bool, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return false, nil
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		return false, err
	}
	original, _, found := strings.Cut(string(data), startMarker)
	if !found {
		return false, nil
	}
	cleaned := strings.TrimRight(original, " \t\r\n") + "\n"
	return true, os.WriteFile(filePath, []byte(cleaned), 0644)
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

func checkCapyRenderer(rendererDir string) error {
	if fi, err := os.Stat(rendererDir); err != nil || !fi.IsDir() {
		return fmt.Errorf("未找到 Capy 渲染层目录：%s", rendererDir)
	}
	shellPath := filepath.Join(rendererDir, "_shell.html")
	if !fileExists(shellPath) {
		return fmt.Errorf("未找到 Capy 渲染层入口：%s", shellPath)
	}
	return nil
}

func applyCapyRendererPatch(rendererDir string, scriptData []byte, logFn func(string)) (int, error) {
	if err := checkCapyRenderer(rendererDir); err != nil {
		return 0, err
	}
	shellPath := filepath.Join(rendererDir, "_shell.html")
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

func capyScripts(patchesFS fs.FS) ([]byte, []byte, error) {
	renderer, err := readPatchFile(patchesFS, "capy/"+capyZhScriptFile)
	if err != nil {
		return nil, nil, err
	}
	main, err := readPatchFile(patchesFS, "capy/main_patch.js")
	if err != nil {
		return nil, nil, err
	}
	for _, part := range []struct {
		script *[]byte
		marker string
		name   string
	}{
		{&renderer, "/*__CAPY_DICT__*/{}", "renderer"},
		{&renderer, "/*__CAPY_RULES__*/[]", "rules"},
		{&main, "/*__CAPY_NATIVE__*/{}", "native"},
	} {
		name := "capy/" + part.name + "-zh-CN.json"
		data, err := readPatchFile(patchesFS, name)
		if err != nil {
			return nil, nil, err
		}
		if !json.Valid(data) || bytes.Count(*part.script, []byte(part.marker)) != 1 {
			return nil, nil, fmt.Errorf("Capy 词典或脚本占位符无效: %s", name)
		}
		*part.script = bytes.Replace(*part.script, []byte(part.marker), bytes.TrimSpace(data), 1)
	}
	return renderer, main, nil
}

func applyCapyPatch(asarPath string, patchesFS fs.FS, logFn func(string)) error {
	// 先确认渲染层和两个脚本都可用，再写入 app.asar。
	rendererDir := capyRendererDir(asarPath)
	if err := checkCapyRenderer(rendererDir); err != nil {
		return err
	}
	scriptData, mainPatchData, err := capyScripts(patchesFS)
	if err != nil {
		return err
	}

	patchedCount, err := patchAsar(TargetCapy, asarPath, logFn, func(dir string) (int, error) {
		logFn("[*] 正在执行 Capy 精准注入与汉化修补...")
		count, err := applyCapySurgicalPatches(dir, mainPatchData, logFn)
		if err != nil {
			return 0, fmt.Errorf("应用 Capy 汉化补丁失败: %w", err)
		}
		logFn(fmt.Sprintf("[OK] 针对性修补已完成，共更新 %d 个核心模块。", count))
		logFn("[*] 正在重新封装 app.asar...")
		return count, nil
	})
	if err != nil {
		return err
	}
	logFn("[OK] app.asar 写入成功。")
	logFn("[*] 正在部署 capy-zh 渲染层汉化引擎...")
	rendererCount, err := applyCapyRendererPatch(rendererDir, scriptData, logFn)
	if err != nil {
		return fmt.Errorf("应用 Capy 渲染层汉化失败: %w", err)
	}
	logFn(fmt.Sprintf("[OK] Capy 汉化补丁写入成功！共更新 %d 个核心模块与 %d 个渲染层文件。", patchedCount, rendererCount))

	return nil
}
