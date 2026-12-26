package patcher

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// 本文件移植 javaht/claude-desktop-zh-cn 的语言资源安装、HTML 默认语言注入与用户配置写入。

const (
	cdLang                  = "zh-CN"
	cdRuntimeLocale         = "zh-CN"
	cdBaseLanguageList      = `["en-US","de-DE","fr-FR","ko-KR","ja-JP","es-419","es-ES","it-IT","hi-IN","pt-BR","id-ID"`
	cdLanguageListPattern   = `\["en-US","de-DE","fr-FR","ko-KR","ja-JP","es-419","es-ES","it-IT","hi-IN","pt-BR","id-ID"(?:(?:,"zh-CN")|(?:,"zh-TW")|(?:,"zh-HK")|(?:,"zh-Hans")|(?:,"zh-Hant"))*\]`
	cdDefaultLocaleStart    = "/*__claudeZhDefaultLocaleStart*/"
	cdDefaultLocaleEnd      = "/*__claudeZhDefaultLocaleEnd*/"
	cdFrameShellMetaPattern = `<meta name="frame-shell-i18n"([^>]*)>`
)

func cdReadPatchFile(patchesFS fs.FS, name string) ([]byte, error) {
	data, err := fs.ReadFile(patchesFS, "claude-desktop/"+name)
	if err != nil {
		return nil, fmt.Errorf("读取 claude-desktop/%s 失败: %w", name, err)
	}
	return data, nil
}

func cdParseJSONObject(data []byte) (map[string]any, error) {
	text := strings.TrimPrefix(string(data), "\ufeff")
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil {
		return nil, err
	}
	if obj == nil {
		obj = map[string]any{}
	}
	return obj, nil
}

