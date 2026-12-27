package patcher

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestClaudeCodeInstallAndRestore(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", home)
	settingsPath := filepath.Join(home, "settings.json")
	settings := `{"theme":"dark","hooks":{"SessionStart":[{"hooks":[{"command":"user-hook"}]}]}}`
	cli := filepath.Join(home, "cli.js")
	original := "// Version: 2.1.353\n" + `const a="Session recap", b="Waiting for permission\u2026", c="Permission denied";` +
		"const d=`Toggle fast mode (${model} only)`;"
	if err := os.WriteFile(settingsPath, []byte(settings), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cli, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := ApplyPatchFor(TargetClaudeCode, cli, os.DirFS("../../patches"), nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	patched, err := os.ReadFile(cli)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"会话回顾", "等待权限确认…", "切换快速模式（仅 ${model}）", "Permission denied"} {
		if !strings.Contains(string(patched), want) {
			t.Errorf("cli.js 缺少 %q", want)
		}
	}
	config, err := ccReadSettings(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	hooks := config["hooks"].(map[string]any)
	if config["language"] != "Chinese" || len(hooks["SessionStart"].([]any)) != 2 {
		t.Fatalf("重复安装后语言或 Hook 异常：%v", hooks)
	}
	command := filepath.Join(home, "commands", "zh.md")
	if !fileExists(command) || !fileExists(filepath.Join(claudeCodePluginDir(), "manifest.json")) {
		t.Fatal("未安装独立命令或插件")
	}
	if err := RestoreOriginalFor(TargetClaudeCode, cli, nil, nil); err != nil {
		t.Fatal(err)
	}
	if restored, err := os.ReadFile(cli); err != nil || string(restored) != original {
		t.Fatalf("cli.js 还原失败：%v", err)
	}
	restored, err := ccReadSettings(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	want, err := ccDecodeSettings([]byte(settings))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(restored, want) || fileExists(command) || isClaudeCodeLocalized(cli) {
		t.Fatalf("还原后配置或插件异常：%v", restored)
	}
}

func TestClaudeCodeCorePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", home)
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("CLAUDE_CONFIG_DIR", home)
	t.Setenv("ZH_CN_REAL_CLAUDE", "")
	t.Setenv("PATH", home)
	pkg := filepath.Join(home, "npm", "node_modules", "@anthropic-ai", "claude-code")
	if err := os.MkdirAll(filepath.Join(pkg, "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(pkg, "bin", "claude.exe")
	for _, path := range []string{exe, exe + ".zh-cn-repair.json", exe + ".zh-cn-backup"} {
		if err := os.WriteFile(path, []byte("{}"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if got := FindClaudeCodeCorePath(); got != exe {
		t.Fatal(got)
	}
	if st := CheckStatusFor(TargetClaudeCode, exe); !st.AsarExists || !st.IsLocalized || !st.BackupExists {
		t.Fatal(st)
	}
	cli := filepath.Join(pkg, "cli.js")
	if err := os.WriteFile(cli, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if got := FindClaudeCodeCorePath(); got != cli {
		t.Fatal(got)
	}
}
