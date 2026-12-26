package patcher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalizeClaudeTargets(t *testing.T) {
	cases := map[string]string{
		"claude-desktop":       TargetClaudeDesktop,
		"Claude Desktop":       TargetClaudeDesktop,
		"claude":               TargetClaudeDesktop,
		"claude-code":          TargetClaudeCode,
		"Claude Code":          TargetClaudeCode,
		"claude-code-cli":      TargetClaudeCode,
		"claude-code-zh-cn":    TargetClaudeCode,
		"claude-desktop-zh-cn": TargetClaudeDesktop,
	}
	for input, want := range cases {
		if got := NormalizeTarget(input); got != want {
			t.Errorf("NormalizeTarget(%q) = %q, want %q", input, got, want)
		}
	}
	if got := TargetDisplayName(TargetClaudeDesktop); got != "Claude Desktop" {
		t.Errorf("display name = %q", got)
	}
	if got := TargetDisplayName(TargetClaudeCode); got != "Claude Code" {
		t.Errorf("display name = %q", got)
	}
}

func TestClaudeCodePatchCLIFile(t *testing.T) {
	patchesDir, err := filepath.Abs("../../patches")
	if err != nil {
		t.Fatal(err)
	}
	patchesFS := os.DirFS(patchesDir)

	fixture := strings.Join([]string{
		"// Version: 2.1.353",
		`var a="Quick safety check: Is this a project you created or one you trust? (Like your own code, a well-known open source project, or work from your team). If not, take a moment to review what's in this folder first.";`,
		`var b="Waiting for permission\u2026";`,
		`var c="Press Enter or Esc to go back";`,
		"var d=`Toggle fast mode (${m} only)`;",
		`var e="Working\u2026";`,
		"var f=`${v} Worked for ${w3(Date.now()-V.startTime)}`;",
		`var g="Request was aborted.";`,
		`var h="Permission denied";`,
		`var i="Usage credits are required for long context";`,
		`var j="Yes, and don't ask again for ";`,
		`var k="Session recap";`,
		`var l={label:"Yes",value:"yes"};`,
		`var m2={label:"No",value:"no"};`,
		`var n="Tab to amend";`,
		`var o="Failed to save ";`,
		`var p="Waiting\u2026";`,
		`var q="Working\u2026";`,
		`var r="ctrl+e to explain";`,
		`var s="Any Bash command starting with";`,
		`var t="Requires manual approval";`,
		`var u=" ready · shift+↓ to view";`,
		`var w="Quick safety check";`,
		"var x=`${bL} Idle`;",
		"var y=`${O} for ${M}`;",
		"var z=`Tip: ${tip}`;",
	}, "\n")

	dir := t.TempDir()
	cliFile := filepath.Join(dir, "cli.js")
	if err := os.WriteFile(cliFile, []byte(fixture), 0644); err != nil {
		t.Fatal(err)
	}
	var logs []string
	logFn := func(msg string) { logs = append(logs, msg) }
	status, count := ccPatchCLIFile(cliFile, patchesFS, logFn)
	if status != "ok" && status != "partial" {
		t.Fatalf("status = %q, count = %d, logs:\n%s", status, count, strings.Join(logs, "\n"))
	}
	if count == 0 {
		t.Fatalf("expected replacements, got 0; logs:\n%s", strings.Join(logs, "\n"))
	}
	data, err := os.ReadFile(cliFile)
	if err != nil {
		t.Fatal(err)
	}
	patched := string(data)
	for _, want := range []string{
		"安全检查：这是你自己创建或信任的项目吗？",
		"等待权限确认…",
		"按 Enter 或 Esc 返回",
		"切换快速模式（仅 ",
		"工作中…",
		"${v} ${w3(Date.now()-V.startTime)}",
		`label:"是",value:"yes"`,
		`label:"否",value:"no"`,
		"按 Tab 修改",
		"保存失败：",
		"等待中…",
		"按 ctrl+e 说明",
		"任意 Bash 命令以",
		"需要手动批准",
		" 已就绪 · 按 shift+↓ 查看",
		"是，今后不再询问 ",
		"会话回顾",
		"${bL} 空闲",
		"${O} ${M}",
		"💡 ${tip}",
	} {
		if !strings.Contains(patched, want) {
			t.Errorf("patched cli.js missing %q\n--- patched ---\n%s", want, patched)
		}
	}
	for _, protected := range []string{
		`"Request was aborted."`,
		`"Permission denied"`,
		`"Usage credits are required for long context"`,
	} {
		if !strings.Contains(patched, protected) {
			t.Errorf("protected literal %s was modified\n--- patched ---\n%s", protected, patched)
		}
	}
	if _, err := os.Stat(cliFile + ".zh-cn-backup"); err != nil {
		t.Errorf("expected cli.js backup: %v", err)
	}
	// 幂等：再次执行不应重复改动。
	status2, _ := ccPatchCLIFile(cliFile, patchesFS, logFn)
	if status2 != "noop" && status2 != "ok" && status2 != "partial" {
		t.Errorf("second patch status = %q", status2)
	}
	data2, _ := os.ReadFile(cliFile)
	if string(data2) != patched {
		t.Errorf("second patch changed file content")
	}
}

