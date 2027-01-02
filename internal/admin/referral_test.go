package admin

import (
	"context"
	"strings"
	"testing"

	"freetier2api-plugin/internal/core"
)

type stubReferralVendor struct {
	core.Vendor
	id       string
	supports bool
}

func (v stubReferralVendor) ID() string { return v.id }

func (v stubReferralVendor) SupportsReferral() bool { return v.supports }

func (v stubReferralVendor) Referral(context.Context, *core.Credential) (*core.ReferralInfo, error) {
	return &core.ReferralInfo{InviteCode: "ABC123"}, nil
}

type plainVendor struct{ core.Vendor }

func (v plainVendor) ID() string { return "other" }

func TestSupportsReferralCapability(t *testing.T) {
	if !supportsReferral(stubReferralVendor{id: "workbuddyglobal", supports: true}) {
		t.Fatal("expected referral capability for implementing vendor")
	}
	if supportsReferral(stubReferralVendor{id: "workbuddycn", supports: false}) {
		t.Fatal("vendor with SupportsReferral=false must not advertise referral")
	}
	if supportsReferral(plainVendor{}) {
		t.Fatal("vendor without ReferralProvider must not advertise referral")
	}
}

func TestReferralCacheRoundTripAndIsolation(t *testing.T) {
	s := &Service{}
	// 空缓存读取返回 nil，写入后按 vendor+fileID 命中。
	if got := s.getCachedReferral("workbuddyglobal", "file-a", "auth-a"); got != nil {
		t.Fatalf("unexpected cache hit on empty service: %+v", got)
	}
	s.cacheReferralResult(referralResult{
		VendorID:         "workbuddyglobal",
		UID:              "file-a",
		AuthID:           "auth-a",
		OK:               true,
		InviteCode:       "AWDX958P",
		ValidInviteCount: 1,
	})
	got := s.getCachedReferral("workbuddyglobal", "file-a", "auth-a")
	if got == nil || got.InviteCode != "AWDX958P" {
		t.Fatalf("cache roundtrip mismatch: %+v", got)
	}
	// 返回副本：调用方修改不能污染缓存。
	got.InviteCode = "MUTATED"
	if again := s.getCachedReferral("workbuddyglobal", "file-a", "auth-a"); again == nil || again.InviteCode != "AWDX958P" {
		t.Fatalf("cache mutated through returned pointer: %+v", again)
	}
	if other := s.getCachedReferral("workbuddyglobal", "file-b", "auth-b"); other != nil {
		t.Fatalf("different account must not share referral cache entry: %+v", other)
	}
	if crossVendor := s.getCachedReferral("workbuddycn", "file-a", "auth-a"); crossVendor != nil {
		t.Fatalf("different vendor must not share referral cache entry: %+v", crossVendor)
	}
}

func TestConsoleReferralColumnAndInviteParams(t *testing.T) {
	page := Page("/plugins/freetier2api")
	for _, needle := range []string{
		"邀请码 / 返利",
		"referralCell(account)",
		"https://www.workbuddy.ai/invite?code=",
		`id="loginInviteCode"`,
		`u.searchParams.set("invite_code", clean)`,
		`u.searchParams.set("from_promotion", "1")`,
		`withInviteParams(data.url,`,
	} {
		if !strings.Contains(page, needle) {
			t.Fatalf("console missing referral feature marker %q", needle)
		}
	}
}
