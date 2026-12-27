package patcher

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"agenttocn/internal/asar"
)

func TestAntigravityApplyAndRestore(t *testing.T) {
	src := t.TempDir()
	if err := os.CopyFS(src, fstest.MapFS{
		"dist/preload.js": {Data: []byte("const electron_1 = require('electron');")},
		"dist/menu.js":    {Data: []byte("electron_1.Menu.setApplicationMenu(menu);")},
	}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "app.asar")
	if err := asar.Pack(src, path); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	opts := &PatchOptions{SkipProcessCheck: true}
	for range 2 {
		if err := ApplyPatchFor(TargetAntigravity, path, os.DirFS("../../patches"), nil, opts); err != nil {
			t.Fatal(err)
		}
	}
	if st := CheckStatusFor(TargetAntigravity, path); !st.AsarExists || !st.IsLocalized || !st.BackupExists {
		t.Fatalf("安装后状态异常：%+v", st)
	}
	dst := t.TempDir()
	if err := asar.Extract(path, dst); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"preload.js": "连接到 WSL", "menu.js": "translateMenu"} {
		data, err := os.ReadFile(filepath.Join(dst, "dist", name))
		if err != nil || !bytes.Contains(data, []byte(want)) {
			t.Errorf("%s 未找到 %q，读取错误 %v", name, want, err)
		}
	}
	if err := RestoreOriginalFor(TargetAntigravity, path, nil, opts); err != nil {
		t.Fatal(err)
	}
	if restored, err := os.ReadFile(path); err != nil || !bytes.Equal(original, restored) {
		t.Fatalf("还原文件与原始文件不一致，读取错误 %v", err)
	}
}

func TestCleanAppCache(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	root := filepath.Join(os.Getenv("APPDATA"), "Antigravity")
	for _, name := range []string{"Cache", "Local Storage", "ShaderCache"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if count, err := CleanAppCacheFor(TargetAntigravity, nil); err != nil || count != 1 {
		t.Fatalf("清理了 %d 个目录，错误 %v", count, err)
	}
	if _, err := os.Stat(filepath.Join(root, "Cache")); !os.IsNotExist(err) {
		t.Fatal("缓存目录未清理")
	}
	for _, name := range []string{"Local Storage", "ShaderCache"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestHiddenCmdHidesConsoleWindow(t *testing.T) {
	attr := hiddenCmd("node", "--version").SysProcAttr
	if attr == nil || !attr.HideWindow || attr.CreationFlags != hiddenCreateNoWindow {
		t.Fatalf("控制台窗口未隐藏：%+v", attr)
	}
}