func cdMarshalCompact(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// cdMergeLocaleJSON 将 override 中的字符串条目合并进 target，返回合并后的紧凑 JSON 与变更数。
func cdMergeLocaleJSON(targetJSON, overrideJSON []byte) ([]byte, int, error) {
	target, err := cdParseJSONObject(targetJSON)
	if err != nil {
		return nil, 0, fmt.Errorf("目标词库不是有效 JSON: %w", err)
	}
	override, err := cdParseJSONObject(overrideJSON)
	if err != nil {
		return nil, 0, fmt.Errorf("覆盖词库不是有效 JSON: %w", err)
	}
	changed := 0
	for key, rawVal := range override {
		newVal, ok := rawVal.(string)
		if !ok {
			continue
		}
		if existing, exists := target[key]; exists {
			existingStr := ""
			switch v := existing.(type) {
			case string:
				existingStr = v
			case json.Number:
				existingStr = v.String()
			case nil:
				existingStr = ""
			default:
				existingStr = fmt.Sprint(v)
			}
			if existingStr != newVal {
				target[key] = newVal
				changed++
			}
		} else {
			target[key] = newVal
			changed++
		}
	}
	out, err := cdMarshalCompact(target)
	if err != nil {
		return nil, 0, err
	}
	return out, changed, nil
}

func cdConvertFrontendIndexHTML(html, lang, runtimeLocale string) string {
	targetLocale := runtimeLocale
	if targetLocale == "" {
		targetLocale = lang
	}
	re := regexp.MustCompile(cdLanguageListPattern)
	updated := re.ReplaceAllString(html, cdBaseLanguageList+`,"`+targetLocale+`"]`)

	targetJSON, _ := json.Marshal(targetLocale)
	stampJSON, _ := json.Marshal(targetLocale + ":" + lang)
	body := `(()=>{try{var k="__claude_zh_patch_locale__",t=` + string(targetJSON) + `,s=` + string(stampJSON) +
		`,c=localStorage.getItem("spa:locale");if(localStorage.getItem(k)!==s||!c||(c!==t&&(c==="zh-CN"||c==="zh-TW"||c==="zh-HK"||c==="zh-Hans"||c==="zh-Hant"))){localStorage.setItem(k,s);localStorage.setItem("spa:locale",t);localStorage.removeItem("spa:locale-source")}}catch{}})()`
	scriptTag := "<script>" + cdDefaultLocaleStart + body + cdDefaultLocaleEnd + "</script>"

	markerRe := regexp.MustCompile(`<script>\s*/\*__claudeZhDefaultLocaleStart\*/[\s\S]*?/\*__claudeZhDefaultLocaleEnd\*/\s*</script>`)
	if markerRe.MatchString(updated) {
		return markerRe.ReplaceAllString(updated, scriptTag)
	}
	lower := strings.ToLower(updated)
	if strings.Contains(lower, "<head") || strings.Contains(lower, "<script") {
		charsetRe := regexp.MustCompile(`(?i)<meta\b[^>]*charset\s*=[^>]*>`)
		if loc := charsetRe.FindStringIndex(updated); loc != nil {
			return updated[:loc[1]] + scriptTag + updated[loc[1]:]
		}
		headRe := regexp.MustCompile(`(?i)<head\b[^>]*>`)
		if loc := headRe.FindStringIndex(updated); loc != nil {
			return updated[:loc[1]] + scriptTag + updated[loc[1]:]
		}
		return scriptTag + updated
	}
	return updated
}

func cdConvertFrameShellHTML(html, targetLocale string, catalog []byte) string {
	sum := sha256.Sum256(catalog)
	digest := hex.EncodeToString(sum[:])[:8]
	metaRe := regexp.MustCompile(cdFrameShellMetaPattern)
	loc := metaRe.FindStringSubmatchIndex(html)
	if loc == nil {
		return html
	}
	attrs := html[loc[2]:loc[3]]
	shipped := []string{}
	if m := regexp.MustCompile(`data-shipped="([^"]*)"`).FindStringSubmatch(attrs); len(m) > 1 && m[1] != "" {
		shipped = strings.Split(m[1], ",")
	}
	hasShipped := false
	for _, item := range shipped {
		if item == targetLocale {
			hasShipped = true
			break
		}
	}
	if !hasShipped {
		shipped = append(shipped, targetLocale)
	}
	catalogs := []string{}
	if m := regexp.MustCompile(`data-catalogs="([^"]*)"`).FindStringSubmatch(attrs); len(m) > 1 && m[1] != "" {
		for _, item := range strings.Split(m[1], ",") {
			if item != "" && !strings.HasPrefix(item, targetLocale+":") {
				catalogs = append(catalogs, item)
			}
		}
	}
	catalogs = append(catalogs, targetLocale+":"+digest)

	updatedAttrs := attrs
	shippedValue := `data-shipped="` + strings.Join(shipped, ",") + `"`
	if regexp.MustCompile(`data-shipped="[^"]*"`).MatchString(updatedAttrs) {
		updatedAttrs = regexp.MustCompile(`data-shipped="[^"]*"`).ReplaceAllString(updatedAttrs, shippedValue)
	} else {
		updatedAttrs += " " + shippedValue
	}
	catalogsValue := `data-catalogs="` + strings.Join(catalogs, ",") + `"`
	if regexp.MustCompile(`data-catalogs="[^"]*"`).MatchString(updatedAttrs) {
		updatedAttrs = regexp.MustCompile(`data-catalogs="[^"]*"`).ReplaceAllString(updatedAttrs, catalogsValue)
	} else {
		updatedAttrs += " " + catalogsValue
	}
	return html[:loc[2]] + updatedAttrs + html[loc[3]:]
}

func cdWriteIfChanged(path string, data []byte, backupSet *cdBackupSet, relForBackup string, logFn func(string)) (bool, error) {
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, data) {
		return false, nil
	}
	if backupSet != nil && relForBackup != "" {
		if err := backupSet.backupResourceFile(relForBackup); err != nil {
			return false, err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return false, err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return false, err
	}
	return true, nil
}

// cdInstallLanguageFiles 将 zh-CN 词库写入 ion-dist 目录（或解包后的 ion-dist.asar 目录）与 resources/zh-CN.json。
func cdInstallLanguageFiles(resourcesDir, ionDistDir string, patchesFS fs.FS, backupSet *cdBackupSet, logFn func(string)) error {
	i18nDir := filepath.Join(ionDistDir, "i18n")
	statsigDir := filepath.Join(i18nDir, "statsig")
	dynamicDir := filepath.Join(i18nDir, "dynamic")
	frameShellDir := filepath.Join(i18nDir, "frame-shell")
	for _, dir := range []string{i18nDir, statsigDir, dynamicDir, frameShellDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("创建词库目录失败: %w", err)
		}
	}
	relOf := func(p string) string {
		if backupSet == nil {
			return ""
		}
		rel, err := filepath.Rel(resourcesDir, p)
		if err != nil {
			return ""
		}
		return filepath.ToSlash(rel)
	}

	frontend, err := cdReadPatchFile(patchesFS, "frontend-zh-CN.json")
	if err != nil {
		return err
	}
	jsOnly, err := cdReadPatchFile(patchesFS, "frontend-js-zh-CN.json")
	if err != nil {
		return err
	}
	mergedFrontend, changed, err := cdMergeLocaleJSON(frontend, jsOnly)
	if err != nil {
		return err
	}
	frontendTarget := filepath.Join(i18nDir, cdLang+".json")
	if _, err := cdWriteIfChanged(frontendTarget, mergedFrontend, backupSet, relOf(frontendTarget), logFn); err != nil {
		return err
	}
	logFn(fmt.Sprintf("    [+] 已写入 ion-dist/i18n/%s.json（合并 JS 专属词条 %d 条）", cdLang, changed))

	enUsPath := filepath.Join(i18nDir, "en-US.json")
	if enUsData, err := os.ReadFile(enUsPath); err == nil {
		if mergedEnUs, n, err := cdMergeLocaleJSON(enUsData, mergedFrontend); err == nil && n > 0 {
			if _, err := cdWriteIfChanged(enUsPath, mergedEnUs, backupSet, relOf(enUsPath), logFn); err != nil {
				return err
			}
			logFn(fmt.Sprintf("    [+] 已将 %s 词库覆盖进 i18n/en-US.json（%d 条）。", cdLang, n))
		}
	}

	statsig, err := cdReadPatchFile(patchesFS, "statsig-zh-CN.json")
	if err != nil {
		return err
	}
	statsigTarget := filepath.Join(statsigDir, cdLang+".json")
	if _, err := cdWriteIfChanged(statsigTarget, statsig, backupSet, relOf(statsigTarget), logFn); err != nil {
		return err
	}

	if _, err := os.Stat(filepath.Join(dynamicDir, "en-US.json")); err == nil {
		dynamic, err := cdReadPatchFile(patchesFS, "dynamic-zh-CN.json")
		if err != nil {
			return err
		}
		dynamicTarget := filepath.Join(dynamicDir, cdLang+".json")
		if _, err := cdWriteIfChanged(dynamicTarget, dynamic, backupSet, relOf(dynamicTarget), logFn); err != nil {
			return err
		}
	}

	frameShellPath := filepath.Join(ionDistDir, "frame-shell.html")
	if _, err := os.Stat(frameShellPath); err == nil {
		frameCatalog, err := cdReadPatchFile(patchesFS, "frame-shell-zh-CN.json")
		if err != nil {
			return err
		}
		frameTarget := filepath.Join(frameShellDir, cdLang+".json")
		if _, err := cdWriteIfChanged(frameTarget, frameCatalog, backupSet, relOf(frameTarget), logFn); err != nil {
			return err
		}
		if html, err := os.ReadFile(frameShellPath); err == nil {
			patched := cdConvertFrameShellHTML(string(html), cdLang, frameCatalog)
			if patched != string(html) {
				if _, err := cdWriteIfChanged(frameShellPath, []byte(patched), backupSet, relOf(frameShellPath), logFn); err != nil {
					return err
				}
				logFn("    [+] 已更新 frame-shell.html 词表注册。")
			}
		}
	}

	desktop, err := cdReadPatchFile(patchesFS, "desktop-zh-CN.json")
	if err != nil {
		return err
	}
	desktopExtra, err := cdReadPatchFile(patchesFS, "desktop-extra-zh-CN.json")
	if err != nil {
		return err
	}
	mergedDesktop, extraChanged, err := cdMergeLocaleJSON(desktop, desktopExtra)
	if err != nil {
		return err
	}
	desktopTarget := filepath.Join(resourcesDir, cdLang+".json")
	if _, err := cdWriteIfChanged(desktopTarget, mergedDesktop, backupSet, relOf(desktopTarget), logFn); err != nil {
		return err
	}
	logFn(fmt.Sprintf("    [+] 已写入 resources/%s.json（合并独立窗口词条 %d 条）", cdLang, extraChanged))

	indexPath := filepath.Join(ionDistDir, "index.html")
	if html, err := os.ReadFile(indexPath); err == nil {
		patched := cdConvertFrontendIndexHTML(string(html), cdLang, cdRuntimeLocale)
		if patched != string(html) {
			if _, err := cdWriteIfChanged(indexPath, []byte(patched), backupSet, relOf(indexPath), logFn); err != nil {
				return err
			}
			logFn("    [+] 已更新 index.html 默认语言。")
		}
	}
	return nil
}

