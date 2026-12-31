//go:build packed

package main

import (
	"archive/zip"
	_ "embed"
	"io/fs"
	"strings"

	"github.com/klauspost/compress/zstd"
)

//go:embed patches.zip
var packedPatches string

func patchFiles() (fs.FS, error) {
	// 只读取 ZIP 目录，具体文件在补丁引擎打开时解压。
	r, err := zip.NewReader(strings.NewReader(packedPatches), int64(len(packedPatches)))
	if err != nil {
		return nil, err
	}
	r.RegisterDecompressor(zstd.ZipMethodWinZip, zstd.ZipDecompressor())
	return r, nil
}
