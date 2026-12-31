//go:build packed

package dict

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func (p Pack) verify(data []byte) error {
	if int64(len(data)) != p.Size {
		return fmt.Errorf("词典大小不符，需要 %d 字节，收到 %d 字节", p.Size, len(data))
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != p.SHA256 {
		return errors.New("词典 SHA-256 校验失败")
	}
	return nil
}

func (p Pack) readFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, p.Size+1))
	if err != nil {
		return nil, err
	}
	return data, p.verify(data)
}

func saveCache(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".dict-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err != nil {
		return err
	} else if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

// Load 每个目标只保留一份压缩缓存，内容版本由内嵌 SHA-256 决定。
func (m Manifest) Load(target, offlineDir string, logFn func(string)) ([]byte, error) {
	p, ok := m.Packs[target]
	if !ok || p.Size <= 0 || len(p.SHA256) != 64 {
		return nil, fmt.Errorf("内嵌清单缺少有效的 %s 词典", target)
	}
	name := p.Filename(target)
	var cache string
	if root, err := os.UserCacheDir(); err == nil {
		cache = filepath.Join(root, "AgentToCN", "dictionaries", target+".zip")
		if data, err := p.readFile(cache); err == nil {
			logFn("[OK] 已校验并使用本地词典缓存。")
			return data, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			logFn("[!] 本地词典缓存不可用或版本不匹配，将重新获取。")
		}
	}
	if offlineDir == "" {
		if exe, err := os.Executable(); err == nil {
			offlineDir = filepath.Dir(exe)
		}
	}
	var data []byte
	if offlineDir != "" {
		local, err := p.readFile(filepath.Join(offlineDir, name))
		if err == nil {
			logFn("[OK] 已校验并导入离线词典包。")
			data = local
		} else if !errors.Is(err, os.ErrNotExist) {
			logFn("[!] 离线词典包无效，将尝试在线获取。")
		}
	}
	if data == nil {
		logFn(fmt.Sprintf("[*] 正在下载 %s 词典（%d 字节）...", target, p.Size))
		var err error
		data, err = download(m.BaseURL+"/"+name, p.Size, 15*time.Second)
		if err == nil {
			err = p.verify(data)
		}
		if err != nil {
			return nil, fmt.Errorf("获取 %s 词典失败，请检查网络或将 %s 放到 EXE 同目录后重试: %w", target, name, err)
		}
		logFn("[OK] 词典下载与校验完成。")
	}
	if cache == "" || saveCache(cache, data) != nil {
		logFn("[!] 无法保存词典缓存，本次继续使用已校验的词典。")
	}
	return data, nil
}
