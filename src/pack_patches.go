//go:build ignore

// 在 src 下运行 go run pack_patches.go patches.go 生成发布版内嵌资源。
package main

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"log"
	"os"

	"github.com/klauspost/compress/zstd"
)

func main() {
	src, err := patchFiles()
	if err != nil {
		log.Fatal(err)
	}
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	w.RegisterCompressor(zstd.ZipMethodWinZip, zstd.ZipCompressor(
		zstd.WithEncoderLevel(zstd.SpeedBestCompression),
		zstd.WithEncoderConcurrency(1),
	))
	err = fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		file, err := w.CreateHeader(&zip.FileHeader{Name: name, Method: zstd.ZipMethodWinZip})
		if err != nil {
			return err
		}
		_, err = file.Write(data)
		return err
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := w.Close(); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("patches.zip", buf.Bytes(), 0644); err != nil {
		log.Fatal(err)
	}
}
