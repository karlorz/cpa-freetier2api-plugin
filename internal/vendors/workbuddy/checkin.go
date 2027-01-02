package workbuddy

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"freetier2api-plugin/internal/core"
)

// globalDailyCheckin follows the WorkBuddy AI desktop billing flow supported by Magpie 0.2.71.
// A missing or failed status response must never cause a claim.
func (c *Client) globalDailyCheckin(cred *Credential, base string) (*CheckinResult, error) {
	if reason := checkinUnsupportedReason(cred); reason != "" {
		return &CheckinResult{NotRecorded: true, Message: reason}, nil
	}
	status, code, msg, data, raw, err := c.claimDailyCheckin(cred, base+checkinActivityStatusPath)
	if err != nil {
		return nil, fmt.Errorf("查询签到状态: %w", err)
	}
	if result := globalCheckinOutcome(status, code, msg); result != nil {
		return result, nil
	}
	if code != 0 || status >= http.StatusBadRequest {
		return nil, fmt.Errorf("查询签到状态: %w", globalCheckinError(status, code, raw))
	}
	var activity struct {
		Active       *bool  `json:"active"`
		Checked      *bool  `json:"today_checked_in"`
		CheckedCamel bool   `json:"todayCheckedIn"`
		TodayCredit  *int64 `json:"today_credit"`
		DailyCredit  int64  `json:"daily_credit"`
		Streak       int64  `json:"streak_days"`
	}
	if err := json.Unmarshal(data, &activity); err != nil {
		return nil, fmt.Errorf("解析签到状态: %w", err)
	}
	if activity.Active == nil {
		return nil, fmt.Errorf("签到状态缺少 active 字段")
	}
	if !*activity.Active {
		return &CheckinResult{NotRecorded: true, Message: "签到活动未开启"}, nil
	}
	checked := activity.CheckedCamel
	if activity.Checked != nil {
		checked = *activity.Checked
	}
	if checked {
		credit := activity.DailyCredit
		if activity.TodayCredit != nil {
			credit = *activity.TodayCredit
		}
		return &CheckinResult{Already: true, Credit: credit, Streak: activity.Streak}, nil
	}

	status, code, msg, data, raw, err = c.claimDailyCheckin(cred, base+dailyCheckinPathV2)
	if status == http.StatusUnauthorized {
		probeStatus, probeCode, _, probeData, _, probeErr := c.claimDailyCheckin(cred, base+"/billing/meter/get-user-resource-summary")
		if probeErr == nil && probeStatus == http.StatusOK && probeCode == 0 && len(probeData) > 0 && string(probeData) != "null" {
			return &CheckinResult{NotRecorded: true, Message: "签到请求被拒绝，请使用 WorkBuddy AI 官方桌面端签到"}, nil
		}
	}
	if err != nil {
		return nil, err
	}
	if result := globalCheckinOutcome(status, code, msg); result != nil {
		return result, nil
	}
	if code != 0 || status >= http.StatusBadRequest {
		return nil, globalCheckinError(status, code, raw)
	}
	var receipt struct {
		Credit  int64  `json:"credit"`
		Streak  int64  `json:"streak_days"`
		Message string `json:"message"`
	}
	if len(data) != 0 {
		if err := json.Unmarshal(data, &receipt); err != nil {
			return nil, fmt.Errorf("解析签到回执: %w", err)
		}
	}
	if receipt.Credit <= 0 {
		return &CheckinResult{NotRecorded: true, Message: core.FirstNonEmpty(receipt.Message, msg, "签到回执未确认积分发放")}, nil
	}
	return &CheckinResult{Credit: receipt.Credit, Streak: receipt.Streak, Message: core.FirstNonEmpty(receipt.Message, msg)}, nil
}

func globalCheckinOutcome(status int, code int64, msg string) *CheckinResult {
	if status == http.StatusUnauthorized || status >= http.StatusInternalServerError {
		return nil
	}
	switch code {
	case 1001:
		return &CheckinResult{Already: true}
	case 1002:
		return &CheckinResult{NotRecorded: true, Message: core.FirstNonEmpty(msg, "账号没有签到资格")}
	case 1003:
		return &CheckinResult{NotRecorded: true, Message: core.FirstNonEmpty(msg, "签到活动未开启或已结束")}
	}
	return nil
}

func globalCheckinError(status int, code int64, raw []byte) error {
	if code == 10000 && status < http.StatusBadRequest {
		return &core.Failure{Kind: core.FailureKindTransient, Status: status, Code: "10000", Msg: Classify(status, string(raw)).Msg}
	}
	return Classify(status, string(raw))
}

