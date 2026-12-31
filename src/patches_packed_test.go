//go:build packed

package main

import (
	"bytes"
	"embed"
	"io/fs"
	"slices"
	"testing"
)

//go:embed all:patches
var sourcePatches embed.FS

func TestPackedPatches(t *testing.T) {
	packed, err := patchFiles()
	if err != nil {
		t.Fatal(err)
	}
	source, err := fs.Sub(sourcePatches, "patches")
	if err != nil {
		t.Fatal(err)
	}
	// 同时验证插件同步使用的目录遍历和词典加载使用的文件读取。
	paths := func(fsys fs.FS) []string {
		var names []string
		err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				names = append(names, name)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return names
	}
	names := paths(source)
	if !slices.Equal(names, paths(packed)) {
		t.Fatal("压缩包的文件列表与 patches 目录不一致")
	}
	for _, name := range names {
		want, err := fs.ReadFile(source, name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := fs.ReadFile(packed, name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("解压后内容不一致: %s", name)
		}
	}
}
