package sdk

import (
	"context"
	"fmt"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/internal/protocol/sign"
)

// 弹幕采样档位（2026-12-16 探针，18 台新身份 × 2 集）：服务端按
// 身份确定性分桶，同一集同一呈现下多数身份整集只下发 1 条，约
// 四成身份下发上报量的两到三成（62 条报量下发 17–18 条、217 条
// 下发 24–48 条），跨集一致、复测稳定。呈现变体（klink_egdi、
// x-tt-dt 真/空、cookie 有无、comment-source 头、窗内 cursor 翻页、
// count 90/200）条数逐一相同，不是呈现问题。主身份恰落低产桶时
// 整部剧弹幕近乎为零（用户 2026-12-16 实报「偶尔一集才出现一
// 个，之前一集好几十个」——此前身份在高产桶）。
//
// 对策：弹幕流专用身份优选。首窗低产（报量 ≥30 且下发 ≤2）时
// 注册备选身份逐台试同一窗，命中高产（下发 ≥6）即持久化为弹幕
// 专用身份长期复用；搜索上限 6 台，失败 24 小时冷却。播放与目录
// 主身份不受影响，不轮换、不重置。
const (
	danmakuLowYieldReported = 30
	danmakuLowYieldItems    = 2
	danmakuHighYieldItems   = 6
	danmakuSearchMaxTries   = 6
	danmakuSearchCooldown   = 24 * time.Hour
)

// fetchCommentWindow 用 p 这台身份拉一个弹幕时间窗。
func (c *Client) fetchCommentWindow(ctx context.Context, p *DeviceProfile, episodeID, seriesID string, opts CommentOptions) (*protocol.CommentListResult, error) {
	body, err := protocol.CommentListBody(episodeID, seriesID, opts.StartOffsetMs, opts.DurationMs, opts.Cursor)
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf(protocol.PathCommentList, episodeID)
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignPOST(path, protocol.DeviceQueryPairs(c.identity(p)), ticket, p.DeviceID, protocol.VersionName, body, nil)
	raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+path+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), body)
	if err != nil {
		return nil, err
	}
	return protocol.ParseCommentList(raw, opts.StartOffsetMs)
}

// commentWindow 是 CommentList 的取窗入口：已有弹幕专用身份直接用
// 它；首窗低产且不在搜索冷却内时做一次优选搜索，返回最优一窗。
func (c *Client) commentWindow(ctx context.Context, main *DeviceProfile, episodeID, seriesID string, opts CommentOptions) (*protocol.CommentListResult, error) {
	ensureIdentityState(main, c.clock())
	if dp := main.State.DanmakuProfile; guestReady(dp) {
		return c.fetchCommentWindow(ctx, dp, episodeID, seriesID, opts)
	}
	res, err := c.fetchCommentWindow(ctx, main, episodeID, seriesID, opts)
	if err != nil || opts.StartOffsetMs != 0 || opts.Cursor != "" {
		return res, err
	}
	if res.ReportedCount < danmakuLowYieldReported || len(res.Items) > danmakuLowYieldItems {
		return res, nil
	}
	return c.searchDanmakuIdentity(ctx, main, episodeID, seriesID, opts, res)
}

// searchDanmakuIdentity 注册备选身份逐台试首窗，命中高产即持久化
// 为弹幕专用身份并返回其首窗；全低产则保留下发最多的一台（仍优
// 于主身份时）并记搜索时刻进冷却。注册失败不影响已拿到的低产窗。
func (c *Client) searchDanmakuIdentity(ctx context.Context, main *DeviceProfile, episodeID, seriesID string, opts CommentOptions, best *protocol.CommentListResult) (*protocol.CommentListResult, error) {
	c.danmakuMu.Lock()
	defer c.danmakuMu.Unlock()
	// 等锁期间另一路可能已选好。
	if dp := main.State.DanmakuProfile; guestReady(dp) {
		if res, err := c.fetchCommentWindow(ctx, dp, episodeID, seriesID, opts); err == nil {
			return res, nil
		}
		return best, nil
	}
	now := c.clock()
	if main.State.DanmakuSearchAt > 0 && now.UnixMilli()-main.State.DanmakuSearchAt < int64(danmakuSearchCooldown/time.Millisecond) {
		return best, nil
	}
	main.State.DanmakuSearchAt = now.UnixMilli()
	var bestProfile *DeviceProfile
	for try := 0; try < danmakuSearchMaxTries; try++ {
		alt, err := c.registerDanmakuCandidate(ctx, main)
		if err != nil {
			break
		}
		res, err := c.fetchCommentWindow(ctx, alt, episodeID, seriesID, opts)
		if err != nil {
			continue
		}
		if len(res.Items) > len(best.Items) {
			best, bestProfile = res, alt
		}
		if len(res.Items) >= danmakuHighYieldItems {
			break
		}
	}
	if bestProfile != nil {
		bestProfile.State = nil
		main.State.DanmakuProfile = bestProfile
		if c.logger != nil {
			c.logger.Printf("danmaku identity selected items=%d reported=%d", len(best.Items), best.ReportedCount)
		}
	}
	_ = c.profileStore.Save(ctx, main)
	return best, nil
}

// registerDanmakuCandidate 注册一台备选匿名身份（与主身份同形状），
// 不落盘、不记主身份预算；由调用方决定是否持久化为弹幕专用身份。
func (c *Client) registerDanmakuCandidate(ctx context.Context, main *DeviceProfile) (*DeviceProfile, error) {
	now := c.clock()
	alt, err := NewAnonymousDeviceProfile(nil, c.clock)
	if err != nil {
		return nil, err
	}
	dev := c.newIdentityDevice()
	alt.Device = &dev
	ensureIdentityState(alt, now)
	// 与主身份共享 apk_first_install_time（同一安装），OAID 独立。
	if main.State != nil && main.State.ApkFirstInstallTime > 0 {
		alt.State.ApkFirstInstallTime = main.State.ApkFirstInstallTime
	}
	alt.State.OAIDQueryTimes++
	registered, cookies, err := c.performRegistration(ctx, alt, now, randomUUID())
	if err != nil {
		return nil, err
	}
	alt.DeviceID = registered.DeviceID
	alt.InstallID = registered.InstallID
	alt.DeviceToken = registered.DeviceToken
	if registered.KlinkEgdi != "" {
		alt.KlinkEgdi = registered.KlinkEgdi
	}
	applyGuestCookies(alt, cookies)
	if !guestReady(alt) {
		return nil, fmt.Errorf("danmaku candidate registration incomplete")
	}
	return alt, nil
}
