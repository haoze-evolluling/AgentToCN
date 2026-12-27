package patcher

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadLocalesDictWithChineseFilenames(t *testing.T) {
	patchesDir, err := filepath.Abs("../../patches")
	if err != nil {
		t.Fatalf("Failed to get abs path for patches: %v", err)
	}

	patchesFS := os.DirFS(patchesDir)
	var logs []string
	logFn := func(msg string) {
		logs = append(logs, msg)
	}

	dictData, totalKeys, fileCount, err := loadLocalesDict(patchesFS, logFn)
	if err != nil {
		t.Fatalf("loadLocalesDict failed: %v", err)
	}

	if fileCount != 4 {
		t.Errorf("Expected 4 locale module files, got %d", fileCount)
	}

	if totalKeys < 1500 {
		t.Errorf("Expected >= 1500 keys after expansion, got %d", totalKeys)
	}

	var parsed map[string]string
	if err := json.Unmarshal(dictData, &parsed); err != nil {
		t.Fatalf("Failed to unmarshal merged dictionary: %v", err)
	}

	if len(parsed) != totalKeys {
		t.Errorf("Mismatch in parsed keys: %d vs %d", len(parsed), totalKeys)
	}

	sampleKeys := map[string]string{
		"Save":           "保存",
		"Workspace":      "工作区",
		"MCP Servers":    "MCP 服务器",
		"Appearance":     "外观",
		"Connect to WSL": "连接到 WSL",
		"Reopen Locally": "本地重新打开",
		"Plan Review":    "计划审核",
	}

	for k, expectedVal := range sampleKeys {
		actualVal, exists := parsed[k]
		if !exists {
			t.Errorf("Expected key %q to exist in merged dictionary", k)
		} else if actualVal != expectedVal {
			t.Errorf("Key %q: expected value %q, got %q", k, expectedVal, actualVal)
		}
	}
}

func TestGetMergedPreloadData(t *testing.T) {
	patchesDir, err := filepath.Abs("../../patches")
	if err != nil {
		t.Fatalf("Failed to get abs path for patches: %v", err)
	}

	patchesFS := os.DirFS(patchesDir)
	rawPreload, err := os.ReadFile(filepath.Join(patchesDir, "preload.js"))
	if err != nil {
		t.Fatalf("Failed to read preload.js: %v", err)
	}

	var logs []string
	logFn := func(msg string) {
		logs = append(logs, msg)
	}

	merged := getMergedPreloadData(patchesFS, rawPreload, logFn)
	mergedStr := string(merged)

	if strings.Contains(mergedStr, "/*__I18N_DICT_PLACEHOLDER__*/{}") {
		t.Errorf("Placeholder was not replaced in preload.js")
	}

	if !strings.Contains(mergedStr, "连接到 WSL") {
		t.Errorf("Merged preload.js does not contain expected Chinese translation")
	}
}

func TestApplySurgicalPatches(t *testing.T) {
	tempExtract, err := os.MkdirTemp("", "surgical_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempExtract)

	distDir := filepath.Join(tempExtract, "dist")
	_ = os.MkdirAll(distDir, 0755)

	// Mock dist/menu.js
	menuPath := filepath.Join(distDir, "menu.js")
	origMenuContent := `
const submenuItem = appMenu.items.find((item) => item.label === submenuLabel);
electron_1.Menu.setApplicationMenu(menu);
`
	_ = os.WriteFile(menuPath, []byte(origMenuContent), 0644)

	// Mock dist/preload.js
	preloadPath := filepath.Join(distDir, "preload.js")
	origPreloadContent := `
const electron_1 = require("electron");
electron_1.contextBridge.exposeInMainWorld('wsl', {});
`
	_ = os.WriteFile(preloadPath, []byte(origPreloadContent), 0644)

	mergedMock := []byte("const I18N_DICT = {'File':'文件'};\nconsole.log('inject');")
	count, err := applySurgicalPatches(tempExtract, mergedMock, func(string) {})
	if err != nil {
		t.Fatalf("applySurgicalPatches failed: %v", err)
	}

	if count < 2 {
		t.Errorf("Expected at least 2 files patched, got %d", count)
	}

	// Verify menu.js
	menuPatched, _ := os.ReadFile(menuPath)
	if !strings.Contains(string(menuPatched), "translateMenu") {
		t.Errorf("menu.js missing translateMenu")
	}

	// Verify preload.js
	preloadPatched, _ := os.ReadFile(preloadPath)
	if !strings.Contains(string(preloadPatched), "const I18N_DICT =") {
		t.Errorf("preload.js missing injection")
	}
}

func TestCleanAppCache(t *testing.T) {
	// Should run safely without error
	_, err := CleanAppCache(func(string) {})
	if err != nil {
		t.Errorf("CleanAppCache returned error: %v", err)
	}
}

func TestCheckStatusDetectsLocalizedAsar(t *testing.T) {
	tempDir := t.TempDir()
	asarPath := filepath.Join(tempDir, "app.asar")

	if err := os.WriteFile(asarPath, []byte("original package"), 0644); err != nil {
		t.Fatalf("Failed to write original asar: %v", err)
	}

	status := CheckStatus(asarPath)
	if !status.AsarExists {
		t.Fatal("Expected asar file to be detected")
	}
	if status.IsLocalized {
		t.Fatal("Original asar should not be marked as localized")
	}

	localizedContent := "// Antigravity 2.0 Chinese Localization Engine\npatched"
	if err := os.WriteFile(asarPath, []byte(localizedContent), 0644); err != nil {
		t.Fatalf("Failed to write localized asar: %v", err)
	}

	status = CheckStatus(asarPath)
	if !status.IsLocalized {
		t.Fatal("Expected localized asar marker to be detected")
	}
}
