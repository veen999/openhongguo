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
// 对策：弹幕流专用身份优选。首窗相对低产时注册备选身份逐台
// 试同一窗，命中相对高产即持久化为弹幕专用身份长期复用；搜索
// 上限 12 台，走弹幕独立注册预算（12 台/小时，不占主身份
// 3 台/小时——旧口径候选与主身份共账，盒上主身份注册/轮换后
// 只能试 0–3 台，顶档约四分之一概率下过半搜索落空，再被
// 24 小时冷却锁死整天，弹幕只剩单行两三条）。未命中顶档只
// 冷却 1 小时，预算恢复即在后续集首窗继续搜；已选专用身份
// 首窗仍低产时同样可重搜替换（保留旧身份作基线，搜不到更好
// 的不丢）。播放与目录主身份不受影响，不轮换、不重置。相对
// 阈值的实测依据与口径见 danmaku_yield.go。
const (
	danmakuLowYieldReported   = 30
	danmakuLowYieldItems      = 2
	danmakuHighYieldItems     = 6
	danmakuSearchMaxTries     = 12
	danmakuCandidateHourlyCap = 12
	danmakuSearchCooldown     = time.Hour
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

// commentWindow 是 CommentList 的取窗入口：已有弹幕专用身份用它
// 取窗，但首窗相对低产且搜索冷却已过时要复核（专用身份可能已
// 不如轮换/重置后的主身份，或当初只是边际胜出被锁死）；无专用
// 身份时主身份首窗相对低产即做一次优选搜索。返回最优一窗。
func (c *Client) commentWindow(ctx context.Context, main *DeviceProfile, episodeID, seriesID string, opts CommentOptions) (*protocol.CommentListResult, error) {
	ensureIdentityState(main, c.clock())
	first := opts.StartOffsetMs == 0 && opts.Cursor == ""
	if dp := main.State.DanmakuProfile; guestReady(dp) {
		res, err := c.fetchCommentWindow(ctx, dp, episodeID, seriesID, opts)
		if err != nil || !first || !danmakuLowYield(res.ReportedCount, len(res.Items), opts.DurationMs) {
			return res, err
		}
		now := c.clock()
		if danmakuSearchCoolingDown(main.State.DanmakuSearchAt, now) {
			return res, nil
		}
		// 专用身份首窗仍低产（中档也算）：保留它作基线重搜，
		// 候选更好才替换，搜不到不丢已有身份。旧口径专用身份
		// 略高于主身份就推后复核，中档身份被长期锁死。
		return c.searchDanmakuIdentity(ctx, main, episodeID, seriesID, opts, res)
	}
	res, err := c.fetchCommentWindow(ctx, main, episodeID, seriesID, opts)
	if err != nil || !first {
		return res, err
	}
	if !danmakuLowYield(res.ReportedCount, len(res.Items), opts.DurationMs) {
		return res, nil
	}
	return c.searchDanmakuIdentity(ctx, main, episodeID, seriesID, opts, res)
}

// searchDanmakuIdentity 注册备选身份逐台试首窗，命中高产即持久化
// 为弹幕专用身份并返回其首窗；全低产则保留下发最多的一台（仍优
// 于主身份时）并记搜索时刻进冷却。注册失败不影响已拿到的低产窗。
//
// 并发/持久化口径（旧实现整份 Save 手里这份可能已过期的 main
// 快照，会覆盖并发轮换/重置/运行状态，且候选注册不计预算、
// 一次搜索可绕过小时上限连注册 6 台）：
//   - 每次落盘都在 guestMu 下重新 Load，只合并弹幕字段
//     （DanmakuProfile/DanmakuSearchAt），主身份已变即放弃合并；
//   - 每台候选注册前先在 guestMu 下按自动注册预算记账
//     （小时上限 + 失败退避），预算不足即停搜、不注册。
func (c *Client) searchDanmakuIdentity(ctx context.Context, main *DeviceProfile, episodeID, seriesID string, opts CommentOptions, best *protocol.CommentListResult) (*protocol.CommentListResult, error) {
	c.danmakuMu.Lock()
	defer c.danmakuMu.Unlock()
	mainKey := identityKey(main)
	// 等锁期间另一路可能已选好，或主身份已被轮换/重置：以
	// guestMu 下重载的最新档案为准，不用手里的旧快照判断。
	fresh, ok := c.reloadMainProfile(ctx, mainKey)
	if !ok {
		return best, nil
	}
	ensureIdentityState(fresh, c.clock())
	if dp := fresh.State.DanmakuProfile; guestReady(dp) &&
		identityKey(dp) != identityKey(main.State.DanmakuProfile) {
		// 等锁期间另一路刚选出新专用身份：先验它的首窗，
		// 不低产就直接用，不重复烧候选；仍低产则以它为
		// 基线继续搜（下方循环，better 才替换）。
		if res, err := c.fetchCommentWindow(ctx, cloneDeviceProfile(dp), episodeID, seriesID, opts); err == nil {
			if !danmakuLowYield(res.ReportedCount, len(res.Items), opts.DurationMs) {
				return res, nil
			}
			if len(res.Items) > len(best.Items) {
				best = res
			}
		}
	}
	now := c.clock()
	if fresh.State.DanmakuSearchAt > 0 && now.UnixMilli()-fresh.State.DanmakuSearchAt < int64(danmakuSearchCooldown/time.Millisecond) {
		return best, nil
	}
	searchAt := now.UnixMilli()
	// 基线是进搜索时已知最优窗（主身份或被复核清掉的旧专用
	// 身份）的首窗条数：停搜与持久化都相对它判定（见
	// danmaku_yield.go），不再用绝对条数误判高产。
	baseline := len(best.Items)
	var bestProfile *DeviceProfile
	for try := 0; try < danmakuSearchMaxTries; try++ {
		if !c.reserveDanmakuRegistration(ctx, mainKey) {
			// 自动注册预算/退避不允许：停搜，用已拿到的最优窗。
			// 此时不记搜索冷却——预算一小时内就恢复，不该被
			// 长冷却误伤。
			break
		}
		if try == 0 {
			// 第一台候选预算已记账后把搜索时刻合并落盘（只动
			// 弹幕字段）：进程中途退出也不会重启后立刻重搜。
			if !c.mergeDanmakuFields(ctx, mainKey, nil, searchAt) {
				return best, nil
			}
		}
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
		if danmakuCandidateGoodEnough(len(res.Items), baseline, res.ReportedCount, opts.DurationMs) {
			break
		}
	}
	if bestProfile != nil && danmakuPersistWorthwhile(len(best.Items), baseline) {
		bestProfile.State = nil
		if c.mergeDanmakuFields(ctx, mainKey, bestProfile, searchAt) && c.logger != nil {
			c.logger.Printf("danmaku identity selected items=%d reported=%d", len(best.Items), best.ReportedCount)
		}
	}
	return best, nil
}

// reloadMainProfile 在 guestMu 下重载档案并核对仍是 mainKey 这台
// 主身份；已换身份/档案不可用返回 ok=false。
func (c *Client) reloadMainProfile(ctx context.Context, mainKey string) (*DeviceProfile, bool) {
	c.guestMu.Lock()
	defer c.guestMu.Unlock()
	p, err := c.profileStore.Load(ctx)
	if err != nil || !guestReady(p) || identityKey(p) != mainKey {
		return nil, false
	}
	return p, true
}

// mergeDanmakuFields 在 guestMu 下重载档案，只合并弹幕字段后
// 落盘：主身份已变（轮换/重置）则放弃，绝不整份覆盖最新档案。
// profile 为 nil 时只合并搜索时刻。返回是否已合并。
func (c *Client) mergeDanmakuFields(ctx context.Context, mainKey string, profile *DeviceProfile, searchAt int64) bool {
	c.guestMu.Lock()
	defer c.guestMu.Unlock()
	p, err := c.profileStore.Load(ctx)
	if err != nil || !guestReady(p) || identityKey(p) != mainKey {
		return false
	}
	ensureIdentityState(p, c.clock())
	if profile != nil {
		p.State.DanmakuProfile = cloneDeviceProfile(profile)
	}
	if searchAt > 0 {
		p.State.DanmakuSearchAt = searchAt
	}
	return c.profileStore.Save(ctx, p) == nil
}

// reserveDanmakuRegistration 为一台弹幕候选注册预记独立预算：
// guestMu 下重载、核对主身份，按弹幕候选自己的小时上限
// （danmakuCandidateHourlyCap）判断，允许才把本次尝试记进
// DanmakuRegistrationAttempts 落盘。不占主身份自动注册账本、
// 不受主身份失败退避牵连——候选注册失败不影响主身份，预算
// 耗尽也只是停搜。返回 false 表示不得注册。
func (c *Client) reserveDanmakuRegistration(ctx context.Context, mainKey string) bool {
	c.guestMu.Lock()
	defer c.guestMu.Unlock()
	p, err := c.profileStore.Load(ctx)
	if err != nil || !guestReady(p) || identityKey(p) != mainKey {
		return false
	}
	now := c.clock()
	ensureIdentityState(p, now)
	cutoff := now.Add(-registrationWindow).UnixMilli()
	kept := p.State.DanmakuRegistrationAttempts[:0]
	for _, at := range p.State.DanmakuRegistrationAttempts {
		if at > cutoff {
			kept = append(kept, at)
		}
	}
	p.State.DanmakuRegistrationAttempts = kept
	if len(kept) >= danmakuCandidateHourlyCap {
		return false
	}
	p.State.DanmakuRegistrationAttempts = append(kept, now.UnixMilli())
	return c.profileStore.Save(ctx, p) == nil
}

// registerDanmakuCandidate 注册一台备选匿名身份（与主身份同形状），
// 本身不落盘；预算由调用方在注册前 reserveDanmakuRegistration
// 预记，是否持久化为弹幕专用身份由调用方合并决定。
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
