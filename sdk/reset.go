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
// 丢弃当前匿名身份并注册一台新的统一身份。注册尝试历史保留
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
			Registration:         registrationUnifiedEnriched,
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
			Registration:       registrationUnifiedEnriched,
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
	c.guessMu.Lock()
	c.guessSession = nil
	c.guessMu.Unlock()
	if c.signingMode() == SigningModeLocal {
		c.effSignMode.Store(SigningModeLocal)
	}

	if err := c.registerUnifiedLocked(ctx, p, true); err != nil {
		return err
	}
	c.resetter.gen++
	if c.logger != nil {
		c.logger.Printf("anonymous identity manually reset by user; new unified identity registered")
	}
	return nil
}
