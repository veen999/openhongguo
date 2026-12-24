package sdk

import (
	"context"
	"errors"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// 播放备用身份救援（2026-12-23 探针实证）：服务端编码梯队按
// 身份+集确定性分桶。盒主身份对《吾儿勤勉，为父先行五境》
// 45 集 PLAYER 五档全 bytevc2、复测恒定，其余通道当时全空；
// 5 台新身份同集 PLAYER 全 bytevc1。device_level=1 不保证
// bytevc1，换通道也救不了——同一身份对该集的编码桶已定。
// 旧收口把 ErrNoPlayableStream 当明确错误同身份重试一遍再
// unidbg 同身份重签，编码桶不变，必然仍失败（盒上 44/45 集
// MD5 3ce7bcfe 整链操作失败）。
//
// 对策与弹幕专用身份同构：主身份整链确认全 ByteVC2 或空发放时，用
// 一台持久化的播放备用身份取址（先 PLAYER——新身份实测五档
// bytevc1 且发放最稳；PLAYER 空发放时备用身份整链一遍）。
// 备用身份对该集也全 bvc2 时换一台新候选（至多
// playbackAltMaxTries 台，独立小时账本），命中可播即持久化
// 长期复用。主身份不轮换、不重置，目录/弹幕/健康表不动；
// 投机取址（预加载）不触发注册救援，用户真正播放时前台救。
const (
	playbackAltMaxTries      = 3
	playbackAltHourlyCap     = 6
	playbackAltRescueTimeout = 45 * time.Second
)

// resolveViaPlaybackAlt 在主身份全 ByteVC2 或整链空发放时用
// 备用身份取址。成功返回可播模型；备用路径也拿不到返回主链
// 原始错误 cause（救援失败不掩盖主链结论）。
func (c *Client) resolveViaPlaybackAlt(ctx context.Context, episodeID string, opts PlaybackOptions, cause error) (*model.Playback, error) {
	if cause == nil {
		cause = ErrAnonymousLimited
	}
	main, err := c.playbackIdentity(ctx)
	if err != nil {
		return nil, cause
	}
	ensureIdentityState(main, c.clock())
	mainKey := identityKey(main)
	rescueCtx, cancel := context.WithTimeout(ctx, playbackAltRescueTimeout)
	defer cancel()

	tryAlt := func(alt *DeviceProfile) (*model.Playback, error) {
		altCtx := withProbeNoPoison(withProbeProfile(rescueCtx, cloneDeviceProfile(alt)))
		pb, err := c.resolvePlaybackViaPlayer(altCtx, episodeID)
		if pb != nil && pb.HasPlayableStream() {
			return pb, err
		}
		if errors.Is(err, ErrDeviceRejected) {
			return nil, err
		}
		// PLAYER 空发放/全 bvc2：备用身份整链一遍（隔离副本，
		// 不记主身份健康表/首选）。
		pb, err, _ = c.resolvePlaybackChainOutcome(altCtx, episodeID, SigningModeLocal, opts)
		if pb != nil && pb.HasPlayableStream() {
			return pb, err
		}
		// 备用身份也落入全 ByteVC2 桶时，dl=4 同样能翻桶
		// （编码开关与身份无关，探针实证 dl=4 翻 bytevc1）：
		// 换新候选注册前先在现备用身份上试一发，省注册预算。
		if pb, err := c.resolvePlaybackViaPlayerLevel(altCtx, episodeID, 4); pb != nil && pb.HasPlayableStream() {
			return pb, err
		}
		return nil, err
	}

	if alt := main.State.PlaybackAltProfile; guestReady(alt) {
		if pb, err := tryAlt(alt); pb != nil {
			if c.logger != nil {
				c.logger.Printf("playback alt identity rescued episode (persisted alt)")
			}
			return pb, err
		}
	}
	// 全 ByteVC2 是身份+集确定性分桶，多换几台候选才有机会
	// 落进 bytevc1 桶；空发放多为出口/相位问题，持久化备用
	// 身份已试过时只再注册一台新候选，避免下载批量逐集烧
	// 注册预算（小时账本仍封顶）。
	maxNewTries := 1
	if errors.Is(cause, ErrNoPlayableStream) {
		maxNewTries = playbackAltMaxTries
	}
	for try := 0; try < maxNewTries; try++ {
		if rescueCtx.Err() != nil || !c.reservePlaybackAltRegistration(ctx, mainKey) {
			break
		}
		alt, err := c.registerDanmakuCandidate(rescueCtx, main)
		if err != nil {
			break
		}
		pb, err := tryAlt(alt)
		if pb != nil {
			alt.State = nil
			c.mergePlaybackAltProfile(ctx, mainKey, alt)
			if c.logger != nil {
				c.logger.Printf("playback alt identity rescued episode (new alt try=%d)", try+1)
			}
			return pb, err
		}
		if errors.Is(err, ErrDeviceRejected) {
			break
		}
	}
	return nil, cause
}

// reservePlaybackAltRegistration 为一台备用候选预记独立预算
// （口径同 reserveDanmakuRegistration，不占主身份账本）。
func (c *Client) reservePlaybackAltRegistration(ctx context.Context, mainKey string) bool {
	c.guestMu.Lock()
	defer c.guestMu.Unlock()
	p, err := c.profileStore.Load(ctx)
	if err != nil || !guestReady(p) || identityKey(p) != mainKey {
		return false
	}
	now := c.clock()
	ensureIdentityState(p, now)
	cutoff := now.Add(-registrationWindow).UnixMilli()
	kept := p.State.PlaybackAltRegistrationAttempts[:0]
	for _, at := range p.State.PlaybackAltRegistrationAttempts {
		if at > cutoff {
			kept = append(kept, at)
		}
	}
	p.State.PlaybackAltRegistrationAttempts = kept
	if len(kept) >= playbackAltHourlyCap {
		return false
	}
	p.State.PlaybackAltRegistrationAttempts = append(kept, now.UnixMilli())
	return c.profileStore.Save(ctx, p) == nil
}

// mergePlaybackAltProfile 只合并备用身份字段落盘，主身份已变
// 则放弃（口径同 mergeDanmakuFields）。
func (c *Client) mergePlaybackAltProfile(ctx context.Context, mainKey string, alt *DeviceProfile) bool {
	c.guestMu.Lock()
	defer c.guestMu.Unlock()
	p, err := c.profileStore.Load(ctx)
	if err != nil || !guestReady(p) || identityKey(p) != mainKey {
		return false
	}
	ensureIdentityState(p, c.clock())
	p.State.PlaybackAltProfile = cloneDeviceProfile(alt)
	return c.profileStore.Save(ctx, p) == nil
}
