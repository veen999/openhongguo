package sdk

import (
	"context"
	"fmt"
	"sync"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/internal/protocol/sign"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// DanmakuOptions 选择一页弹幕。
//
// Cursor 是上一页给出的令牌。Cursor 为空时，从 StartMs（这一集的播放位置，
// 单位毫秒）读起，0 即开头；播放器拖动进度条后，用新的位置重新读。
// 服务端从包含这个位置的那一段开始返回，所以第一页可能带着这个位置之前
// 一点的弹幕。Cursor 和 StartMs 只能给一个。
//
// PageSize 是一页最多几条，0 取官方播放器的 90；服务端每页给出的条数有上限，
// 再大也不会更多。
type DanmakuOptions struct {
	Cursor   string
	StartMs  int64
	PageSize int
}

// ListDanmaku 加载一集的弹幕，一次一页。seriesID 是短剧 id，episodeID 是
// 这一集的 id（Episode.ID）。
//
// 弹幕按播放时间分页：一页是服务端划出的一段，条目按出现时间排序。
// 一段里没有弹幕时，这一页是空的，但 HasMore 仍为真，所以要一直翻到
// HasMore 为假。不带 Cursor 的调用要知道这一集的时长，以便翻到片尾为止：
// 客户端第一次读某部短剧时读一次它的详情，之后记住各集的时长。
//
// 服务端只下发精选的一部分弹幕，而且每台设备拿到的不一样：2026-11-11 实测，
// 一集统计有 8093 条（DanmakuPage.Total），不同的匿名设备翻完全部页取到
// 35 到 297 条。
//
// 请求就是官方播放器读取弹幕的评论列表调用。弹幕不带发送者的身份。
func (c *Client) ListDanmaku(ctx context.Context, seriesID, episodeID string, opts DanmakuOptions) (*model.DanmakuPage, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.DanmakuPage, error) {
		if !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID")
		}
		if !validID(episodeID) {
			return nil, fmt.Errorf("invalid episode ID")
		}
		// StartMs breaks Go's initialism style on purpose: the bindings name
		// the option after it, and startMs matches the page's startMs and the
		// item's offsetMs there.
		if opts.StartMs < 0 {
			return nil, fmt.Errorf("%w: StartMs is negative", ErrInvalidOptions)
		}
		if opts.Cursor != "" && opts.StartMs != 0 {
			return nil, fmt.Errorf("%w: pass Cursor or StartMs, not both", ErrInvalidOptions)
		}
		cur, err := protocol.DecodeDanmakuCursor(opts.Cursor)
		if err != nil {
			return nil, err
		}
		if opts.Cursor != "" && cur.EpisodeID != episodeID {
			return nil, fmt.Errorf("the cursor belongs to another episode")
		}
		if opts.Cursor == "" {
			if cur.Duration, err = c.episodeDuration(ctx, seriesID, episodeID); err != nil {
				return nil, err
			}
			cur.Start = opts.StartMs
			if cur.Start >= cur.Duration {
				// Past the end: nothing plays from here.
				return &model.DanmakuPage{Items: []model.Danmaku{}, StartMS: cur.Start}, nil
			}
		}
		body, err := protocol.DanmakuBody(seriesID, episodeID, cur.Start, cur.Duration, opts.PageSize, cur.Next)
		if err != nil {
			return nil, err
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		// 与 CommentList 同一弹幕身份口径（danmaku_yield.go）：
		// 已有专用身份用它取窗；无专用身份且首窗相对低产时跑
		// 优选搜索，选出专用身份后用它重取首窗。此前 ListDanmaku
		// 恒用主身份，专用身份选出来也不生效。
		fetch := func(profile *DeviceProfile) (*protocol.DanmakuResult, error) {
			path := fmt.Sprintf(protocol.PathDanmaku, episodeID)
			ticket := c.clock().UnixMilli()
			rawQuery, headers := sign.SignPOST(path, protocol.DeviceQueryPairs(c.identity(profile)), ticket, profile.DeviceID, protocol.VersionName, body, nil)
			raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+path+"?"+rawQuery, anonymousHeaders(c, profile, ticket, headers), body)
			if err != nil {
				return nil, err
			}
			return protocol.ParseDanmaku(raw)
		}
		ensureIdentityState(p, c.clock())
		profile := p
		if dp := p.State.DanmakuProfile; guestReady(dp) {
			profile = dp
		}
		res, err := fetch(profile)
		if err != nil {
			return nil, err
		}
		if opts.Cursor == "" && cur.Start == 0 &&
			danmakuLowYield(int(res.Total), len(res.Items), cur.Duration) &&
			!danmakuSearchCoolingDown(p.State.DanmakuSearchAt, c.clock()) {
			// 搜索只比首窗条数与报量：用本窗条数合成基线窗，
			// 候选窗由 searchDanmakuIdentity 用 CommentList
			// 形状试取（同一 comment_type 20 流）。
			baseline := &protocol.CommentListResult{
				Items:         make([]model.CommentItem, len(res.Items)),
				ReportedCount: int(res.Total),
			}
			if _, err := c.searchDanmakuIdentity(ctx, p, episodeID, seriesID,
				CommentOptions{DurationMs: cur.Duration}, baseline); err == nil {
				if fresh, ok := c.reloadMainProfile(ctx, identityKey(p)); ok {
					ensureIdentityState(fresh, c.clock())
					if dp := fresh.State.DanmakuProfile; guestReady(dp) {
						if better, err := fetch(cloneDeviceProfile(dp)); err == nil {
							res = better
						}
					}
				}
			}
		}
		page := &model.DanmakuPage{Items: res.Items, StartMS: res.Start, EndMS: res.End, Total: res.Total}
		if page.StartMS == 0 && page.EndMS == 0 {
			page.StartMS = cur.Start
		}
		// A next window that does not move forward, or starts past the end,
		// would page forever.
		if res.HasMore && res.Next > cur.Start && res.Next < cur.Duration {
			page.HasMore = true
			next := protocol.DanmakuCursor{EpisodeID: episodeID, Duration: cur.Duration, Start: res.Next, Next: res.Cursor}
			if page.Cursor, err = protocol.EncodeDanmakuCursor(next); err != nil {
				return nil, err
			}
		}
		return page, nil
	})
}