func cdRemoveLanguageFiles(resourcesDir string, logFn func(string)) {
	targets := []string{
		filepath.Join(resourcesDir, "ion-dist", "i18n", "zh-CN.json"),
		filepath.Join(resourcesDir, "zh-CN.json"),
		filepath.Join(resourcesDir, "ion-dist", "i18n", "statsig", "zh-CN.json"),
		filepath.Join(resourcesDir, "ion-dist", "i18n", "dynamic", "zh-CN.json"),
		filepath.Join(resourcesDir, "ion-dist", "i18n", "frame-shell", "zh-CN.json"),
	}
	assetsDir := cdResolveFrontendAssetsDir(resourcesDir)
	if assetsDir != "" {
		runtimePath := filepath.Join(assetsDir, "claude-zh-runtime.js")
		if data, err := os.ReadFile(runtimePath); err == nil && strings.HasPrefix(string(data), "// Claude Desktop localization runtime") {
			referenced := false
			if entries, err := os.ReadDir(assetsDir); err == nil {
				for _, entry := range entries {
					if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".js") || entry.Name() == "claude-zh-runtime.js" {
						continue
					}
					if data, err := os.ReadFile(filepath.Join(assetsDir, entry.Name())); err == nil && strings.Contains(string(data), `from "./claude-zh-runtime.js"`) {
						referenced = true
						break
					}
				}
			}
			if !referenced {
				targets = append(targets, runtimePath)
			}
		}
	}
	for _, target := range targets {
		if err := os.Remove(target); err == nil {
			logFn(fmt.Sprintf("    [+] 已移除中文资源: %s", target))
		}
	}
}

