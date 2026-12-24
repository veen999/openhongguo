package sdk

import (
	"context"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// probeEpisodeID 是健康探测专用的探针集，只用来问「通道现在发不发放」，
// 取到的模型直接丢弃。用长期在架的热门剧集，避免探针集下架让全部通道
// 被误判为不发放（真取址时各通道仍会按健康计划与全 down 重探兜底）。
const probeEpisodeID = "7699003626647194649"

// probeChannelOrder 给出顺序探测的关键通道，与真实本地取址
// 链同序同集：取 resolveChainOrder 的前三条（AB 配置播放路径
// 置前、注册形状序、健康首选置前都与真实链一致）。目录形状
// 身份头部是 docV5 → player → playerV1，videoModelV5 画像
// 不一致不在头部白打。绝不并发齐射——并发多通道探测本身会把
// 新身份打空。
func (c *Client) probeChannelOrder(registration string) []string {
	c.channels.dropPersonaPreferred(registration)
	pref, prefConfig := c.channels.preferredChannel(c.clock())
	order := resolveChainOrder(registration, pref, prefConfig, c.configPlaybackPath(), false)
	if len(order) > 3 {
		order = order[:3]
	}
	return order
}

// fullProbeChannelOrder 给出完整顺序：与真实取址链完全同序
// （resolveChainOrder 全序），任一发放即停。后台复核/恢复探测
// 与快速检测（ProbeSigningMode）共用：头部全灭不等于本地不
// 可用，平台逐通道开关发放，尾部可能是唯一活通道（2026-12-15
// 实测）；快速检测只探头部会在尾部独活时假阴性，全链顺序
// 单发空返约数秒、预算封顶，不让用户久等。绝不并发齐射。
func (c *Client) fullProbeChannelOrder(registration string) []string {
	c.channels.dropPersonaPreferred(registration)
	pref, prefConfig := c.channels.preferredChannel(c.clock())
	return resolveChainOrder(registration, pref, prefConfig, c.configPlaybackPath(), false)
}

// probeOneChannel 在统一身份上顺序单发一条关键通道。
func (c *Client) probeOneChannel(ctx context.Context, p *DeviceProfile, name, episodeID string) bool {
	pb, _ := c.probeOneChannelPlayback(ctx, p, name, episodeID)
	return pb != nil
}

func (c *Client) probeOneChannelPlayback(ctx context.Context, p *DeviceProfile, name, episodeID string) (*model.Playback, error) {
	ctx = c.withIdentityGeneration(ctx)
	var pb *model.Playback
	var err error
	switch name {
	case channelDocV5:
		pb, err = c.resolvePlaybackViaDocV5(ctx, p, episodeID)
	case channelVideoModelV5:
		pb, err = c.resolvePlaybackViaVideoModelV5(ctx, p, episodeID)
	case channelTabMulti:
		pb, err = c.resolvePlaybackViaTabMulti(ctx, p, episodeID)
	case channelPlayerV1:
		pb, err = c.resolvePlaybackViaPlayerV1(ctx, p, episodeID)
	case channelMultiV2:
		pb, err = c.resolvePlaybackViaMultiPlayerV2(ctx, p, episodeID)
	case channelMulti:
		pb, err = c.resolvePlaybackViaMultiPlayer(ctx, p, episodeID)
	case channelV5:
		pb, err = c.resolvePlaybackViaMobileV5(ctx, p, episodeID)
	case channelPlayer:
		pb, err = c.resolvePlaybackViaPlayer(ctx, episodeID)
	case channelPlayerDL4:
		pb, err = c.resolvePlaybackViaPlayerLevel(ctx, episodeID, 4)
	case channelTab:
		pb, err = c.resolvePlaybackViaTab(ctx, episodeID)
	case channelMobileSparse:
		pb, err = c.resolvePlaybackViaMobileSparse(ctx, p, episodeID)
	case channelLegacyPreload:
		pb, err = c.resolvePlaybackViaLegacyScene(ctx, p, episodeID, "preload")
	case channelLegacyDefault:
		pb, err = c.resolvePlaybackViaLegacyScene(ctx, p, episodeID, "default")
	case channelLegacyDetail:
		pb, err = c.resolvePlaybackViaLegacyScene(ctx, p, episodeID, "detail")
	default:
		return nil, nil
	}
	if pb != nil && !pb.HasPlayableStream() {
		// 全 bvc2 不算通道发放可播流（同 attemptPlaybackChannel）。
		return nil, ErrNoPlayableStream
	}
	c.noteChannelOutcome(ctx, name, pb, err)
	return pb, err
}

// ProbePlaybackChannels 顺序探测关键本地通道。应用冷
// 启动不再调用它：通道健康与本地判定已随身份持久化，新鲜判定
// 直接复用、零网络请求；判定过期时才顺序单发首选通道与一条
// 对照通道，任一发放即停。探测永不换身份（身份复用，轮换
// 只由前台取址连续多轮全空触发）。
func (c *Client) ProbePlaybackChannels(ctx context.Context) map[string]bool {
	// 先确保身份与持久化健康状态已装入（已有身份零注册）。
	p, err := c.playbackIdentity(ctx)
	if err != nil {
		return map[string]bool{}
	}
	gen := c.identityGeneration()
	if verdict, fresh := c.localVerdictFresh(); fresh {
		results := make(map[string]bool, 3)
		for _, name := range c.probeChannelOrder(registrationOf(p)) {
			results[name] = verdict == localVerdictAlive && !c.channels.isDown(name, c.clock())
		}
		return results
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	results := make(map[string]bool, 3)
	for _, name := range c.probeChannelOrder(registrationOf(p)) {
		alive := c.probeOneChannel(ctx, p, name, probeEpisodeID)
		results[name] = alive
		if alive {
			c.recordLocalVerdictGen(true, gen)
			return results
		}
	}
	if !inLocalConfirm(ctx) {
		c.confirmLocalOrFlipAsync()
	}
	return results
}
