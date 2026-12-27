package asar

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestPackAndExtract(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	archive := filepath.Join(t.TempDir(), "app.asar")
	files := fstest.MapFS{
		"index.js":           {Data: []byte("main")},
		"dist/empty.txt":     {},
		"dist/nested/中文.txt": {Data: []byte("测试中文内容")},
		"node_modules/chrome-devtools-mcp/index.js": {Data: []byte("external")},
	}
	if err := os.CopyFS(src, files); err != nil {
		t.Fatal(err)
	}
	if err := Pack(src, archive); err != nil {
		t.Fatal(err)
	}
	header, _, err := ReadHeader(archive)
	if err != nil {
		t.Fatal(err)
	}
	main := header.Files["index.js"]
	module := header.Files["node_modules"].Files["chrome-devtools-mcp"].Files["index.js"]
	if main.Unpacked || main.Offset == "" || !module.Unpacked || module.Offset != "" {
		t.Fatalf("unexpected entries: main=%+v, module=%+v", main, module)
	}
	if err := Extract(archive, dst); err != nil {
		t.Fatal(err)
	}
	// 没有配套的 .unpacked 目录时，解包应生成占位文件和外置清单。
	files["node_modules/chrome-devtools-mcp/index.js"].Data = nil
	files[UnpackedManifestFile] = &fstest.MapFile{Data: []byte(`["node_modules/chrome-devtools-mcp/index.js"]`)}
	for path, want := range files {
		got, err := os.ReadFile(filepath.Join(dst, path))
		if err != nil || string(got) != string(want.Data) {
			t.Errorf("%s: got %q, want %q, err=%v", path, got, want.Data, err)
		}
	}
}
