package patcher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"agenttocn/internal/asar"
)

func cdTestWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func cdTestBuildAppAsar(t *testing.T, resourcesDir string) string {
	t.Helper()
	srcDir := t.TempDir()
	cdTestWriteFile(t, filepath.Join(srcDir, "resources", "i18n", "en-US.json"), `{"Hello":"Hello","Menu":"Menu"}`)
	appAsar := filepath.Join(resourcesDir, "app.asar")
	if err := asar.Pack(srcDir, appAsar); err != nil {
		t.Fatalf("pack app.asar: %v", err)
	}
	return appAsar
}

func cdTestBuildFakeExe(t *testing.T, appDir string, asarHashes map[string]string) string {
	t.Helper()
	var sb strings.Builder
	sb.WriteString("MZfake-claude-exe\n")
	for _, name := range []string{"app.asar", "ion-dist.asar"} {
		hash, ok := asarHashes[name]
		if !ok {
			continue
		}
		sb.WriteString(`{"file":"resources\\` + name + `","alg":"SHA256","value":"`)
		sb.WriteString(hash)
		sb.WriteString(`"}`)
		sb.WriteString("\n")
	}
	exePath := filepath.Join(appDir, "Claude.exe")
	cdTestWriteFile(t, exePath, sb.String())
	return exePath
}

func cdTestFrontendJS() string {
	return strings.Join([]string{
		`var langs=["en-US","de-DE","fr-FR","ko-KR","ja-JP","es-419","es-ES","it-IT","hi-IN","pt-BR","id-ID"];`,
		`var msg="Get started";`,
		`var dn=Intl.DisplayNames;`,
	}, "\n")
}

