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

// probeChannelOrder 给出顺序探测的至多两条关键通道：持久化的
// 首选通道优先，再补一条历史主通道作对照。绝不并发齐射——
// 并发多通道探测本身会把新身份打空（identity-research.md）。
func (c *Client) probeChannelOrder() []string {
	order := make([]string, 0, 2)
	add := func(name string) {
		if name == "" || len(order) >= 2 {
			return
		}
		for _, existing := range order {
			if existing == name {
				return
			}
		}
		order = append(order, name)
	}
	if pref := c.channels.preferredChannel(); pref == channelVideoModelV5 || pref == channelTabMulti {
		add(pref)
	}
	add(channelVideoModelV5)
	add(channelTabMulti)
	return order
}

// probeOneChannel 在统一身份上顺序单发一条关键通道。
func (c *Client) probeOneChannel(ctx context.Context, p *DeviceProfile, name, episodeID string) bool {
	pb, _ := c.probeOneChannelPlayback(ctx, p, name, episodeID)
	return pb != nil
}

func (c *Client) probeOneChannelPlayback(ctx context.Context, p *DeviceProfile, name, episodeID string) (*model.Playback, error) {
	var pb *model.Playback
	var err error
	switch name {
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
	default:
		return nil, nil
	}
	c.noteChannelOutcome(ctx, name, pb, err)
	return pb, err
}

// ProbePlaybackChannels 顺序探测至多两条关键本地通道。应用冷
// 启动不再调用它：通道健康与本地判定已随身份持久化，新鲜判定
// 直接复用、零网络请求；判定过期时才顺序单发首选通道与一条
// 对照通道，任一发放即停。探测不换身份、不触发注册。
func (c *Client) ProbePlaybackChannels(ctx context.Context) map[string]bool {
	// 先确保身份与持久化健康状态已装入（已有身份零注册）。
	p, err := c.playbackIdentity(ctx)
	if err != nil {
		return map[string]bool{}
	}
	if verdict, fresh := c.localVerdictFresh(); fresh {
		results := make(map[string]bool, 2)
		for _, name := range c.probeChannelOrder() {
			results[name] = verdict == localVerdictAlive && !c.channels.isDown(name, c.clock())
		}
		return results
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	results := make(map[string]bool, 2)
	for _, name := range c.probeChannelOrder() {
		alive := c.probeOneChannel(ctx, p, name, probeEpisodeID)
		results[name] = alive
		if alive {
			c.recordLocalVerdict(true)
			return results
		}
	}
	if !inLocalConfirm(ctx) {
		c.confirmLocalOrFlipAsync()
	}
	return results
}
