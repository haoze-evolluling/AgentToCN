//go:build ignore

// 在 src 下运行 go run pack_patches.go patches.go 生成内嵌资源与发布词典包。
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"

	"agenttocn/internal/dict"
	"github.com/klauspost/compress/zstd"
)

// 仅拆分词表。插件配置、菜单补丁、脚本及许可全部留在 EXE 中。
func dictionaryTarget(name string) string {
	switch {
	case path.Dir(name) == "locales/zh-CN" && path.Ext(name) == ".json":
		return "antigravity"
	case name == "capy/renderer-zh-CN.json", name == "capy/rules-zh-CN.json", name == "capy/native-zh-CN.json":
		return "capy"
	case name == "claude-code/plugin/cli-translations.json" ||
		strings.HasPrefix(name, "claude-code/plugin/patches/") && path.Base(name) == "cli-translations.json":
		return "claude-code"
	case path.Dir(name) == "claude-desktop":
		switch path.Base(name) {
		case "frontend-zh-CN.json", "frontend-js-zh-CN.json", "frontend-hardcoded-zh-CN.json",
			"desktop-zh-CN.json", "desktop-extra-zh-CN.json", "statsig-zh-CN.json",
			"frame-shell-zh-CN.json", "dynamic-zh-CN.json", "frontend-runtime-zh.json", "slash-command-glosses.json":
			return "claude-desktop"
		}
	}
	return ""
}

type archive struct {
	bytes.Buffer
	writer *zip.Writer
}

func newArchive() *archive {
	a := &archive{}
	a.writer = zip.NewWriter(&a.Buffer)
	a.writer.RegisterCompressor(zstd.ZipMethodWinZip, zstd.ZipCompressor(
		zstd.WithEncoderLevel(zstd.SpeedBestCompression),
		zstd.WithEncoderConcurrency(1),
	))
	return a
}

func pack(src fs.FS, baseURL, out string) error {
	core := newArchive()
	packs := map[string]*archive{}
	err := fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		dst := core
		if target := dictionaryTarget(name); target != "" {
			if !json.Valid(bytes.TrimPrefix(data, []byte("\ufeff"))) {
				return fmt.Errorf("词典 JSON 无效: %s", name)
			}
			if packs[target] == nil {
				packs[target] = newArchive()
			}
			dst = packs[target]
		}
		file, err := dst.writer.CreateHeader(&zip.FileHeader{Name: name, Method: zstd.ZipMethodWinZip})
		if err != nil {
			return err
		}
		_, err = file.Write(data)
		return err
	})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}
	manifest := dict.Manifest{BaseURL: baseURL, Packs: map[string]dict.Pack{}}
	for _, target := range []string{"antigravity", "capy", "claude-code", "claude-desktop"} {
		a := packs[target]
		if a == nil {
			return fmt.Errorf("没有找到 %s 词典", target)
		}
		if err := a.writer.Close(); err != nil {
			return err
		}
		p := dict.Pack{Size: int64(a.Len()), SHA256: fmt.Sprintf("%x", sha256.Sum256(a.Bytes()))}
		manifest.Packs[target] = p
		if err := os.WriteFile(filepath.Join(out, p.Filename(target)), a.Bytes(), 0644); err != nil {
			return err
		}
		fmt.Printf("  %s (%d bytes)\n", p.Filename(target), p.Size)
	}
	comment, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	if err := core.writer.SetComment(string(comment)); err != nil {
		return err
	}
	if err := core.writer.Close(); err != nil {
		return err
	}
	return os.WriteFile("patches.zip", core.Bytes(), 0644)
}

func main() {
	base := flag.String("base-url", "", "词典下载目录，默认使用对应版本的 GitHub Release")
	version := flag.String("version", "", "GitHub Release 版本号，默认取自 mygo.json")
	out := flag.String("out", "out/dictionaries", "词典包输出目录")
	flag.Parse()
	if *version == "" {
		data, err := os.ReadFile("mygo.json")
		if err != nil {
			log.Fatal(err)
		}
		var config struct{ Version string }
		if err := json.Unmarshal(data, &config); err != nil {
			log.Fatal(err)
		}
		*version = config.Version
	}
	baseURL, err := dict.BaseURL(*base, *version)
	if err != nil {
		log.Fatal(err)
	}
	src, err := patchFiles()
	if err != nil {
		log.Fatal(err)
	}
	if err := pack(src, baseURL, *out); err != nil {
		log.Fatal(err)
	}
}
