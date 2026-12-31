//go:build packed

package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"

	"agenttocn/internal/dict"
	"github.com/klauspost/compress/zstd"
)

//go:embed patches.zip
var packedPatches string

type packedFS struct {
	*zip.Reader
	manifest   dict.Manifest
	offlineDir string
}

func openArchive(data io.ReaderAt, size int64) (*zip.Reader, error) {
	r, err := zip.NewReader(data, size)
	if err != nil {
		return nil, err
	}
	r.RegisterDecompressor(zstd.ZipMethodWinZip, zstd.ZipDecompressor())
	return r, nil
}

func patchFiles() (fs.FS, error) {
	core, err := openArchive(strings.NewReader(packedPatches), int64(len(packedPatches)))
	if err != nil {
		return nil, err
	}
	p := &packedFS{Reader: core}
	if err := json.Unmarshal([]byte(core.Comment), &p.manifest); err != nil {
		return nil, fmt.Errorf("内嵌词典清单无效，请重新打包: %w", err)
	}
	return p, nil
}

// ForTarget 仅为本次安装合并目录索引。每个 zip.File 仍从所属的只读压缩包按需解压。
func (p *packedFS) ForTarget(target string, logFn func(string)) (fs.FS, error) {
	data, err := p.manifest.Load(target, p.offlineDir, logFn)
	if err != nil {
		return nil, err
	}
	dictZip, err := openArchive(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("打开 %s 词典包失败: %w", target, err)
	}
	return &zip.Reader{File: append(slices.Clip(p.File), dictZip.File...)}, nil
}
