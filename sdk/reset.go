package sdk

import (
	"context"
	"errors"
	"sync"
)

// deviceResetter 只记录用户手动重置的代际。自动换身份已按用户
// 规则彻底移除：任何失败都不会调用 ResetDevice，只有用户在
// 「我的」明确点击重置时才会注册新身份。
type deviceResetter struct {
	mu sync.Mutex
	// gen 在每次用户手动重置成功后加一。猜你喜欢等会话绑定
	// 身份代际，手动重置后旧会话自动作废。
	gen uint64
}

func (r *deviceResetter) generation() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.gen
}

// noAutoResetKey 标记会话绑定的调用（如首页 cell/change 续页）：
// 失败应原样上抛，由调用方丢弃会话状态重来。保留该标记是为了
// 让会话类调用不累计身份异常连击。
type noAutoResetKey struct{}

func withNoAutoReset(ctx context.Context) context.Context {
	return context.WithValue(ctx, noAutoResetKey{}, true)
}

// ResetDevice 是唯一的主动换身份入口，只能由用户明确触发：
// 丢弃当前匿名身份并注册一台新的目录形状身份。注册尝试历史保留
// 在新档案里（自动注册预算不因手动重置清零），但手动重置本身
// 不受预算/退避阻挡。注册失败时新档案保留
// ManualResetPending，后续请求可继续完成这一次用户授权的注册，
// 用户再次点击重置也可立即重试。
func (c *Client) ResetDevice(ctx context.Context) error {
	c.resetter.mu.Lock()
	defer c.resetter.mu.Unlock()

	c.guestMu.Lock()
	defer c.guestMu.Unlock()

	var preserved *IdentityState
	if old, err := c.profileStore.Load(ctx); err == nil && old != nil {
		ensureIdentityState(old, c.clock())
		preserved = &IdentityState{
			Schema:               identityStateSchema,
			Registration:         registrationCatalog,
			ManualResetPending:   true,
			RegistrationAttempts: append([]int64(nil), old.State.RegistrationAttempts...),
			RegistrationFailures: old.State.RegistrationFailures,
			RegistrationRetryAt:  old.State.RegistrationRetryAt,
		}
	} else if err != nil && !errors.Is(err, ErrProfileNotFound) {
		return err
	}
	if preserved == nil {
		preserved = &IdentityState{
			Schema:             identityStateSchema,
			Registration:       registrationCatalog,
			ManualResetPending: true,
		}
	}

	p, err := NewAnonymousDeviceProfile(nil, c.clock)
	if err != nil {
		return err
	}
	dev := c.newIdentityDevice()
	p.Device = &dev
	p.State = preserved
	if err := c.profileStore.Save(ctx, p); err != nil {
		return err
	}

	// 旧身份的运行状态全部作废：通道健康、本地判定、失败连击
	// 与猜你喜欢会话都不带进新身份。重置后不立即探测/扫通道，
	// 等用户下一次真实请求自然验证。
	c.channels.reset()
	c.localVerdict.Store(localVerdictUnknown)
	c.localVerdictAtMs.Store(0)
	c.localVerdictTTLMs.Store(0)
	c.lastLocalProbeAtMs.Store(0)
	c.localFailCount.Store(0)
	c.identityFailureStreak.Store(0)
	c.identityLoadedKey = ""
	// video_detail 的 110001 冷却绑定旧身份：新身份不应继承
	// 30 分钟强制 multi，先给它一次 video_detail 的机会。
	c.videoDetailDownUntilMs.Store(0)
	// 排队中的本地探测测的是旧身份，结论不能记到新身份上。
	c.localProbeAgain.Store(false)
	c.localProbeAgainConfirm.Store(false)
	c.localProbeAgainEpisode.Store("")
	// 防抖中的运行状态保存同样作废，避免旧状态在重置后落盘。
	c.statePersistMu.Lock()
	if c.statePersistTimer != nil {
		c.statePersistTimer.Stop()
		c.statePersistTimer = nil
	}
	c.statePersistMu.Unlock()
	// 内容键与旧设备 id 绑定、AB 配置快照按旧身份下发，一并清掉；
	// 分集时长/content_type、音色表是内容事实，与身份无关，保留。
	c.contentKeyMu.Lock()
	c.contentKeys = nil
	c.contentKeyMu.Unlock()
	c.configMu.Lock()
	c.configSnap = nil
	c.configMu.Unlock()
	c.guessMu.Lock()
	c.guessSession = nil
	c.guessMu.Unlock()
	if c.signingMode() == SigningModeLocal {
		c.effSignMode.Store(SigningModeLocal)
	}

	if err := c.registerIdentityLocked(ctx, p, true); err != nil {
		return err
	}
	c.resetter.gen++
	if c.logger != nil {
		c.logger.Printf("anonymous identity manually reset by user; new unified identity registered")
	}
	return nil
}
