//go:build !packed

package main

import (
	"embed"
	"io/fs"
)

// 开发构建和打包工具共用同一份资源，保留 .claude-plugin 等隐藏目录。
//
//go:embed all:patches
var embeddedPatches embed.FS

func patchFiles() (fs.FS, error) {
	return fs.Sub(embeddedPatches, "patches")
}
