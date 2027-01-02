package admin

import (
	"strings"
	"testing"
)

// TestConsoleLoginPollUsesV8StatusAndRetries 确保登录轮询使用 CPA v8 接口，
// 且瞬时非 JSON / 网络失败不会直接停止轮询。
func TestConsoleLoginPollUsesV8StatusAndRetries(t *testing.T) {
	page := Page("/plugins/freetier2api")
	if !strings.Contains(page, `v8HostPath("/oauth/status?state="`) {
		t.Fatal("登录轮询必须使用 CPA v8 /oauth/status 接口")
	}
	if strings.Contains(page, `"/get-auth-status`) {
		t.Fatal("登录轮询仍在引用已退役的 /get-auth-status 路径")
	}
	if !strings.Contains(page, "轮询暂时失败，继续重试中") {
		t.Fatal("瞬时轮询失败应继续重试而不是停止轮询")
	}
}
