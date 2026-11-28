package tests

// Credential JSON account creation must use the fake host's in-memory storage.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"freetier2api-plugin/cpasdk/pluginabi"
	"freetier2api-plugin/cpasdk/pluginapi"
	"freetier2api-plugin/internal/hostbridge"
)

func TestAccountAddCredentialJSONAutoClawGlobal(t *testing.T) {
	host := installFakeHost(t)
	setupTestPlugin(t)
	work := t.TempDir()
	chdirForTest(t, work)
	var saved pluginapi.HostAuthSaveRequest
	hostbridge.Configure(func(callbackID, method string, payload any) (json.RawMessage, error) {
		if method == pluginabi.MethodHostAuthSave {
			if errDecode := json.Unmarshal(mustMarshal(payload), &saved); errDecode != nil {
				return nil, errDecode
			}
		}
		return host.call(callbackID, method, payload)
	})

	credential := map[string]any{
		"accessToken":  "at-test-123",
		"refreshToken": "rt-test-456",
		"region":       "global",
	}
	encoded, _ := json.Marshal(credential)

	response := managementCallWithBody(t, "POST", "/accounts/add", map[string]any{
		"vendor":          "autoclawglobal",
		"credential_json": string(encoded),
		"label":           "intl-test",
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("/accounts/add = %d: %s", response.StatusCode, response.Body)
	}
	var payload struct {
		OK      bool   `json:"ok"`
		AuthID  string `json:"auth_id"`
		Message string `json:"message"`
		Error   string `json:"error"`
	}
	if errUnmarshal := json.Unmarshal(response.Body, &payload); errUnmarshal != nil {
		t.Fatalf("decode response: %v (%s)", errUnmarshal, response.Body)
	}
	if !payload.OK {
		t.Fatalf("add failed: %s", response.Body)
	}
	if !strings.HasPrefix(payload.AuthID, "autoclawglobal-") {
		t.Fatalf("auth file name = %q, want autoclawglobal-*", payload.AuthID)
	}
	if saved.Name != payload.AuthID || len(saved.JSON) == 0 {
		t.Fatalf("credential was not saved through the fake host: name=%q", saved.Name)
	}
	var stored map[string]any
	if errDecode := json.Unmarshal(saved.JSON, &stored); errDecode != nil {
		t.Fatalf("decode saved credential: %v", errDecode)
	}
	if stored["accessToken"] != credential["accessToken"] || stored["vendor"] != "autoclawglobal" {
		t.Fatal("saved credential must preserve the token and vendor")
	}
	if _, errStat := os.Stat(filepath.Join(work, payload.AuthID)); !os.IsNotExist(errStat) {
		t.Fatalf("credential must remain in fake-host memory: stat error=%v", errStat)
	}
}

func TestAccountAddCredentialJSONRejectsMalformed(t *testing.T) {
	installFakeHost(t)
	setupTestPlugin(t)

	response := managementCallWithBody(t, "POST", "/accounts/add", map[string]any{
		"vendor":          "autoclawglobal",
		"credential_json": "not-an-object",
	})
	// 通道必须拒绝畸形 JSON（400 参数错误），而不是落盘一个坏文件。
	if response.StatusCode == http.StatusOK {
		var payload struct {
			OK    bool   `json:"ok"`
			Error string `json:"error"`
		}
		_ = json.Unmarshal(response.Body, &payload)
		if payload.OK {
			t.Fatalf("malformed credential_json should not be accepted: %s", response.Body)
		}
		if !strings.Contains(string(response.Body), "JSON") {
			t.Fatalf("unexpected rejection reason: %s", response.Body)
		}
	}
}
