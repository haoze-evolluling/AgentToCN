//go:build packed

package dict

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testManifest(baseURL, data string) Manifest {
	return Manifest{BaseURL: baseURL, Packs: map[string]Pack{
		"test": {Size: int64(len(data)), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(data)))},
	}}
}

func TestCacheRepairAndVersionChange(t *testing.T) {
	root, offline := t.TempDir(), t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if !strings.HasPrefix(r.URL.Path, "/词典 包/") {
			t.Errorf("下载路径错误 %s", r.URL.Path)
		}
		fmt.Fprint(w, "first")
	}))
	defer server.Close()
	base, err := BaseURL(server.URL+"/词典 包/", "")
	if err != nil {
		t.Fatal(err)
	}
	current := testManifest(base, "first")
	next := testManifest(base, "other")
	load := func(m Manifest, want string, hits int32) {
		t.Helper()
		data, err := m.Load("test", offline, func(string) {})
		if err != nil || string(data) != want || requests.Load() != hits {
			t.Fatalf("实际收到 %q，错误 %v，发出 %d 次请求", data, err, requests.Load())
		}
	}
	cache := filepath.Join(root, "AgentToCN", "dictionaries", "test.zip")
	load(current, "first", 1)
	load(current, "first", 1)
	if err := os.WriteFile(cache, []byte("wrong"), 0600); err != nil {
		t.Fatal(err)
	}
	load(current, "first", 2)
	if _, err := next.Load("test", offline, func(string) {}); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("同长度错误版本未被拒绝: %v", err)
	}
	load(current, "first", 3)
	server.Close()
	load(current, "first", 3)
	if _, err := next.Load("test", offline, func(string) {}); err == nil {
		t.Fatal("断网且没有匹配的缓存时应失败")
	}
	local := filepath.Join(offline, next.Packs["test"].Filename("test"))
	if err := os.WriteFile(local, []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	load(next, "other", 3)
	if err := os.Remove(local); err != nil {
		t.Fatal(err)
	}
	load(next, "other", 3)
	files, err := os.ReadDir(filepath.Dir(cache))
	if err != nil || len(files) != 1 || files[0].Name() != "test.zip" {
		t.Fatal("切换版本后缓存目录异常", err)
	}
}

func TestInvalidResponses(t *testing.T) {
	for _, bad := range []string{"", "x", "abcde", strings.Repeat("x", 8192)} {
		t.Run(fmt.Sprint(len(bad)), func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("LOCALAPPDATA", root)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.(http.Flusher).Flush()
				fmt.Fprint(w, bad)
			}))
			defer server.Close()
			m := testManifest(server.URL, "valid")
			offline := t.TempDir()
			name := m.Packs["test"].Filename("test")
			if err := os.WriteFile(filepath.Join(offline, name), []byte("wrong"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := m.Load("test", offline, func(string) {}); err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("损坏数据未被拒绝或未提示离线包名: %v", err)
			}
			if _, err := os.Stat(filepath.Join(root, "AgentToCN")); !os.IsNotExist(err) {
				t.Fatal("损坏数据不应生成缓存")
			}
		})
	}
}

func TestDownloadRedirectAndLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/asset", http.StatusFound)
			return
		}
		w.(http.Flusher).Flush()
		fmt.Fprint(w, "0123456789")
	}))
	defer server.Close()
	data, err := download(server.URL+"/", 5, time.Second)
	if err != nil || !bytes.Equal(data, []byte("012345")) {
		t.Fatalf("重定向或读取上限异常: %q %v", data, err)
	}
}

func TestDownloadTimeout(t *testing.T) {
	done := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
		}
	}))
	defer server.Close()
	defer close(done)
	if _, err := download(server.URL+"/", 5, 150*time.Millisecond); err == nil {
		t.Fatal("等待响应超时未报错")
	}
}
