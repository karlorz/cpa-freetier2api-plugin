package admin

import (
	"context"
	"time"

	"freetier2api-plugin/internal/core"
	"freetier2api-plugin/internal/safe"
)

// referralResult 是账号表「邀请码 / 返利」列的单账号缓存读数。
type referralResult struct {
	AuthID            string `json:"auth_id,omitempty"`
	UID               string `json:"uid,omitempty"`
	VendorID          string `json:"vendor_id,omitempty"`
	OK                bool   `json:"ok"`
	Message           string `json:"message,omitempty"`
	InviteCode        string `json:"invite_code,omitempty"`
	InviteCount       int64  `json:"invite_count"`
	ValidInviteCount  int64  `json:"valid_invite_count"`
	MaxInviteCount    int64  `json:"max_invite_count,omitempty"`
	TotalCredits      int64  `json:"total_credits"`
	PendingCount      int64  `json:"pending_count"`
	CapReached        bool   `json:"cap_reached,omitempty"`
	InviterRewardEach int64  `json:"inviter_reward_each,omitempty"`
	FetchedAt         string `json:"fetched_at,omitempty"`
}

// supportsReferral 报告该供应商实例/区域是否支持邀请码查询。
func supportsReferral(vendor core.Vendor) bool {
	provider, okProvider := core.As[core.ReferralProvider](vendor)
	return okProvider && provider.SupportsReferral()
}

func (s *Service) getCachedReferral(vendorID, fileID, authID string) *referralResult {
	key := quotaCacheKey(vendorID, fileID, authID)
	if key == "" {
		return nil
	}
	s.referralMu.RLock()
	defer s.referralMu.RUnlock()
	r, ok := s.referralCache[key]
	if !ok {
		return nil
	}
	copyValue := r
	return &copyValue
}

func (s *Service) cacheReferralResult(r referralResult) {
	key := quotaCacheKey(r.VendorID, r.UID, r.AuthID)
	if key == "" {
		return
	}
	s.referralMu.Lock()
	defer s.referralMu.Unlock()
	if s.referralCache == nil {
		s.referralCache = map[string]referralResult{}
	}
	s.referralCache[key] = r
}

// refreshReferralForJob 在额度轮次里顺带刷新邀请读数；失败不影响额度结果。
func (s *Service) refreshReferralForJob(ctx context.Context, job quotaJob) {
	if !supportsReferral(job.vendor) {
		return
	}
	uid := job.credential.FileIDValue()
	identity := referralResult{
		AuthID:   core.FirstNonEmpty(job.entry.ID, job.entry.Name),
		UID:      uid,
		VendorID: job.vendor.ID(),
	}
	defer func() {
		if r := recover(); r != nil {
			identity.Message = safe.NewPanicError("referral "+uid, r).Error()
			s.cacheReferralResult(identity)
		}
	}()

	info, errQuery := s.queryReferral(ctx, job)
	if errQuery != nil {
		// 与额度一致：非确定性的上游抖动不清空已有读数，保留上次成功值并附原因。
		if prev := s.getCachedReferral(job.vendor.ID(), uid, identity.AuthID); prev != nil && prev.OK && !core.IsDefinitiveFailure(errQuery) {
			kept := *prev
			kept.Message = errQuery.Error()
			s.cacheReferralResult(kept)
			return
		}
		identity.Message = errQuery.Error()
		s.cacheReferralResult(identity)
		return
	}
	s.cacheReferralResult(referralResult{
		AuthID:            identity.AuthID,
		UID:               uid,
		VendorID:          job.vendor.ID(),
		OK:                true,
		InviteCode:        info.InviteCode,
		InviteCount:       info.InviteCount,
		ValidInviteCount:  info.ValidInviteCount,
		MaxInviteCount:    info.MaxInviteCount,
		TotalCredits:      info.TotalCredits,
		PendingCount:      info.PendingCount,
		CapReached:        info.CapReached,
		InviterRewardEach: info.InviterRewardEach,
		FetchedAt:         time.Now().Format(time.RFC3339),
	})
}

func (s *Service) queryReferral(ctx context.Context, job quotaJob) (*core.ReferralInfo, error) {
	provider, okProvider := core.As[core.ReferralProvider](job.vendor)
	if !okProvider {
		return nil, core.QuotaUnsupported(job.vendor)
	}
	return core.QueryWithRetry(ctx,
		func(credential *core.Credential) (*core.ReferralInfo, error) {
			return provider.Referral(ctx, credential)
		},
		job.credential,
		func() *core.Credential {
			return s.refreshedCredential(ctx, "", job.entry, job.vendor)
		},
	)
}