// The international meter uses the account login and plain billing headers. Do not send
// the CLI user-agent or synthesize a desktop device token when the server requires its app.
func (c *Client) applyGlobalCheckinHeaders(req *http.Request, cred *Credential) {
	version := core.FirstNonEmpty(c.opts.ClientVersion, defaultClientVersion)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "WorkBuddy/"+version)
	req.Header.Set("Authorization", "Bearer "+cred.AccessTokenValue())
	req.Header.Set("X-User-Id", cred.UIDValue())
	req.Header.Set("X-Domain", core.FirstNonEmpty(strings.TrimSpace(cred.DomainValue()), req.URL.Hostname()))
	req.Header.Set("X-Product", "SaaS")
	req.Header.Set("X-IDE-Type", "WorkBuddy")
}

// ---- 邀请码与邀请奖励查询（国际版） ----

const (
	referralProgressPath = "/activity/workbuddy/invitation/v2/my-progress"
	referralMyCodePath   = "/activity/workbuddy/invitation/v2/my-code"
)

// SupportsReferral 报告本实例是否提供邀请码查询（国际版支持，国内版未验证）。
func (v *adapter) SupportsReferral() bool {
	return v.region.IsGlobal()
}

// Referral 查询账号邀请码与邀请奖励读数。
func (v *adapter) Referral(ctx context.Context, cred *core.Credential) (*core.ReferralInfo, error) {
	if !v.region.IsGlobal() {
		return nil, fmt.Errorf("referral query is only supported for workbuddy global")
	}
	native, errNative := v.Native(cred)
	if errNative != nil {
		return nil, errNative
	}
	client := v.client(ctx)
	return client.FetchReferralProgress(ctx, native)
}

// FetchReferralProgress 拉取并归一化 /my-progress 返回。
func (c *Client) FetchReferralProgress(ctx context.Context, cred *Credential) (*core.ReferralInfo, error) {
	if cred == nil {
		return nil, fmt.Errorf("credential is nil")
	}
	if !cred.Realm().IsGlobal() {
		return nil, fmt.Errorf("referral query is only supported for workbuddy global")
	}
	endpoints := GetEndpoints(cred.Realm())
	req, errReq := http.NewRequestWithContext(ctx, http.MethodGet, endpoints.ChatBase+referralProgressPath, nil)
	if errReq != nil {
		return nil, fmt.Errorf("build referral progress request: %w", errReq)
	}
	applyCommonHeaders(req, c, cred)
	applyAuthHeaders(req, cred)

	raw, errCall := c.doJSON(req)
	if errCall != nil {
		return nil, errCall
	}
	var payload struct {
		InviteCode           string `json:"invite_code"`
		InviteCount          int64  `json:"invite_count"`
		ValidInviteCount     int64  `json:"valid_invite_count"`
		MaxInviteCount       int64  `json:"max_invite_count"`
		TotalCredits         int64  `json:"total_credits"`
		CapReached           bool   `json:"cap_reached"`
		InviterRewardCredits int64  `json:"inviter_reward_credits"`
		InviteeRewardCredits int64  `json:"invitee_reward_credits"`
	}
	if errUnmarshal := json.Unmarshal(raw, &payload); errUnmarshal != nil {
		return nil, fmt.Errorf("decode referral progress: %w", errUnmarshal)
	}
	pending := payload.InviteCount - payload.ValidInviteCount
	if pending < 0 {
		pending = 0
	}
	// 部分账号在 my-progress 里 invite_code 为空，但 my-code 已分配邀请码（实测 7 号中 5 号如此）。
	// 兜底拉取失败不影响已拿到的邀请进度读数。
	inviteCode := strings.TrimSpace(payload.InviteCode)
	if inviteCode == "" {
		if code, errCode := c.fetchMyInviteCode(ctx, endpoints.ChatBase, cred); errCode == nil {
			inviteCode = code
		}
	}
	return &core.ReferralInfo{
		InviteCode:        inviteCode,
		InviteCount:       payload.InviteCount,
		ValidInviteCount:  payload.ValidInviteCount,
		MaxInviteCount:    payload.MaxInviteCount,
		TotalCredits:      payload.TotalCredits,
		PendingCount:      pending,
		CapReached:        payload.CapReached,
		InviterRewardEach: payload.InviterRewardCredits,
		InviteeBonusEach:  payload.InviteeRewardCredits,
	}, nil
}

// fetchMyInviteCode 从 /my-code 读取账号已分配的邀请码。
func (c *Client) fetchMyInviteCode(ctx context.Context, base string, cred *Credential) (string, error) {
	req, errReq := http.NewRequestWithContext(ctx, http.MethodGet, base+referralMyCodePath, nil)
	if errReq != nil {
		return "", fmt.Errorf("build referral my-code request: %w", errReq)
	}
	applyCommonHeaders(req, c, cred)
	applyAuthHeaders(req, cred)
	raw, errCall := c.doJSON(req)
	if errCall != nil {
		return "", errCall
	}
	var payload struct {
		InviteCode string `json:"invite_code"`
	}
	if errUnmarshal := json.Unmarshal(raw, &payload); errUnmarshal != nil {
		return "", fmt.Errorf("decode referral my-code: %w", errUnmarshal)
	}
	return strings.TrimSpace(payload.InviteCode), nil
}
