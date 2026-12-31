//go:build packed

package main

import (
	"bytes"
	"embed"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"agenttocn/internal/asar"
	"agenttocn/internal/patcher"
)

//go:embed all:patches
var sourcePatches embed.FS

func testPackedFS(t *testing.T) *packedFS {
	t.Helper()
	t.Setenv("LOCALAPPDATA", t.TempDir())
	packed, err := patchFiles()
	if err != nil {
		t.Fatal(err)
	}
	p := packed.(*packedFS)
	p.offlineDir = t.TempDir()
	return p
}

func dictionaryDir() string {
	if dir := os.Getenv("AGENTTOCN_BUILD_DICTIONARIES"); dir != "" {
		return dir
	}
	return filepath.Join("out", "dictionaries")
}

func TestPackedPatches(t *testing.T) {
	p := testPackedFS(t)
	source, err := fs.Sub(sourcePatches, "patches")
	if err != nil {
		t.Fatal(err)
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.ServeFile(w, r, filepath.Join(dictionaryDir(), filepath.Base(r.URL.Path)))
	}))
	defer server.Close()
	p.manifest.BaseURL = server.URL
	counts := map[string]int{"antigravity": 4, "capy": 3, "claude-code": 2, "claude-desktop": 10}
	if len(p.manifest.Packs) != len(counts) {
		t.Fatal("发布清单的目标数量不符")
	}
	seen := make(map[string]string)
	// 按真实目录遍历校验内嵌资源与每个目标的独立词典，检查遗漏、重复和误分组。
	check := func(target string, files fs.FS) int {
		t.Helper()
		count := 0
		err := fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if owner, ok := seen[name]; ok {
				if owner != "core" {
					t.Errorf("重复打包 %s", name)
				}
				return nil
			}
			if target != "core" {
				dir := target + "/"
				if target == "antigravity" {
					dir = "locales/zh-CN/"
				}
				if !strings.HasPrefix(name, dir) || !strings.HasSuffix(name, ".json") {
					t.Errorf("词典包 %s 中出现非目标数据 %s", target, name)
				}
			}
			want, err := fs.ReadFile(source, name)
			if err != nil {
				return err
			}
			got, err := fs.ReadFile(files, name)
			if err != nil {
				return err
			}
			if !bytes.Equal(got, want) {
				t.Errorf("解压后内容不一致: %s", name)
			}
			seen[name] = target
			count++
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return count
	}
	check("core", p)
	for target, want := range counts {
		before := requests.Load()
		for i := range 2 {
			files, err := p.ForTarget(target, func(string) {})
			if err != nil {
				t.Fatal(err)
			}
			if requests.Load() != before+1 {
				t.Fatalf("%s 首次下载或缓存请求次数不符", target)
			}
			if i == 0 {
				if n := check(target, files); n != want {
					t.Errorf("%s 词典数量 %d，预期 %d", target, n, want)
				}
			}
		}
		t.Logf("%s 词典 %d 个，下载 %d 字节，缓存命中后无请求", target, want, p.manifest.Packs[target].Size)
	}
	err = fs.WalkDir(source, ".", func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && seen[name] == "" {
			t.Errorf("资源缺失: %s", name)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("逐字节校验 %d 个资源", len(seen))
}

func TestDictionaryFailureBeforeChanges(t *testing.T) {
	p := testPackedFS(t)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.Error(w, "missing", http.StatusNotFound)
	}))
	defer server.Close()
	p.manifest.BaseURL = server.URL
	for target := range p.manifest.Packs {
		t.Run(target, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(root, "config"))
			t.Setenv("APPDATA", filepath.Join(root, "roaming"))
			file := "app.asar"
			if target == "claude-code" {
				file = "cli.js"
			}
			core := filepath.Join(root, file)
			write := func(path string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("original"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			write(core)
			write(filepath.Join(root, "renderer", "_shell.html"))
			write(filepath.Join(root, "ion-dist", "index.html"))
			snapshot := func() []string {
				var state []string
				err := fs.WalkDir(os.DirFS(root), ".", func(name string, d fs.DirEntry, err error) error {
					if err != nil {
						return err
					}
					state = append(state, name)
					if !d.IsDir() {
						data, err := os.ReadFile(filepath.Join(root, name))
						if err != nil {
							return err
						}
						state = append(state, string(data))
					}
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				return state
			}
			before := snapshot()
			n := requests.Load()
			err := patcher.ApplyPatchFor(target, core, p, nil, &patcher.PatchOptions{SkipProcessCheck: true})
			if err == nil || !strings.Contains(err.Error(), "HTTP 404") || requests.Load() != n+1 {
				t.Fatalf("未按预期终止下载: %v", err)
			}
			if !slices.Equal(before, snapshot()) {
				t.Fatal("词典获取失败后目标目录发生变化")
			}
		})
	}
}

func TestPackedOfflineInstallAndRestore(t *testing.T) {
	for _, target := range []string{"antigravity", "capy", "claude-code", "claude-desktop"} {
		t.Run(target, func(t *testing.T) {
			p := testPackedFS(t)
			p.offlineDir = dictionaryDir()
			p.manifest.BaseURL = "offline:"
			root := t.TempDir()
			t.Setenv("USERPROFILE", root)
			t.Setenv("APPDATA", filepath.Join(root, "roaming"))
			t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(root, "config"))
			res := filepath.Join(root, "resources")
			src := t.TempDir()
			core := filepath.Join(res, "app.asar")
			copyFiles := func(dir string, files fstest.MapFS) {
				t.Helper()
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.CopyFS(dir, files); err != nil {
					t.Fatal(err)
				}
			}
			copyFiles(res, fstest.MapFS{
				"cli.js":                              {Data: []byte("// Version: 2.1.353\nconst s=\"Session recap\";")},
				"renderer/_shell.html":                {Data: []byte("<html><body></body></html>")},
				"ion-dist/assets/v1/index-test.js":    {Data: []byte(`var msg="Get started";`)},
				"ion-dist/assets/v1/shared-0-test.js": {Data: []byte("void 0;")},
			})
			if target == "claude-code" {
				core = filepath.Join(res, "cli.js")
			} else {
				copyFiles(src, fstest.MapFS{
					"dist/preload.js":           {Data: []byte("const electron_1 = require('electron');")},
					"out/main/main.js":          {Data: []byte("void 0;")},
					"resources/i18n/en-US.json": {Data: []byte(`{"Menu":"Menu"}`)},
				})
				if err := asar.Pack(src, core); err != nil {
					t.Fatal(err)
				}
			}
			read := func(path string) []byte {
				t.Helper()
				b, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				return b
			}
			original := read(core)
			opts := &patcher.PatchOptions{SkipProcessCheck: true}
			if err := patcher.ApplyPatchFor(target, core, p, nil, opts); err != nil {
				t.Fatal(err)
			}
			contains := func(path, want string) {
				t.Helper()
				if !bytes.Contains(read(path), []byte(want)) {
					t.Fatalf("%s 未找到 %q", path, want)
				}
			}
			switch target {
			case "antigravity":
				contains(core, "连接到 WSL")
			case "capy":
				contains(core, `"File": "文件"`)
				contains(filepath.Join(res, "renderer/capy-zh/capy-zh.js"), `"Save": "保存"`)
			case "claude-code":
				contains(core, "会话回顾")
				plugin := filepath.Join(root, "config/plugins/claude-code-zh-cn")
				read(filepath.Join(plugin, ".claude-plugin/plugin.json"))
				contains(filepath.Join(plugin, "cli-translations.json"), "会话回顾")
			case "claude-desktop":
				contains(filepath.Join(res, "ion-dist/i18n/zh-CN.json"), "开始使用")
			}
			cache := filepath.Join(os.Getenv("LOCALAPPDATA"), "AgentToCN", "dictionaries", target+".zip")
			if err := os.Remove(cache); err != nil {
				t.Fatal(err)
			}
			if err := patcher.RestoreOriginalFor(target, core, nil, opts); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(original, read(core)) {
				t.Fatal("还原后的核心文件与原版不同")
			}
		})
	}
}
