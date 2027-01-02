package workbuddy

// 本文件实现 WorkBuddy 国际版的邀请码与邀请奖励查询。
//
// 上游接口 GET /activity/workbuddy/invitation/v2/my-progress（Web 控制台
// 「Refer Friends」弹窗同源）接受官方 OAuth Bearer 凭证。返回数据里
// invite_count 是已绑定人数，valid_invite_count 是已达成「首条消息」的
// 有效邀请人数，total_credits 是已到账的邀请积分。

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"freetier2api-plugin/internal/core"
)

const referralProgressPath = "/activity/workbuddy/invitation/v2/my-progress"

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
	return &core.ReferralInfo{
		InviteCode:        strings.TrimSpace(payload.InviteCode),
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
