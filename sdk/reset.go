package sdk

import (
	"context"
	"errors"
	"sync"
)

// deviceResetter 记录身份代际：用户手动重置与自动轮换
// （2026-12-16 用户批准，见 rotation.go）成功后都加一。猜你
// 喜欢等会话绑定代际，换身份后旧会话自动作废。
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

// ResetDevice 是用户手动换身份入口（「我的」明确点击）：
// 丢弃当前匿名身份并注册一台新的 TV 形状身份。自动轮换走同一
// 条路径（resetDevice manual=false，见 rotation.go）。注册尝试
// 历史保留在新档案里，但换身份本身不受预算/退避阻挡。注册失
// 败时新档案保留 ManualResetPending，后续请求可继续完成这次
// 注册，用户再次点击重置也可立即重试。
func (c *Client) ResetDevice(ctx context.Context) error {
	return c.resetDevice(ctx, true)
}

func (c *Client) resetDevice(ctx context.Context, manual bool) error {
	c.resetter.mu.Lock()
	defer c.resetter.mu.Unlock()

	c.guestMu.Lock()
	defer c.guestMu.Unlock()

	var preserved *IdentityState
	var preservedOAID, preservedKlink string
	if old, err := c.profileStore.Load(ctx); err == nil && old != nil {
		ensureIdentityState(old, c.clock())
		preserved = &IdentityState{
			Schema:               identityStateSchema,
			Registration:         registrationCatalog,
			ManualResetPending:   true,
			RegistrationAttempts: append([]int64(nil), old.State.RegistrationAttempts...),
			RegistrationFailures: old.State.RegistrationFailures,
			RegistrationRetryAt:  old.State.RegistrationRetryAt,
			// 设备/安装级事实跨换身份保留：apk_first_install_time
			// 与 OAID 值/query_times 是这台"手机"的属性，官方
			// 重注册不重置；klink_egdi 随 applog 头出示、注册
			// 响应带新值时覆盖。
			ApkFirstInstallTime: old.State.ApkFirstInstallTime,
			OAIDQueryTimes:      old.State.OAIDQueryTimes,
		}
		preservedOAID = old.OAID
		preservedKlink = old.KlinkEgdi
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
	if preservedOAID != "" {
		p.OAID = preservedOAID
	}
	p.KlinkEgdi = preservedKlink
	dev := c.newIdentityDevice()
	p.Device = &dev
	p.State = preserved
	if err := c.profileStore.Save(ctx, p); err != nil {
		return err
	}

	// 自动轮换保留与身份无关的策略状态：通道健康/动态首选
	// （成功通道最前是跨身份的用户规则，清掉首选等于废掉该
	// 规则）、本地判定、失败连击迟滞
	// 与生效方式。手动重置则全部作废（用户明确换身份重来）。
	var keepPref, keepPrefConfig string
	var keepChannels map[string]ChannelHealthState
	var keepVerdict, keepFailCount, keepEff int32
	var keepVerdictAt, keepVerdictTTL, keepLastProbe int64
	if !manual {
		keepPref, keepPrefConfig, keepChannels = c.channels.snapshot(c.clock())
		keepVerdict = c.localVerdict.Load()
		keepVerdictAt = c.localVerdictAtMs.Load()
		keepVerdictTTL = c.localVerdictTTLMs.Load()
		keepLastProbe = c.lastLocalProbeAtMs.Load()
		keepFailCount = c.localFailCount.Load()
		keepEff = c.effSignMode.Load()
	}
	// 旧身份的运行状态全部作废：通道健康、本地判定、失败连击
	// 与猜你喜欢会话都不带进新身份。重置后不立即探测/扫通道，
	// 等用户下一次真实请求自然验证。自动轮换在注册成功后把
	// 上面保留的策略状态装回（见下方）。
	c.channels.reset()
	c.localVerdict.Store(localVerdictUnknown)
	c.localVerdictAtMs.Store(0)
	c.localVerdictTTLMs.Store(0)
	c.lastLocalProbeAtMs.Store(0)
	c.localFailCount.Store(0)
	c.identityFailureStreak.Store(0)
	c.quotaSpent.Store(false)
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
	if !manual {
		c.channels.restore(keepPref, keepPrefConfig, keepChannels)
		c.localVerdict.Store(keepVerdict)
		c.localVerdictAtMs.Store(keepVerdictAt)
		c.localVerdictTTLMs.Store(keepVerdictTTL)
		c.lastLocalProbeAtMs.Store(keepLastProbe)
		c.localFailCount.Store(keepFailCount)
		c.effSignMode.Store(keepEff)
		c.schedulePersistIdentityState()
	}
	c.resetter.gen++
	if manual && c.logger != nil {
		c.logger.Printf("anonymous identity manually reset by user; new unified identity registered")
	}
	return nil
}