func cdUnregisterLanguage(resourcesDir string, logFn func(string)) {
	assetsDir := cdResolveFrontendAssetsDir(resourcesDir)
	if assetsDir == "" {
		return
	}
	re := regexp.MustCompile(cdLanguageListPattern)
	entries, err := os.ReadDir(assetsDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".js") {
			continue
		}
		path := filepath.Join(assetsDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := string(data)
		if !strings.Contains(text, `"en-US","de-DE","fr-FR","ko-KR","ja-JP"`) {
			continue
		}
		updated := re.ReplaceAllString(text, cdBaseLanguageList+"]")
		if updated != text {
			if err := os.WriteFile(path, []byte(updated), 0644); err == nil {
				logFn(fmt.Sprintf("    [+] 已移除语言白名单中文项: %s", entry.Name()))
			}
		}
	}
}

func cdSetClaudeLocale(locale string, logFn func(string)) {
	localAppData := os.Getenv("LOCALAPPDATA")
	appData := os.Getenv("APPDATA")
	var configPaths []string
	if appData != "" {
		configPaths = append(configPaths,
			filepath.Join(appData, "Claude", "config.json"),
			filepath.Join(appData, "Claude-3p", "config.json"),
		)
	}
	if localAppData != "" {
		packagesRoot := filepath.Join(localAppData, "Packages")
		if entries, err := os.ReadDir(packagesRoot); err == nil {
			for _, entry := range entries {
				if !entry.IsDir() || !strings.Contains(strings.ToLower(entry.Name()), "claude") {
					continue
				}
				base := filepath.Join(packagesRoot, entry.Name(), "LocalCache", "Roaming")
				configPaths = append(configPaths,
					filepath.Join(base, "Claude", "config.json"),
					filepath.Join(base, "Claude-3p", "config.json"),
				)
			}
		}
	}
	if len(configPaths) == 0 {
		logFn("    [!] 未找到 Claude 用户配置目录，跳过用户语言配置。")
		return
	}
	for _, configPath := range configPaths {
		parent := filepath.Dir(configPath)
		if err := os.MkdirAll(parent, 0755); err != nil {
			continue
		}
		config := map[string]any{}
		if data, err := os.ReadFile(configPath); err == nil {
			if parsed, err := cdParseJSONObject(data); err == nil {
				config = parsed
			} else {
				_ = os.WriteFile(configPath+".bak-invalid", data, 0644)
				logFn(fmt.Sprintf("    [!] 无效 JSON 已备份: %s.bak-invalid", configPath))
			}
		}
		config["locale"] = locale
		out, err := json.MarshalIndent(config, "", "  ")
		if err != nil {
			continue
		}
		if err := os.WriteFile(configPath, append(out, '\n'), 0644); err != nil {
			logFn(fmt.Sprintf("    [!] 写入用户配置失败: %v", err))
			continue
		}
		logFn(fmt.Sprintf("    [+] locale=%s: %s", locale, configPath))
		if filepath.Base(parent) == "Claude-3p" {
			_ = filepath.WalkDir(parent, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || d.Name() != "cowork_account_settings.json" {
					return nil
				}
				data, err := os.ReadFile(p)
				if err != nil {
					return nil
				}
				obj, err := cdParseJSONObject(data)
				if err != nil {
					return nil
				}
				profile, ok := obj["__account_profile"].(map[string]any)
				if !ok {
					return nil
				}
				if current, _ := profile["locale"].(string); current != locale {
					profile["locale"] = locale
					if out, err := json.MarshalIndent(obj, "", "  "); err == nil {
						_ = os.WriteFile(p, append(out, '\n'), 0644)
						logFn(fmt.Sprintf("    [+] account_profile.locale=%s: %s", locale, p))
					}
				}
				return nil
			})
		}
	}
}
