package dict

import "testing"

func TestBaseURL(t *testing.T) {
	for _, v := range []string{"1.2.3", "v1.2.3"} {
		got, err := BaseURL("", v)
		if err != nil || got != Repository+"/releases/download/v1.2.3" {
			t.Errorf("发布版本地址错误: %q, %v", got, err)
		}
	}
	for _, u := range []string{"https://example.org/dict", "http://127.0.0.1:8080", "http://[::1]:9090"} {
		if got, err := BaseURL(u+"/", ""); err != nil || got != u {
			t.Errorf("自定义地址错误: %q, %v", got, err)
		}
	}
	for _, u := range []string{"http://example.org", "file:///test", "https://", "https://user@example.org", "https://example.org/?x", "https://example.org/#x"} {
		if _, err := BaseURL(u, ""); err == nil {
			t.Errorf("不应接受 %s", u)
		}
	}
}