func TestClaudeDesktopDirApplyAndRestore(t *testing.T) {
	patchesDir, err := filepath.Abs("../../patches")
	if err != nil {
		t.Fatal(err)
	}
	patchesFS := os.DirFS(patchesDir)

	root := t.TempDir()
	appDir := filepath.Join(root, "app-5.0.0")
	resourcesDir := filepath.Join(appDir, "resources")
	ionDir := filepath.Join(resourcesDir, "ion-dist")
	assetsDir := filepath.Join(ionDir, "assets", "v1")
	cdTestWriteFile(t, filepath.Join(assetsDir, "index-test.js"), cdTestFrontendJS())
	cdTestWriteFile(t, filepath.Join(assetsDir, "shared-0-test.js"), `console.log("shared");`)
	cdTestWriteFile(t, filepath.Join(ionDir, "i18n", "en-US.json"), `{"Hello":"Hello"}`)
	cdTestWriteFile(t, filepath.Join(ionDir, "i18n", "dynamic", "en-US.json"), `{"k":"v"}`)
	cdTestWriteFile(t, filepath.Join(ionDir, "index.html"), `<!doctype html><html><head><meta charset="utf-8"></head><body></body></html>`)
	cdTestWriteFile(t, filepath.Join(ionDir, "frame-shell.html"), `<html><head><meta name="frame-shell-i18n" data-shipped="en-US" data-catalogs="en-US:12345678"></head></html>`)
	appAsar := cdTestBuildAppAsar(t, resourcesDir)
	appHash, _ := cdAsarHeaderHash(appAsar)
	exePath := cdTestBuildFakeExe(t, appDir, map[string]string{"app.asar": appHash})

	appData := filepath.Join(root, "AppData", "Roaming")
	localAppData := filepath.Join(root, "AppData", "Local")
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", localAppData)
	cdTestWriteFile(t, filepath.Join(appData, "Claude", "config.json"), `{"locale":"en-US","keep":true}`)

	origIndexJS, _ := os.ReadFile(filepath.Join(assetsDir, "index-test.js"))
	origExe, _ := os.ReadFile(exePath)
	origAppAsar, _ := os.ReadFile(appAsar)

	var logs []string
	logFn := func(msg string) { logs = append(logs, msg) }
	if err := ApplyPatchFor(TargetClaudeDesktop, appAsar, patchesFS, logFn, &PatchOptions{SkipProcessCheck: true}); err != nil {
		t.Fatalf("ApplyPatchFor(ClaudeDesktop) failed: %v\nlogs:\n%s", err, strings.Join(logs, "\n"))
	}
	status := CheckStatusFor(TargetClaudeDesktop, appAsar)
	if !status.AsarExists || !status.IsLocalized || !status.BackupExists {
		t.Errorf("unexpected status after apply: %+v", status)
	}
	if _, err := os.Stat(filepath.Join(resourcesDir, "zh-CN.json")); err != nil {
		t.Errorf("resources/zh-CN.json missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ionDir, "i18n", "zh-CN.json")); err != nil {
		t.Errorf("ion-dist/i18n/zh-CN.json missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ionDir, "i18n", "statsig", "zh-CN.json")); err != nil {
		t.Errorf("statsig zh-CN.json missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ionDir, "i18n", "dynamic", "zh-CN.json")); err != nil {
		t.Errorf("dynamic zh-CN.json missing: %v", err)
	}
	indexHTML, _ := os.ReadFile(filepath.Join(ionDir, "index.html"))
	if !strings.Contains(string(indexHTML), `"zh-CN"`) || !strings.Contains(string(indexHTML), cdDefaultLocaleStart) {
		t.Errorf("index.html not patched: %s", string(indexHTML))
	}
	frameHTML, _ := os.ReadFile(filepath.Join(ionDir, "frame-shell.html"))
	if !strings.Contains(string(frameHTML), "zh-CN:") {
		t.Errorf("frame-shell.html not patched: %s", string(frameHTML))
	}
	indexJS, _ := os.ReadFile(filepath.Join(assetsDir, "index-test.js"))
	indexText := string(indexJS)
	if !strings.Contains(indexText, `,"zh-CN"]`) {
		t.Errorf("language whitelist not patched: %s", indexText)
	}
	if !strings.Contains(indexText, `"开始使用"`) {
		t.Errorf("hardcoded string not translated: %s", indexText)
	}
	if !strings.Contains(indexText, "__claudeZhLabelPatch") {
		t.Errorf("display names patch missing: %s", indexText)
	}
	sharedJS, _ := os.ReadFile(filepath.Join(assetsDir, "shared-0-test.js"))
	if !strings.Contains(string(sharedJS), "g.__claudeZhReverseLocaleLayer=1") || !strings.Contains(string(sharedJS), "g.__claudeZhDynamicLayer=1") {
		t.Errorf("reverse/dynamic layers not injected")
	}
	enUS, _ := os.ReadFile(filepath.Join(ionDir, "i18n", "en-US.json"))
	if !strings.Contains(string(enUS), "开始使用") {
		t.Errorf("en-US.json not merged with zh-CN catalog")
	}

	// app.asar 壳层词库
	extractDir := t.TempDir()
	if err := asar.Extract(appAsar, extractDir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(extractDir, "resources", "i18n", "zh-CN.json")); err != nil {
		t.Errorf("app.asar missing resources/i18n/zh-CN.json: %v", err)
	}
	appEnUS, _ := os.ReadFile(filepath.Join(extractDir, "resources", "i18n", "en-US.json"))
	if !strings.Contains(string(appEnUS), "开始使用") && !strings.Contains(string(appEnUS), "简体中文") {
		t.Errorf("app.asar en-US.json not merged: %s", string(appEnUS))
	}

	// Claude.exe 完整性哈希
	exeAfter, _ := os.ReadFile(exePath)
	hash, err := cdAsarHeaderHash(appAsar)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(exeAfter), hash) {
		t.Errorf("Claude.exe integrity hash not updated to %s", hash)
	}
	configData, _ := os.ReadFile(filepath.Join(appData, "Claude", "config.json"))
	if !strings.Contains(string(configData), `"locale": "zh-CN"`) || !strings.Contains(string(configData), `"keep": true`) {
		t.Errorf("config.json not updated correctly: %s", string(configData))
	}

	// 幂等：再次安装不应破坏备份或重复追加
	if err := ApplyPatchFor(TargetClaudeDesktop, appAsar, patchesFS, logFn, &PatchOptions{SkipProcessCheck: true}); err != nil {
		t.Fatalf("second apply failed: %v\nlogs:\n%s", err, strings.Join(logs, "\n"))
	}
	sharedJS2, _ := os.ReadFile(filepath.Join(assetsDir, "shared-0-test.js"))
	if strings.Count(string(sharedJS2), "g.__claudeZhReverseLocaleLayer=1") != 1 {
		t.Errorf("reverse layer duplicated on re-apply")
	}

	// 还原
	if err := RestoreOriginalFor(TargetClaudeDesktop, appAsar, logFn, &PatchOptions{SkipProcessCheck: true}); err != nil {
		t.Fatalf("RestoreOriginalFor(ClaudeDesktop) failed: %v\nlogs:\n%s", err, strings.Join(logs, "\n"))
	}
	statusAfter := CheckStatusFor(TargetClaudeDesktop, appAsar)
	if statusAfter.IsLocalized {
		t.Errorf("status should not be localized after restore: %+v", statusAfter)
	}
	if _, err := os.Stat(filepath.Join(resourcesDir, "zh-CN.json")); !os.IsNotExist(err) {
		t.Errorf("resources/zh-CN.json should be removed after restore")
	}
	restoredIndexJS, _ := os.ReadFile(filepath.Join(assetsDir, "index-test.js"))
	if string(restoredIndexJS) != string(origIndexJS) {
		t.Errorf("index-test.js not restored")
	}
	restoredExe, _ := os.ReadFile(exePath)
	if string(restoredExe) != string(origExe) {
		t.Errorf("Claude.exe not restored")
	}
	restoredAppAsar, _ := os.ReadFile(appAsar)
	if string(restoredAppAsar) != string(origAppAsar) {
		t.Errorf("app.asar not restored")
	}
	configAfter, _ := os.ReadFile(filepath.Join(appData, "Claude", "config.json"))
	if !strings.Contains(string(configAfter), `"locale": "en-US"`) {
		t.Errorf("config.json locale not reset: %s", string(configAfter))
	}
}

func TestClaudeDesktopAsarFrontendApplyAndRestore(t *testing.T) {
	patchesDir, err := filepath.Abs("../../patches")
	if err != nil {
		t.Fatal(err)
	}
	patchesFS := os.DirFS(patchesDir)

	root := t.TempDir()
	appDir := filepath.Join(root, "app-5.1.0")
	resourcesDir := filepath.Join(appDir, "resources")
	ionSrc := t.TempDir()
	cdTestWriteFile(t, filepath.Join(ionSrc, "assets", "v1", "index-test.js"), cdTestFrontendJS())
	cdTestWriteFile(t, filepath.Join(ionSrc, "assets", "v1", "shared-0-test.js"), `console.log("shared");`)
	cdTestWriteFile(t, filepath.Join(ionSrc, "i18n", "en-US.json"), `{"Hello":"Hello"}`)
	cdTestWriteFile(t, filepath.Join(ionSrc, "i18n", "dynamic", "en-US.json"), `{"k":"v"}`)
	cdTestWriteFile(t, filepath.Join(ionSrc, "index.html"), `<!doctype html><html><head><meta charset="utf-8"></head><body></body></html>`)
	ionAsar := filepath.Join(resourcesDir, "ion-dist.asar")
	if err := os.MkdirAll(resourcesDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := asar.Pack(ionSrc, ionAsar); err != nil {
		t.Fatalf("pack ion-dist.asar: %v", err)
	}
	appAsar := cdTestBuildAppAsar(t, resourcesDir)
	appHash, _ := cdAsarHeaderHash(appAsar)
	ionHash, _ := cdAsarHeaderHash(ionAsar)
	exePath := cdTestBuildFakeExe(t, appDir, map[string]string{"app.asar": appHash, "ion-dist.asar": ionHash})

	appData := filepath.Join(root, "AppData", "Roaming")
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", filepath.Join(root, "AppData", "Local"))

	origIonAsar, _ := os.ReadFile(ionAsar)
	origExe, _ := os.ReadFile(exePath)

	var logs []string
	logFn := func(msg string) { logs = append(logs, msg) }
	if err := ApplyPatchFor(TargetClaudeDesktop, appAsar, patchesFS, logFn, &PatchOptions{SkipProcessCheck: true}); err != nil {
		t.Fatalf("ApplyPatchFor(ClaudeDesktop asar) failed: %v\nlogs:\n%s", err, strings.Join(logs, "\n"))
	}
	extractDir := t.TempDir()
	if err := asar.Extract(ionAsar, extractDir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(extractDir, "i18n", "zh-CN.json")); err != nil {
		t.Errorf("ion-dist.asar missing i18n/zh-CN.json: %v", err)
	}
	indexJS, _ := os.ReadFile(filepath.Join(extractDir, "assets", "v1", "index-test.js"))
	if !strings.Contains(string(indexJS), `,"zh-CN"]`) || !strings.Contains(string(indexJS), `"开始使用"`) {
		t.Errorf("ion-dist.asar index JS not patched: %s", string(indexJS))
	}
	exeAfter, _ := os.ReadFile(exePath)
	appHash, _ = cdAsarHeaderHash(appAsar)
	ionHash, _ = cdAsarHeaderHash(ionAsar)
	if !strings.Contains(string(exeAfter), appHash) || !strings.Contains(string(exeAfter), ionHash) {
		t.Errorf("Claude.exe hashes not updated (app=%s ion=%s)", appHash, ionHash)
	}

	if err := RestoreOriginalFor(TargetClaudeDesktop, appAsar, logFn, &PatchOptions{SkipProcessCheck: true}); err != nil {
		t.Fatalf("RestoreOriginalFor(ClaudeDesktop asar) failed: %v\nlogs:\n%s", err, strings.Join(logs, "\n"))
	}
	restoredIon, _ := os.ReadFile(ionAsar)
	if string(restoredIon) != string(origIonAsar) {
		t.Errorf("ion-dist.asar not restored")
	}
	restoredExe, _ := os.ReadFile(exePath)
	if string(restoredExe) != string(origExe) {
		t.Errorf("Claude.exe not restored")
	}
}

func TestClaudeDesktopMsixLayoutDetection(t *testing.T) {
	root := t.TempDir()
	appDir := filepath.Join(root, "Claude_19.56994.1.0_x64__test")
	resources := filepath.Join(appDir, "app", "resources")
	cdTestWriteFile(t, filepath.Join(resources, "ion-dist.asar"), "fake")
	cdTestWriteFile(t, filepath.Join(resources, "app.asar"), "fake")
	got, ok := cdAppDirHasFrontend(appDir)
	if !ok || filepath.Clean(got) != filepath.Clean(resources) {
		t.Fatalf("cdAppDirHasFrontend() = %q, %v; want %q", got, ok, resources)
	}
}

func TestClaudeDesktopEnsureWriteAccessWritable(t *testing.T) {
	root := t.TempDir()
	resources := filepath.Join(root, "app", "resources")
	if err := os.MkdirAll(resources, 0755); err != nil {
		t.Fatal(err)
	}
	var logs []string
	if err := cdEnsureWriteAccess(resources, func(msg string) { logs = append(logs, msg) }); err != nil {
		t.Fatalf("cdEnsureWriteAccess() failed: %v", err)
	}
	if len(logs) != 0 {
		t.Fatalf("expected no logs for writable dir, got %v", logs)
	}
}
