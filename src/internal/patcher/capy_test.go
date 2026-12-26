package patcher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"agenttocn/internal/asar"
)

func TestCapyZhScriptContainsDictionary(t *testing.T) {
	patchesDir, err := filepath.Abs("../../patches")
	if err != nil {
		t.Fatalf("Failed to get abs path for patches: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(patchesDir, "capy", "capy-zh.js"))
	if err != nil {
		t.Fatalf("Failed to read capy/capy-zh.js: %v", err)
	}
	content := string(data)
	for _, want := range []string{
		"var DICT = {",
		"var RULES = [",
		`"Import": "导入"`,
		`"Experiments": "实验功能"`,
		`"Referrals": "推荐"`,
		`"Projects & setup": "项目与设置"`,
		`"MCP & plugins": "MCP 与插件"`,
		`"Git & pull requests": "Git 与 PR"`,
		`"Captains": "队长"`,
		`"New Captain": "新建队长"`,
		`"Explore": "探索"`,
		`"Main": "主分支"`,
		`"Find sessions on this PC, then choose which become threads"`,
	} {
		if !strings.Contains(content, want) {
			t.Errorf("capy-zh.js missing expected content %q", want)
		}
	}
}

func TestApplyAndRestoreCapyPatch(t *testing.T) {
	patchesDir, err := filepath.Abs("../../patches")
	if err != nil {
		t.Fatalf("Failed to get abs path for patches: %v", err)
	}
	patchesFS := os.DirFS(patchesDir)

	root := t.TempDir()
	resourcesDir := filepath.Join(root, "resources")
	rendererDir := filepath.Join(resourcesDir, "renderer")
	assetsDir := filepath.Join(rendererDir, "assets")
	if err := os.MkdirAll(assetsDir, 0755); err != nil {
		t.Fatal(err)
	}

	origShell := "<!DOCTYPE html><html><body><div id=\"root\"></div></body></html>"
	if err := os.WriteFile(filepath.Join(rendererDir, "_shell.html"), []byte(origShell), 0644); err != nil {
		t.Fatal(err)
	}
	origSearchScript := "const search=" + capyZhSearchOld + ";"
	if err := os.WriteFile(filepath.Join(assetsDir, "index-test.js"), []byte(origSearchScript), 0644); err != nil {
		t.Fatal(err)
	}

	srcDir := t.TempDir()
	preloadDir := filepath.Join(srcDir, "out", "preload")
	mainDir := filepath.Join(srcDir, "out", "main")
	if err := os.MkdirAll(preloadDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(mainDir, 0755); err != nil {
		t.Fatal(err)
	}
	origPreload := "let electron = require(\"electron\");\nelectron.contextBridge.exposeInMainWorld(\"capyDesktop\", {});\n"
	origMain := "import { Menu as Vu, dialog as ua } from \"electron\";\nconsole.log(\"capy\");\n"
	if err := os.WriteFile(filepath.Join(preloadDir, "index.cjs"), []byte(origPreload), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mainDir, "main.js"), []byte(origMain), 0644); err != nil {
		t.Fatal(err)
	}

	asarPath := filepath.Join(resourcesDir, "app.asar")
	if err := asar.Pack(srcDir, asarPath); err != nil {
		t.Fatalf("Failed to pack test asar: %v", err)
	}

	status := CheckStatusFor(TargetCapy, asarPath)
	if !status.AsarExists {
		t.Fatal("Expected test asar to exist")
	}
	if status.IsLocalized {
		t.Fatal("Original test asar should not be marked as localized")
	}

	var logs []string
	logFn := func(msg string) { logs = append(logs, msg) }

	if err := ApplyPatchFor(TargetCapy, asarPath, patchesFS, logFn, &PatchOptions{SkipProcessCheck: true}); err != nil {
		t.Fatalf("ApplyPatchFor(Capy) failed: %v\nlogs: %s", err, strings.Join(logs, "\n"))
	}

	if _, err := os.Stat(GetBackupPath(asarPath)); err != nil {
		t.Fatalf("Expected backup file to exist: %v", err)
	}

	status = CheckStatusFor(TargetCapy, asarPath)
	if !status.IsLocalized {
		t.Fatal("Expected patched Capy asar to be marked as localized")
	}
	if !status.BackupExists {
		t.Fatal("Expected patched Capy backup to be detected")
	}

	extractDir := t.TempDir()
	if err := asar.Extract(asarPath, extractDir); err != nil {
		t.Fatalf("Failed to extract patched asar: %v", err)
	}
	patchedPreload, err := os.ReadFile(filepath.Join(extractDir, "out", "preload", "index.cjs"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(patchedPreload), capyPreloadMarker) {
		t.Errorf("Patched preload still contains legacy Capy engine marker")
	}
	if !strings.Contains(string(patchedPreload), "capyDesktop") {
		t.Errorf("Patched preload lost original capyDesktop bridge")
	}
	patchedMain, err := os.ReadFile(filepath.Join(extractDir, "out", "main", "main.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(patchedMain), capyMainMarker) {
		t.Errorf("Patched main.js missing Capy native patch marker")
	}

	shellData, err := os.ReadFile(filepath.Join(rendererDir, "_shell.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(shellData), "/capy-zh/capy-zh.js") {
		t.Errorf("_shell.html missing capy-zh script tag")
	}
	if _, err := os.Stat(filepath.Join(rendererDir, "_shell.html"+capyZhBackupSuffix)); err != nil {
		t.Errorf("Expected _shell.html backup: %v", err)
	}
	zhScript, err := os.ReadFile(filepath.Join(rendererDir, "capy-zh", "capy-zh.js"))
	if err != nil {
		t.Fatalf("Expected capy-zh.js to be deployed: %v", err)
	}
	if !strings.Contains(string(zhScript), "var DICT = {") {
		t.Errorf("Deployed capy-zh.js missing dictionary")
	}
	searchData, err := os.ReadFile(filepath.Join(assetsDir, "index-test.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(searchData), capyZhSearchNew) {
		t.Errorf("index-test.js missing Chinese search patch")
	}
	if _, err := os.Stat(filepath.Join(assetsDir, "index-test.js"+capyZhBackupSuffix)); err != nil {
		t.Errorf("Expected index-test.js backup: %v", err)
	}

	// 幂等性：重复安装不应重复追加补丁或覆盖原始备份
	if err := ApplyPatchFor(TargetCapy, asarPath, patchesFS, logFn, &PatchOptions{SkipProcessCheck: true}); err != nil {
		t.Fatalf("Second ApplyPatchFor(Capy) failed: %v", err)
	}
	shellData2, _ := os.ReadFile(filepath.Join(rendererDir, "_shell.html"))
	if strings.Count(string(shellData2), "/capy-zh/capy-zh.js") != 1 {
		t.Errorf("Expected exactly one capy-zh script tag after re-apply, got %d", strings.Count(string(shellData2), "/capy-zh/capy-zh.js"))
	}
	searchData2, _ := os.ReadFile(filepath.Join(assetsDir, "index-test.js"))
	if strings.Count(string(searchData2), capyZhSearchNew) != 1 {
		t.Errorf("Expected exactly one Chinese search patch after re-apply, got %d", strings.Count(string(searchData2), capyZhSearchNew))
	}
	shellBackup, _ := os.ReadFile(filepath.Join(rendererDir, "_shell.html"+capyZhBackupSuffix))
	if string(shellBackup) != origShell {
		t.Errorf("_shell.html backup was overwritten on re-apply")
	}

	if err := RestoreOriginalFor(TargetCapy, asarPath, logFn, &PatchOptions{SkipProcessCheck: true}); err != nil {
		t.Fatalf("RestoreOriginalFor(Capy) failed: %v", err)
	}
	status = CheckStatusFor(TargetCapy, asarPath)
	if status.IsLocalized {
		t.Fatal("Expected restored Capy asar to not be marked as localized")
	}
	restoredDir := t.TempDir()
	if err := asar.Extract(asarPath, restoredDir); err != nil {
		t.Fatal(err)
	}
	restoredPreload, _ := os.ReadFile(filepath.Join(restoredDir, "out", "preload", "index.cjs"))
	if strings.TrimSpace(string(restoredPreload)) != strings.TrimSpace(origPreload) {
		t.Errorf("Restored preload does not match original content")
	}
	restoredMain, _ := os.ReadFile(filepath.Join(restoredDir, "out", "main", "main.js"))
	if strings.TrimSpace(string(restoredMain)) != strings.TrimSpace(origMain) {
		t.Errorf("Restored main.js does not match original content")
	}
	restoredShell, _ := os.ReadFile(filepath.Join(rendererDir, "_shell.html"))
	if string(restoredShell) != origShell {
		t.Errorf("Restored _shell.html does not match original content")
	}
	restoredSearch, _ := os.ReadFile(filepath.Join(assetsDir, "index-test.js"))
	if string(restoredSearch) != origSearchScript {
		t.Errorf("Restored index-test.js does not match original content")
	}
	if _, err := os.Stat(filepath.Join(rendererDir, "capy-zh")); !os.IsNotExist(err) {
		t.Errorf("Expected capy-zh directory to be removed after restore")
	}
}

func TestRemoveInjectedLegacyCapyPreload(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "index.cjs")
	original := "let electron = require(\"electron\");\n"
	content := original + "\n// Capy Chinese Localization Engine\n(function(){})();\n"
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	removed, err := removeInjected(filePath, capyPreloadMarker)
	if err != nil {
		t.Fatalf("removeInjected failed: %v", err)
	}
	if !removed {
		t.Fatal("Expected legacy Capy preload engine to be removed")
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), capyPreloadMarker) {
		t.Errorf("Legacy marker still present after removal")
	}
	if !strings.Contains(string(data), "require(\"electron\")") {
		t.Errorf("Original preload content was lost")
	}
}

func TestFindCapyAppAsarDefaultPath(t *testing.T) {
	path := FindCapyAppAsar()
	if path == "" {
		t.Fatal("Expected a default Capy app.asar path")
	}
	if !strings.Contains(strings.ToLower(path), "capy") || !strings.HasSuffix(strings.ToLower(path), "resources\\app.asar") && !strings.HasSuffix(strings.ToLower(path), "resources/app.asar") {
		t.Errorf("Unexpected Capy app.asar path: %s", path)
	}
}

func TestNormalizeTarget(t *testing.T) {
	cases := map[string]string{
		"":             TargetAntigravity,
		"antigravity":  TargetAntigravity,
		"Capy":         TargetCapy,
		" capy ":       TargetCapy,
		"capy-desktop": TargetCapy,
		"unknown":      TargetAntigravity,
	}
	for input, want := range cases {
		if got := NormalizeTarget(input); got != want {
			t.Errorf("NormalizeTarget(%q) = %q, want %q", input, got, want)
		}
	}
}