// episodeDuration 返回一集的时长（毫秒），多留一秒，免得漏掉片尾的弹幕。
// 详情走 seriesDetailOrMulti：video_detail 被 110001 拒绝的身份
// 同身份换 multi 路由拿选集时长，弹幕不因详情端点被拒整页失败。
// 详情没给时长时，返回 protocol.DanmakuFallbackDuration。
func (c *Client) episodeDuration(ctx context.Context, seriesID, episodeID string) (int64, error) {
	if d, ok := c.durations.get(episodeID); ok {
		return d, nil
	}
	_, episodes, err := c.seriesDetailOrMulti(ctx, seriesID)
	if err != nil {
		return 0, err
	}
	c.durations.put(episodes)
	for _, e := range episodes {
		if e.ID != episodeID {
			continue
		}
		if d, ok := c.durations.get(episodeID); ok {
			return d, nil
		}
		return protocol.DanmakuFallbackDuration, nil
	}
	return 0, fmt.Errorf("episode %s is not in series %s", episodeID, seriesID)
}

// maxDurations bounds durationCache; past it the cache starts over.
const maxDurations = 4096

// durationCache 记住各集的时长（毫秒），拖动进度后重新读弹幕时不必再读详情。
// 时长不会变，所以不设过期。零值可以直接使用。
type durationCache struct {
	mu sync.Mutex
	ms map[string]int64
}

func (d *durationCache) get(episodeID string) (int64, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	v, ok := d.ms[episodeID]
	return v, ok
}

// put 记住 episodes 里给出了时长的各集。
func (d *durationCache) put(episodes []model.Episode) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.ms == nil || len(d.ms)+len(episodes) > maxDurations {
		d.ms = make(map[string]int64, len(episodes))
	}
	for _, e := range episodes {
		if e.ID != "" && e.Duration > 0 {
			d.ms[e.ID] = e.Duration.Milliseconds() + 1000
		}
	}
}
