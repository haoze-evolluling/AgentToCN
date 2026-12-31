// Package dict 描述随发布版生成的独立词典包。
package dict

import (
	"fmt"
	"net/url"
	"strings"
)

const Repository = "https://github.com/haoze-evolluling/AgentToCN"

// Manifest 保存在内嵌 ZIP 的注释里，校验信息始终随 EXE 发布。
type Manifest struct {
	BaseURL string
	Packs   map[string]Pack
}

type Pack struct {
	Size   int64
	SHA256 string
}

func (p Pack) Filename(target string) string {
	return "AgentToCN-" + target + "-" + p.SHA256 + ".zip"
}

func BaseURL(base, version string) (string, error) {
	if base == "" {
		base = Repository + "/releases/download/v" + strings.TrimPrefix(version, "v")
	}
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
		(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))) {
		return "", fmt.Errorf("词典地址须为不含凭据、查询参数或片段的 HTTPS 目录（本机回环测试可用 HTTP）")
	}
	return strings.TrimRight(u.String(), "/"), nil
}
