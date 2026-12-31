//go:build packed

package dict

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 调用系统 WinHTTP，避免将完整的 Go HTTP/TLS 客户端链接到便携版。
// WinHTTP 默认跟随 HTTPS 重定向，禁止 HTTPS 降级，保留系统证书校验。
var (
	winHTTP         = windows.NewLazySystemDLL("winhttp.dll")
	openSession     = winHTTP.NewProc("WinHttpOpen")
	closeHandle     = winHTTP.NewProc("WinHttpCloseHandle")
	setTimeouts     = winHTTP.NewProc("WinHttpSetTimeouts")
	connect         = winHTTP.NewProc("WinHttpConnect")
	openRequest     = winHTTP.NewProc("WinHttpOpenRequest")
	sendRequest     = winHTTP.NewProc("WinHttpSendRequest")
	receiveResponse = winHTTP.NewProc("WinHttpReceiveResponse")
	queryHeaders    = winHTTP.NewProc("WinHttpQueryHeaders")
	readData        = winHTTP.NewProc("WinHttpReadData")
)

const (
	autoProxy         = 4
	noProxy           = 1
	flagSecure        = 0x00800000
	queryStatusNumber = 19 | 0x20000000
)

func download(address string, size int64, receiveTimeout time.Duration) ([]byte, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	host, err := windows.UTF16PtrFromString(u.Hostname())
	if err != nil {
		return nil, err
	}
	path, err := windows.UTF16PtrFromString(u.EscapedPath())
	if err != nil {
		return nil, err
	}
	port := 443
	flags, proxy := uintptr(flagSecure), uintptr(autoProxy)
	if u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "::1") {
		port, flags, proxy = 80, 0, noProxy
	} else if u.Scheme != "https" {
		return nil, fmt.Errorf("仅支持 HTTPS 词典下载地址")
	}
	if u.Port() != "" {
		port, err = strconv.Atoi(u.Port())
		if err != nil || port <= 0 || port > 65535 {
			return nil, fmt.Errorf("词典下载端口无效")
		}
	}

	deadline := time.Now().Add(time.Minute)
	agent, _ := windows.UTF16PtrFromString("AgentToCN")
	session, _, err := openSession.Call(uintptr(unsafe.Pointer(agent)), proxy, 0, 0, 0)
	if session == 0 {
		return nil, fmt.Errorf("初始化 WinHTTP: %w", err)
	}
	defer closeHandle.Call(session)
	if ok, _, err := setTimeouts.Call(session, 5000, 10000, 10000, uintptr(receiveTimeout.Milliseconds())); ok == 0 {
		return nil, fmt.Errorf("设置下载超时: %w", err)
	}
	server, _, err := connect.Call(session, uintptr(unsafe.Pointer(host)), uintptr(port), 0)
	if server == 0 {
		return nil, fmt.Errorf("连接词典服务器: %w", err)
	}
	defer closeHandle.Call(server)
	request, _, err := openRequest.Call(server, 0, uintptr(unsafe.Pointer(path)), 0, 0, 0, flags)
	if request == 0 {
		return nil, fmt.Errorf("创建下载请求: %w", err)
	}
	defer closeHandle.Call(request)
	if ok, _, err := sendRequest.Call(request, 0, 0, 0, 0, 0, 0); ok == 0 {
		return nil, fmt.Errorf("发送下载请求: %w", err)
	}
	if ok, _, err := receiveResponse.Call(request, 0); ok == 0 {
		return nil, fmt.Errorf("接收响应: %w", err)
	}
	var status uint32
	n := uint32(unsafe.Sizeof(status))
	if ok, _, err := queryHeaders.Call(request, queryStatusNumber, 0, uintptr(unsafe.Pointer(&status)), uintptr(unsafe.Pointer(&n)), 0); ok == 0 {
		return nil, fmt.Errorf("读取响应状态: %w", err)
	}
	if status != 200 {
		return nil, fmt.Errorf("HTTP %d", status)
	}

	// 即使服务器采用分块传输，也至多读取清单声明的长度加一个探测字节。
	buf := make([]byte, size+1)
	offset := 0
	for offset < len(buf) {
		if time.Now().After(deadline) {
			return nil, os.ErrDeadlineExceeded
		}
		var count uint32
		if ok, _, err := readData.Call(request, uintptr(unsafe.Pointer(&buf[offset])), uintptr(len(buf)-offset), uintptr(unsafe.Pointer(&count))); ok == 0 {
			return nil, fmt.Errorf("读取词典: %w", err)
		}
		if count == 0 {
			break
		}
		offset += int(count)
	}
	return buf[:offset], nil
}
