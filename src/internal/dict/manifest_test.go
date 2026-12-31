package dict

import "testing"

func TestBaseURL(t *testing.T) {
	for _, v := range []string{"0.2.0", "v0.2.0"} {
		got, err := BaseURL("", v)
		if err != nil || got != Repository+"/releases/download/0.2.0" {
			t.Errorf("版本 %q 的发布地址错误: %q, %v", v, got, err)
		}
	}
	for _, u := range []string{"https://example.org/dict", "http://127.0.0.1:8080", "http://[::1]:9090"} {
		if got, err := BaseURL(u+"/", "v0.2.0"); err != nil || got != u {
			t.Errorf("自定义地址错误: %q, %v", got, err)
		}
	}
	for _, u := range []string{"http://example.org", "file:///test", "https://", "https://user@example.org", "https://example.org/?x", "https://example.org/#x"} {
		if _, err := BaseURL(u, ""); err == nil {
			t.Errorf("不应接受 %s", u)
		}
	}
}
