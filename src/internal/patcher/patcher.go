package patcher

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"agenttocn/internal/asar"
)

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err = io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func readPatchFile(patchesFS fs.FS, name string) ([]byte, error) {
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

func injectOrUpdate(filePath, content, startMarker string) error {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("目标文件不存在: %s", filePath)
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	original, _, _ := strings.Cut(string(data), startMarker)
	updated := strings.TrimRight(original, " \t\r\n") + "\n\n" + content
	return os.WriteFile(filePath, []byte(updated), 0644)
}

func GetBackupPath(asarPath string) string {
	return asarPath + ".backup"
}

func isLocalizedAsarFor(target, path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	markers := [][]byte{[]byte(antigravityMarker), []byte("menuTranslationMap"), []byte("injectedMainWorldScript")}
	if target == TargetCapy {
		// 主进程标记以旧版 preload 标记开头。
		markers = [][]byte{[]byte(capyPreloadMarker), []byte("capyNativeDictionary")}
	}
	// 保留上一次读取的尾部，避免漏掉跨块的标记。
	overlap := 0
	for _, marker := range markers {
		overlap = max(overlap, len(marker)-1)
	}
	buf := make([]byte, 256*1024)
	kept := 0
	for {
		n, err := file.Read(buf[kept:])
		chunk := buf[:kept+n]
		for _, marker := range markers {
			if bytes.Contains(chunk, marker) {
				return true
			}
		}
		if err != nil {
			return false
		}
		kept = min(overlap, len(chunk))
		copy(buf, chunk[len(chunk)-kept:])
	}
}

func backupAsar(target, asarPath string, logFn func(string)) error {
	backupPath := GetBackupPath(asarPath)
	if _, err := os.Stat(backupPath); !os.IsNotExist(err) {
		logFn("[OK] 已检测到原始备份文件，跳过备份。")
		return nil
	}
	if isLocalizedAsarFor(target, asarPath) {
		logFn("[!] 警告：当前 app.asar 已包含汉化标记，跳过备份以避免污染英文原版。")
		return nil
	}
	logFn("[*] 正在备份原始 app.asar...")
	if err := copyFile(asarPath, backupPath); err != nil {
		return fmt.Errorf("备份 app.asar 失败: %w", err)
	}
	logFn(fmt.Sprintf("[OK] 原始官方备份已创建：%s", backupPath))
	return nil
}

func patchAsar(target, asarPath string, logFn func(string), patch func(string) (int, error)) (int, error) {
	if err := backupAsar(target, asarPath, logFn); err != nil {
		return 0, err
	}
	dirPattern, filePattern := "agenttocn_ext_*", "app_cn_*.asar"
	if target == TargetCapy {
		dirPattern, filePattern = "capy_cn_ext_*", "capy_cn_*.asar"
	}
	dir, err := os.MkdirTemp("", dirPattern)
	if err != nil {
		return 0, fmt.Errorf("创建临时解包目录失败: %w", err)
	}
	defer os.RemoveAll(dir)
	logFn("[*] 正在解析并解包 app.asar...")
	if err := asar.Extract(asarPath, dir); err != nil {
		return 0, fmt.Errorf("解包 app.asar 失败: %w", err)
	}
	logFn("[OK] app.asar 解包完成。")

	count, err := patch(dir)
	if err != nil {
		return 0, err
	}
	out, err := os.CreateTemp("", filePattern)
	if err != nil {
		return 0, fmt.Errorf("创建临时 asar 失败: %w", err)
	}
	tempPath := out.Name()
	_ = out.Close()
	defer os.Remove(tempPath)
	if err := asar.Pack(dir, tempPath); err != nil {
		return 0, fmt.Errorf("重新封装 app.asar 失败: %w", err)
	}
	logFn("[OK] app.asar 封装完成。")
	logFn("[*] 正在部署汉化版文件...")
	if err := copyFile(tempPath, asarPath); err != nil {
		return 0, fmt.Errorf("覆盖写入 app.asar 失败: %w", err)
	}
	return count, nil
}

func restoreAsar(target, asarPath string, logFn func(string), opts *PatchOptions) error {
	backupPath := GetBackupPath(asarPath)
	hasBackup := fileExists(backupPath)
	if !hasBackup {
		rendererOnly := target == TargetCapy && !isLocalizedAsarFor(target, asarPath) && isLocalizedCapyRenderer(asarPath)
		if !rendererOnly {
			return fmt.Errorf("未找到备份文件：%s\n无法进行还原。", backupPath)
		}
	} else if isLocalizedAsarFor(target, backupPath) {
		return fmt.Errorf("检测到备份文件 %s 本身包含汉化代码，无法直接还原！", backupPath)
	}
	if err := ensureProcessClosedFor(target, logFn, opts); err != nil {
		return err
	}
	if !hasBackup {
		logFn("[!] 未找到 app.asar 备份，仅还原 Capy 渲染层汉化...")
		if err := restoreCapyRendererPatch(asarPath, logFn); err != nil {
			return err
		}
		logFn("[OK] Capy 渲染层汉化已还原。")
		return nil
	}

	logFn("[*] 正在从安全备份还原原始官方 app.asar...")
	if err := copyFile(backupPath, asarPath); err != nil {
		return fmt.Errorf("还原文件失败: %w", err)
	}
	if target == TargetCapy {
		if err := restoreCapyRendererPatch(asarPath, logFn); err != nil {
			logFn(fmt.Sprintf("[!] 渲染层还原出现警告: %v", err))
		}
	}
	logFn("[OK] 还原成功！已恢复为官方英文原版。")
	return nil
}
