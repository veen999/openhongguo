package sdk

import (
	"context"
	"errors"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// 播放与目录共用同一台持久化匿名身份，不再有内存播放身份。
// 旧实现每次冷启动注册一台新播放身份、再用多通道齐射打它，
// 是身份短命的主要自伤来源（见 identity-research.md）。现在
// 首次注册/用户手动重置走统一富注册，之后跨冷启动复用同一组
// device_id/install_id/cdid/cookie/token；升级前的旧目录身份
// 原地复用，不自动重注册。

// playbackDevice 是新统一身份的默认设备画像：与稀疏播放签名
// 的 medusa 设备指纹、查询模板和 UA 一致，使注册、目录查询与
// 播放呈现尽量同源。
func playbackDevice() model.Device {
	return model.Device{
		Brand:      "Redmi",
		Model:      "25053RT47C",
		OSVersion:  "16",
		OSAPI:      36,
		Build:      "BP2A.250605.031.A3",
		Resolution: "1280*2772",
		DPI:        520,
		Channel:    "update_64",
	}
}

// unifiedRegisterOrigin 是统一身份的注册主机：生产用当前客户
// 端代际的 log5-applog-lf；调用方显式配置 RegisterOrigin 时
// 尊重其配置（测试与自部署）。
func (c *Client) unifiedRegisterOrigin() string {
	if c.registerOrigin != defaultRegisterOrigin {
		return c.registerOrigin
	}
	return "https://" + protocol.RegisterHostLF
}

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