func TestClaudeCodeInstallAndRestore(t *testing.T) {
	patchesDir, err := filepath.Abs("../../patches")
	if err != nil {
		t.Fatal(err)
	}
	patchesFS := os.DirFS(patchesDir)
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))

	cliFile := filepath.Join(home, "cli.js")
	orig := "// Version: 2.1.353\nvar a=\"Session recap\";\n"
	if err := os.WriteFile(cliFile, []byte(orig), 0644); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, []byte(`{"permissions":{"defaultMode":"bypassPermissions"}}`), 0644); err != nil {
		t.Fatal(err)
	}

	var logs []string
	logFn := func(msg string) { logs = append(logs, msg) }
	if err := ApplyPatchFor(TargetClaudeCode, cliFile, patchesFS, logFn, &PatchOptions{SkipProcessCheck: true}); err != nil {
		t.Fatalf("ApplyPatchFor(ClaudeCode) failed: %v\nlogs:\n%s", err, strings.Join(logs, "\n"))
	}
	status := CheckStatusFor(TargetClaudeCode, cliFile)
	if !status.AsarExists || !status.IsLocalized || !status.BackupExists {
		t.Errorf("unexpected status after apply: %+v", status)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "plugins", ccPluginDirName, "manifest.json")); err != nil {
		t.Errorf("plugin manifest missing: %v", err)
	}
	settings, err := ccReadSettings(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if settings["language"] != "Chinese" {
		t.Errorf("settings.language = %v", settings["language"])
	}
	if _, ok := settings["spinnerVerbs"]; !ok {
		t.Errorf("settings missing spinnerVerbs")
	}
	if _, ok := settings["spinnerTipsOverride"]; !ok {
		t.Errorf("settings missing spinnerTipsOverride")
	}
	if _, ok := settings["permissions"]; !ok {
		t.Errorf("existing settings were lost")
	}
	if _, ok := settings["hooks"]; !ok {
		t.Errorf("settings missing standalone hooks")
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "commands", "zh.md")); err != nil {
		t.Errorf("standalone command zh.md missing: %v", err)
	}
	patchedCLI, _ := os.ReadFile(cliFile)
	if !strings.Contains(string(patchedCLI), "会话回顾") {
		t.Errorf("cli.js was not patched: %s", string(patchedCLI))
	}

	if err := RestoreOriginalFor(TargetClaudeCode, cliFile, logFn, &PatchOptions{SkipProcessCheck: true}); err != nil {
		t.Fatalf("RestoreOriginalFor(ClaudeCode) failed: %v\nlogs:\n%s", err, strings.Join(logs, "\n"))
	}
	restoredCLI, _ := os.ReadFile(cliFile)
	if string(restoredCLI) != orig {
		t.Errorf("cli.js not restored: %q", string(restoredCLI))
	}
	settingsAfter, _ := ccReadSettings(settingsPath)
	for _, key := range []string{"language", "spinnerVerbs", "spinnerTipsOverride", "spinnerTipsEnabled", "hooks"} {
		if _, ok := settingsAfter[key]; ok {
			t.Errorf("settings still contains %q after restore: %v", key, settingsAfter[key])
		}
	}
	if _, ok := settingsAfter["permissions"]; !ok {
		t.Errorf("restore removed unrelated settings")
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "plugins", ccPluginDirName)); !os.IsNotExist(err) {
		t.Errorf("plugin dir should be removed after restore")
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "commands", "zh.md")); !os.IsNotExist(err) {
		t.Errorf("owned command zh.md should be removed after restore")
	}
	statusAfter := CheckStatusFor(TargetClaudeCode, cliFile)
	if statusAfter.IsLocalized {
		t.Errorf("status should not be localized after restore: %+v", statusAfter)
	}
}

func TestFindClaudeCodeCorePathNativeBin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))
	t.Setenv("ZH_CN_REAL_CLAUDE", "")
	t.Setenv("PATH", t.TempDir())

	exe := filepath.Join(home, "AppData", "Roaming", "npm", "node_modules", "@anthropic-ai", "claude-code", "bin", "claude.exe")
	if err := os.MkdirAll(filepath.Dir(exe), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, []byte("fake"), 0644); err != nil {
		t.Fatal(err)
	}
	got := FindClaudeCodeCorePath()
	if filepath.Clean(got) != filepath.Clean(exe) {
		t.Fatalf("FindClaudeCodeCorePath() = %q, want %q", got, exe)
	}
	if !isClaudeCodeNativeExe(got) {
		t.Fatalf("expected native exe detection for %q", got)
	}
}

func TestFindClaudeCodeCorePathLegacyCLI(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))
	t.Setenv("ZH_CN_REAL_CLAUDE", "")
	t.Setenv("PATH", t.TempDir())

	cli := filepath.Join(home, "AppData", "Roaming", "npm", "node_modules", "@anthropic-ai", "claude-code", "cli.js")
	if err := os.MkdirAll(filepath.Dir(cli), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cli, []byte("// Version: 2.1.112\n"), 0644); err != nil {
		t.Fatal(err)
	}
	got := FindClaudeCodeCorePath()
	if filepath.Clean(got) != filepath.Clean(cli) {
		t.Fatalf("FindClaudeCodeCorePath() = %q, want %q", got, cli)
	}
	if isClaudeCodeNativeExe(got) {
		t.Fatalf("cli.js should not be treated as native exe")
	}
}

func TestClaudeCodeNativeStatus(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	exe := filepath.Join(home, "claude.exe")
	if err := os.WriteFile(exe, []byte("fake"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe+".zh-cn-repair.json", []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe+".zh-cn-backup", []byte("fake"), 0644); err != nil {
		t.Fatal(err)
	}
	st := CheckStatusFor(TargetClaudeCode, exe)
	if !st.AsarExists || !st.IsLocalized || !st.BackupExists {
		t.Fatalf("unexpected native status: %+v", st)
	}
}
