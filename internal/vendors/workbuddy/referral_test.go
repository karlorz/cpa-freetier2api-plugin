package workbuddy

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"freetier2api-plugin/internal/core"
)

func TestWorkBuddySupportsReferralByRegion(t *testing.T) {
	global := &adapter{region: RegionGlobal}
	if !global.SupportsReferral() {
		t.Fatal("workbuddy global adapter must support referral")
	}
	cn := &adapter{region: RegionCN}
	if cn.SupportsReferral() {
		t.Fatal("workbuddy cn adapter must not advertise unverified referral support")
	}
	if _, ok := interface{}(global).(core.ReferralProvider); !ok {
		t.Fatal("adapter must implement core.ReferralProvider")
	}
}

func TestFetchReferralProgressMapsProgress(t *testing.T) {
	var requestedMethod, requestedURL string
	installHostHTTP(t, func(method, rawURL string) (int, string) {
		requestedMethod = method
		requestedURL = rawURL
		return http.StatusOK, `{"code":0,"msg":"ok","data":{` +
			`"invite_code":"AWDX958P","invite_count":3,"valid_invite_count":1,` +
			`"max_invite_count":15,"total_credits":100,"cap_reached":false,` +
			`"inviter_reward_credits":100,"invitee_reward_credits":80}}`
	})

	client := NewClient(newRuntime(core.Env{}), Options{Context: context.Background()})
	info, errFetch := client.FetchReferralProgress(context.Background(), testGlobalCredential("uid-ref"))
	if errFetch != nil {
		t.Fatalf("FetchReferralProgress error = %v", errFetch)
	}
	if requestedMethod != http.MethodGet || requestedURL != "https://www.workbuddy.ai"+referralProgressPath {
		t.Fatalf("request = %s %s, want GET https://www.workbuddy.ai%s", requestedMethod, requestedURL, referralProgressPath)
	}
	if info.InviteCode != "AWDX958P" || info.InviteCount != 3 || info.ValidInviteCount != 1 || info.PendingCount != 2 {
		t.Fatalf("invite counts mismatch: %+v", info)
	}
	if info.MaxInviteCount != 15 || info.TotalCredits != 100 || info.InviterRewardEach != 100 || info.InviteeBonusEach != 80 {
		t.Fatalf("reward fields mismatch: %+v", info)
	}
}

func TestFetchReferralProgressClampsNegativePending(t *testing.T) {
	installHostHTTP(t, func(_, _ string) (int, string) {
		return http.StatusOK, `{"code":0,"data":{"invite_code":"CODE","invite_count":1,"valid_invite_count":3}}`
	})
	client := NewClient(newRuntime(core.Env{}), Options{Context: context.Background()})
	info, errFetch := client.FetchReferralProgress(context.Background(), testGlobalCredential("uid-clamp"))
	if errFetch != nil {
		t.Fatalf("FetchReferralProgress error = %v", errFetch)
	}
	if info.PendingCount != 0 {
		t.Fatalf("PendingCount = %d, want 0", info.PendingCount)
	}
}

func TestFetchReferralProgressRejectsCNBeforeRequest(t *testing.T) {
	called := false
	installHostHTTP(t, func(_, _ string) (int, string) {
		called = true
		return http.StatusOK, `{"code":0,"data":{}}`
	})
	client := NewClient(newRuntime(core.Env{}), Options{Context: context.Background()})
	cred := testGlobalCredential("uid-cn")
	cred.SetRealm(RegionCN)
	if _, errFetch := client.FetchReferralProgress(context.Background(), cred); errFetch == nil {
		t.Fatal("CN credential must be rejected for referral query")
	}
	if called {
		t.Fatal("CN rejection must happen before any HTTP request")
	}
}

func TestFetchReferralProgressSurfacesBusinessError(t *testing.T) {
	installHostHTTP(t, func(_, _ string) (int, string) {
		return http.StatusOK, `{"code":12301,"msg":"invalid invite code","data":null}`
	})
	client := NewClient(newRuntime(core.Env{}), Options{Context: context.Background()})
	_, errFetch := client.FetchReferralProgress(context.Background(), testGlobalCredential("uid-err"))
	if errFetch == nil || !strings.Contains(errFetch.Error(), "invalid invite code") {
		t.Fatalf("error = %v, want upstream message surfaced", errFetch)
	}
}

func TestFetchReferralProgressFallsBackToMyCode(t *testing.T) {
	myCodeCalls := 0
	installHostHTTP(t, func(_, rawURL string) (int, string) {
		if strings.HasSuffix(rawURL, referralMyCodePath) {
			myCodeCalls++
			return http.StatusOK, `{"code":0,"data":{"invite_code":"55GQKSRJ","expires_at":"never"}}`
		}
		return http.StatusOK, `{"code":0,"data":{"invite_code":"","invite_count":2,"valid_invite_count":1}}`
	})
	client := NewClient(newRuntime(core.Env{}), Options{Context: context.Background()})
	info, errFetch := client.FetchReferralProgress(context.Background(), testGlobalCredential("uid-fallback"))
	if errFetch != nil {
		t.Fatalf("FetchReferralProgress error = %v", errFetch)
	}
	if info.InviteCode != "55GQKSRJ" || myCodeCalls != 1 {
		t.Fatalf("fallback code = %q (my-code calls=%d), want 55GQKSRJ once", info.InviteCode, myCodeCalls)
	}
	if info.InviteCount != 2 || info.ValidInviteCount != 1 || info.PendingCount != 1 {
		t.Fatalf("progress counts not preserved: %+v", info)
	}
}

func TestFetchReferralProgressMyCodeFallbackFailureIsNonFatal(t *testing.T) {
	installHostHTTP(t, func(_, rawURL string) (int, string) {
		if strings.HasSuffix(rawURL, referralMyCodePath) {
			return http.StatusOK, `{"code":99999,"msg":"my-code unavailable"}`
		}
		return http.StatusOK, `{"code":0,"data":{"invite_code":"","invite_count":1,"valid_invite_count":0}}`
	})
	client := NewClient(newRuntime(core.Env{}), Options{Context: context.Background()})
	info, errFetch := client.FetchReferralProgress(context.Background(), testGlobalCredential("uid-nonfatal"))
	if errFetch != nil {
		t.Fatalf("my-code fallback failure must not fail progress: %v", errFetch)
	}
	if info.InviteCode != "" || info.InviteCount != 1 {
		t.Fatalf("unexpected info on nonfatal fallback: %+v", info)
	}
}
