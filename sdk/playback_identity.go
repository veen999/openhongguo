package sdk

import (
	"context"
	"errors"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
)

// 播放与目录共用同一台持久化匿名身份，不再有内存播放身份。
// 旧实现每次冷启动注册一台新播放身份、再用多通道齐射打它，
// 是身份短命的主要自伤来源（见 identity-research.md）。现在
// 首次注册/用户手动重置走 TV 注册形状，之后跨冷启动复用同一组
// device_id/install_id/cdid/cookie/token；升级前的旧目录身份
// 原地复用，不自动重注册。

// multiOrigin is the base origin for the multi playback channels: the
// B host in production; a custom API origin (tests, deployments) wins
// when one is configured.
func (c *Client) multiOrigin() string {
	if c.apiOrigin != defaultAPIOrigin {
		return c.apiOrigin
	}
	return "https://" + protocol.APIHostB
}

// playbackIdentity 返回统一持久化身份，与目录身份是同一台。
// 只有首次无身份或用户手动重置未完成时才会注册。
func (c *Client) playbackIdentity(ctx context.Context) (*DeviceProfile, error) {
	return c.ensureGuest(ctx)
}

// playbackIdentityAge 返回统一身份的存活时长；没有可用身份时
// 返回 -1。平台对新身份有试用期（整片空返、随存活时长逐通道
// 解封），复核本地可用性时要按年龄判断全灭结论可不可信。旧
// 身份用档案创建时间，新身份用注册时刻。
func (c *Client) playbackIdentityAge() time.Duration {
	if c.profileStore == nil {
		return -1
	}
	c.guestMu.Lock()
	defer c.guestMu.Unlock()
	p, err := c.profileStore.Load(context.Background())
	if err != nil || !guestReady(p) {
		if err != nil && !errors.Is(err, ErrProfileNotFound) {
			return -1
		}
		return -1
	}
	ensureIdentityState(p, c.clock())
	if p.State.RegisteredAt > 0 {
		return c.clock().Sub(time.UnixMilli(p.State.RegisteredAt))
	}
	if !p.CreatedAt.IsZero() {
		return c.clock().Sub(p.CreatedAt)
	}
	return -1
}
