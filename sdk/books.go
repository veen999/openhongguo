package sdk

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/internal/protocol/sign"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// Categories 加载书籍分类的标签页：全部、男生、女生和默认标签页。
// 线上服务在这里不返回行（2026-10-24 实测）；列表及其筛选来自 CategoryLanding。
//
// 路径和请求类取自 APK：GetNewCategoryFrontPageRequest 发往
// /reading/bookapi/new_category/front/v:version/。
func (c *Client) Categories(ctx context.Context, categoryID string) (*model.CategoryPage, error) {
	return withIdentityGuard(ctx, c, false, func(ctx context.Context) (*model.CategoryPage, error) {
		if strings.TrimSpace(categoryID) == "" {
			return nil, fmt.Errorf("missing category ID")
		}
		const offset = 0
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		ticket := c.clock().UnixMilli()
		rawQuery, headers := sign.SignGET(protocol.SignedCategoryPairs(c.identity(p), categoryID, offset, 20), ticket, p.DeviceID, protocol.VersionName, nil)
		raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathCategory+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
		if err != nil {
			return nil, err
		}
		return protocol.ParseCategoryFront(raw)
	})
}

// LandingOptions 选择一个分类落地页。
//
// Tab 是 Categories 给出的 tab 值：8（全部，默认）、1（男生）或 0（女生）。
// Filters 把 CategoryPage.Filters 中的筛选组键（book_status、sort_by、
// sub_category、word_type）映射到该组的某个选项值。
// Cursor 是上一页的 NextOffset。
type LandingOptions struct {
	Tab     string
	Filters map[string]string
	Cursor  string
}

// CategoryLanding 加载书籍分类下列表的一页，以及它的筛选面板。
// 这些行是书（小说），不是短剧。
func (c *Client) CategoryLanding(ctx context.Context, categoryID string, opts LandingOptions) (*model.CategoryPage, error) {
	return withIdentityGuard(ctx, c, false, func(ctx context.Context) (*model.CategoryPage, error) {
		if strings.TrimSpace(categoryID) == "" {
			return nil, fmt.Errorf("missing category ID")
		}
		gender := ""
		switch opts.Tab {
		case "", "8":
		case "1", "0":
			// tab 以 query_gender 发送；tab_type 不起作用（实测）。
			gender = opts.Tab
		default:
			return nil, fmt.Errorf("unknown category tab %q; use 8, 1, or 0", opts.Tab)
		}
		for key := range opts.Filters {
			if !slices.ContainsFunc(protocol.LandingFilterParams, func(kv [2]string) bool { return kv[0] == key }) {
				return nil, fmt.Errorf("unknown category filter %q", key)
			}
		}
		offset, err := protocol.SearchOffset(opts.Cursor)
		if err != nil {
			return nil, err
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		ticket := c.clock().UnixMilli()
		rawQuery, headers := sign.SignGET(protocol.SignedCategoryLandingPairs(c.identity(p), categoryID, gender, opts.Filters, offset, 20), ticket, p.DeviceID, protocol.VersionName, nil)
		raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathCategoryLanding+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
		if err != nil {
			return nil, err
		}
		return protocol.ParseCategoryLanding(raw)
	})
}

// RelatedVideo 加载一部小说关联的改编短剧列表（小说→短剧方
// 向）：GET /reading/reader/related_video/v1/，参数只有 book_id。
// 2026-11-25 探针定案：匿名下该端点对有确证改编的小说也恒返回
// 空 data（两台身份 × v1/v2 × 双 host × 附加参数全形态皆空，
// book_id 是唯一正确参数名——novel_book_id 会被 PARAM_INVALID
// 拒绝）；小说自身的详情响应也不带任何改编字段。产品路径走
// RelatedWorks 的 plan 接口（2026-12-07 起）；小说→改编的现行
// 产品路径是 BookAdaptations（recommend_data_plan source=5，
// 2026-12-25 实测有数），本方法保留作端点直读。列表为空是正常结果
// 而非错误。
func (c *Client) RelatedVideo(ctx context.Context, bookID string) ([]model.RelatedVideo, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) ([]model.RelatedVideo, error) {
		if !validID(bookID) {
			return nil, fmt.Errorf("invalid book ID %q", bookID)
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		pairs := append(protocol.DeviceQueryPairs(c.identity(p)), [2]string{"book_id", bookID})
		ticket := c.clock().UnixMilli()
		rawQuery, headers := sign.SignGET(pairs, ticket, p.DeviceID, protocol.VersionName, nil)
		raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathRelatedVideo+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
		if err != nil {
			return nil, err
		}
		return protocol.ParseRelatedVideo(raw)
	})
}

// familySeasonTag 是 plan 相关作品里家族季的角标文案（「第N季」）。
// 服务端用它区分同一部剧的自家季与跨改编（跨改编标「同IP」）。
var familySeasonTagRe = regexp.MustCompile(`^第[0-9一二三四五六七八九十百]+季$`)

// seasonTailRe 匹配标题末尾的季/部尾缀（第X季、第X部，中阿数字皆可）。
var seasonTailRe = regexp.MustCompile(`第[0-9一二三四五六七八九十百千]+[季部]\s*$`)

// stemSepRe 匹配标题末尾的分隔符（空格、-、：等）。
var stemSepRe = regexp.MustCompile(`[\s\-–—:：·.]+$`)

// trailingNumRe 匹配标题末尾的阿拉伯数字。
var trailingNumRe = regexp.MustCompile(`([0-9]+)$`)

// dramaStem 去掉标题末尾的季标记，用于同一部剧多季去重。
// 季标记有三种写法，都剥：(1)「第X季/部」（如第一季、-第二季，
// 尾缀后的分隔符一并去掉，否则「…杂役-第二季」剥完剩「…杂役-」
// 与「…杂役第一季」剥完的「…杂役」对不上）；(2) 末尾的阿拉伯
// 数字与季号一致时（如「我成了大帝2」季号 2），该数字也是季
// 标记；不一致时不动，避免误并不同剧。剥空时回退全标题。
func dramaStem(title string, season int) string {
	s := strings.TrimSpace(title)
	s = seasonTailRe.ReplaceAllString(s, "")
	s = stemSepRe.ReplaceAllString(s, "")
	if season > 0 {
		if m := trailingNumRe.FindStringSubmatch(s); m != nil && m[1] == strconv.Itoa(season) {
			s = stemSepRe.ReplaceAllString(strings.TrimSuffix(s, m[1]), "")
		}
	}
	if s == "" {
		return title
	}
	return s
}

// cellChangeRaw 是 cell/change v74532 的原始 GET（cell_id + plan_id
// 来自 557 子 cell 的 cell_url），供 CellChangeRaw 与 GuessYouLike 共用。
func (c *Client) cellChangeRaw(ctx context.Context, p *DeviceProfile, cellID, planID string) ([]byte, error) {
	pairs := append(protocol.DeviceQueryPairs(c.identity(p)),
		[2]string{"cell_id", cellID},
		[2]string{"plan_id", planID},
	)
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignGET(pairs, ticket, p.DeviceID, protocol.VersionName, nil)
	raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathCellChange+"74532/?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// CellChangeRaw 是猜你喜欢 557 展开的探针 helper：GET
// bookmall/cell/change/v74532/?cell_id=…&plan_id=…（两个 id 来自
// 557 子 cell 的 cell_url），返回原始响应字节。
func (c *Client) CellChangeRaw(ctx context.Context, cellID, planID string) ([]byte, error) {
	return withIdentityGuard(ctx, c, false, func(ctx context.Context) ([]byte, error) {
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		return c.cellChangeRaw(ctx, p, cellID, planID)
	})
}

// guessPlanExtra / guessCellExtra 是官方详情页猜你喜欢的
// extra_params（静态反编译 classes19/20，2026-12-08）：plan 侧
// BaseSeriesDetailFragment.wi()+tk() 在新版详情页放
// with_other_genre+show_double_col；续拉侧 zr3.f0.D 在
// t()=false 分支（普通详情页 scene、enableRecommend2Row 默认关）
// 放 show_double_col+with_other_genre。探针
// probe-guess-official.txt：带上后废土 60 部耗尽、灵葫 20 轮
// 118 部仍 has_more；不带 cell extra 时废土 13 部即
// has_more=false。
const (
	guessPlanExtra = `{"with_other_genre":"1","show_double_col":"1"}`
	guessCellExtra = `{"show_double_col":"1","with_other_genre":"1"}`
)

// planFromRaw 是 plan v74532 的原始 GET（from 参数化），供 PlanFromRaw
// 与 GuessYouLike 共用。extraParams 非空时补官方 wi() 的
// session_uuid 与 extra_params。
func (c *Client) planFromRaw(ctx context.Context, p *DeviceProfile, seriesID, from string) ([]byte, error) {
	return c.planFromRawExtra(ctx, p, seriesID, from, "")
}

func (c *Client) planFromRawExtra(ctx context.Context, p *DeviceProfile, seriesID, from, extraParams string) ([]byte, error) {
	pairs := append(protocol.DeviceQueryPairs(c.identity(p)),
		[2]string{"book_id", seriesID},
		[2]string{"from", from},
		[2]string{"scene", "10"},
		[2]string{"new_search_middle_page", "false"},
		[2]string{"bookstore_tab_type", "0"},
		[2]string{"query_history_removed", "false"},
		[2]string{"user_is_login", "0"},
		[2]string{"bookstore_tab", "0"},
		[2]string{"search_middle_page_version", "0"},
		[2]string{"pad_column_detail", "0"},
		[2]string{"hot_word_exchange", "false"},
		[2]string{"device_level", "3"},
		[2]string{"limit", "0"},
		[2]string{"offset", "0"},
		[2]string{"is_horizontal_screen", "false"},
		[2]string{"reader_single_col_from_ip_strategy", "false"},
	)
	if extraParams != "" {
		pairs = append(pairs,
			[2]string{"session_uuid", randomUUID()},
			[2]string{"extra_params", extraParams},
		)
	}
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignGET(pairs, ticket, p.DeviceID, protocol.VersionName, nil)
	raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+"/reading/bookapi/plan/v74532/?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// PlanFromRaw 返回指定 from 的 plan 请求原始响应体，供探针核对不同
// from 下 506 格的 cell_id 是否相同。不是给 App 用的常驻接口。
func (c *Client) PlanFromRaw(ctx context.Context, seriesID, from string) ([]byte, error) {
	return withIdentityGuard(ctx, c, false, func(ctx context.Context) ([]byte, error) {
		if !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID %q", seriesID)
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		return c.planFromRaw(ctx, p, seriesID, from)
	})
}

// cellChangeGuessRaw 是 cell/change v74532 的原始 GET（猜你喜欢新流），
// 供 CellChangeGuessRaw 与 GuessYouLike 共用：cell_id + offset=0 +
// related_book_id + filter_ids（已见 series_id 逗号拼接，空时照传
// 空值）+ session_id（非空时带上；首轮来自 plan 顶层、续拉来自
// 上一轮 cell/change 的 data.session_id，与官方客户端一致）。
// 不带 plan_id。
func (c *Client) cellChangeGuessRaw(ctx context.Context, p *DeviceProfile, cellID, relatedBookID string, filterIDs []string, sessionID string) ([]byte, error) {
	pairs := append(protocol.DeviceQueryPairs(c.identity(p)),
		[2]string{"cell_id", cellID},
		[2]string{"offset", "0"},
		[2]string{"related_book_id", relatedBookID},
		[2]string{"filter_ids", strings.Join(filterIDs, ",")},
	)
	if sessionID != "" {
		pairs = append(pairs, [2]string{"session_id", sessionID})
	}
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignGET(pairs, ticket, p.DeviceID, protocol.VersionName, nil)
	raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathCellChange+"74532/?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// CellChangeGuessRaw 是猜你喜欢新流（detail_page_recommend 506 格）
// 的探针 helper：GET bookmall/cell/change/v74532/?cell_id=…
// &offset=0&related_book_id=…&filter_ids=…&session_id=…（filter_ids
// 为空时照传空值，session_id 为空时不传；不带 plan_id，按文档参数）。
// 返回原始响应字节。
func (c *Client) CellChangeGuessRaw(ctx context.Context, cellID, relatedBookID string, filterIDs []string, sessionID string) ([]byte, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) ([]byte, error) {
		if cellID == "" {
			return nil, fmt.Errorf("empty cell ID")
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		return c.cellChangeGuessRaw(ctx, p, cellID, relatedBookID, filterIDs, sessionID)
	})
}

// PlanGuessOfficialRaw 是官方详情页 plan 的探针 helper：在
// planFromRaw 的参数上补 session_uuid 与 extra_params（官方
// BaseSeriesDetailFragment.wi() 带 sessionUuid，tk() 在新版详情页
// extra_params 里放 with_other_genre/show_double_col）。from 与
// extraParams 由探针传入，便于对照 detail_page_recommend 与
// detail_page_more_related。不是给 App 用的常驻接口。
func (c *Client) PlanGuessOfficialRaw(ctx context.Context, seriesID, from, extraParams string) ([]byte, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) ([]byte, error) {
		if !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID %q", seriesID)
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		return c.planFromRawExtra(ctx, p, seriesID, from, extraParams)
	})
}

// CellChangeGuessOfficialRaw 是官方猜你喜欢续拉（zr3.f0.D）的探针
// helper：offset/session_id 由上一轮响应线程传递，limit=10、
// client_req_type=2（LoadMore）、related_book_id、screen_width_px、
// 每轮新 session_uuid；官方不带 filter_ids，filterIDs 为 nil 时
// 不传，非 nil 时照传（探针对照用）。extraParams 为空时不传。
// 不是给 App 用的常驻接口。
func (c *Client) CellChangeGuessOfficialRaw(ctx context.Context, cellID string, offset int64, sessionID, relatedBookID, extraParams string, filterIDs []string) ([]byte, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) ([]byte, error) {
		if cellID == "" {
			return nil, fmt.Errorf("empty cell ID")
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		return c.cellChangeGuessOfficialRaw(ctx, p, cellID, offset, sessionID, relatedBookID, extraParams, filterIDs)
	})
}

// cellChangeGuessOfficialRaw 是官方续拉请求本体（zr3.f0.D），
// GuessYouLike 生产路径与探针 helper 共用。filterIDs 仅探针对照
// 用，生产路径传 nil（官方不带 filter_ids）。
func (c *Client) cellChangeGuessOfficialRaw(ctx context.Context, p *DeviceProfile, cellID string, offset int64, sessionID, relatedBookID, extraParams string, filterIDs []string) ([]byte, error) {
	pairs := append(protocol.DeviceQueryPairs(c.identity(p)),
		[2]string{"cell_id", cellID},
		[2]string{"offset", strconv.FormatInt(offset, 10)},
		[2]string{"limit", "10"},
		[2]string{"client_req_type", "2"},
		[2]string{"screen_width_px", "1080"},
		[2]string{"session_uuid", randomUUID()},
		[2]string{"related_book_id", relatedBookID},
	)
	if sessionID != "" {
		pairs = append(pairs, [2]string{"session_id", sessionID})
	}
	if extraParams != "" {
		pairs = append(pairs, [2]string{"extra_params", extraParams})
	}
	if filterIDs != nil {
		pairs = append(pairs, [2]string{"filter_ids", strings.Join(filterIDs, ",")})
	}
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignGET(pairs, ticket, p.DeviceID, protocol.VersionName, nil)
	raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathCellChange+"74532/?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// memberCategory 取成员剧卡副标题的分类：批量详情
// secondary_infos 里 data_type=3（InfoCategory）的前两项以「·」
// 连接（官方剧卡「奇幻·系统」式）。探针 probe-member-category.txt：
// 12 部真实成员 11 部各有 3 项分类、待上线成员无分类；
// Series.Category/Tags 在批量详情里恒空，分类只在 Rows 里。
// GuessYouLike 本就批量解析成员，零额外请求。
func memberCategory(s *model.Series) string {
	var names []string
	for _, row := range s.Rows {
		if row.Kind != model.InfoCategory {
			continue
		}
		if t := strings.TrimSpace(row.Text); t != "" {
			names = append(names, t)
			if len(names) == 2 {
				break
			}
		}
	}
	return strings.Join(names, "·")
}

// guessYouLikeTimeout 是 GuessYouLike 一次调用的总预算：一次续拉 =
// plan（仅首轮）+ cell/change + 批量详情，设备被拒时
// 身份守卫不会重调、不会换身份；单次 HTTP 30s 超时只管单
// 请求，不管整条链。健康调用约 1s/轮（探针 probe-guess-v2.txt：
// cell/change 每轮 0.9–1.3s）；无总预算时，一次续拉能
// 在手机上拖几分钟，App 的 loadingMore 一直 true、尾部骨架一直转、
// 守卫拦住一切（2026-12-08 用户录屏：骨架 00:02→00:17 一直不消）。
// 30s 只砍病态调用。传输层用 NewRequestWithContext，ctx 到期会中断
// 在途请求，超时后整条调用返回错误，不留挂起的协程。
const guessYouLikeTimeout = 30 * time.Second

// guessSession 是 GuessYouLike 的分页会话（官方 zr3.f0 同款线程）：
// 同一部剧的连续调用共享 cell_id、服务端 session_id、next_offset
// 与 has_more；切到别的剧即重开会话。seen 只作本地去重（官方不
// 带 filter_ids，出新靠 offset/session 线程 + extra_params）。
// 会话绑定建立时的设备代际与身份：手机身份被拒后
// 用户手动重置后身份变化，旧 cell/session/offset 在
// 新身份下续拉可能只回重复批，故身份一变就重走 plan 建新会话。
// 只在 Client.guessMu 保护下读写；App 侧的 sdk 是进程内单例
// （HongguoApp.sdk），会话在详情页的多次续拉之间保持。
type guessSession struct {
	seriesID    string
	cellID      string
	sessionID   string
	offset      int64
	hasMore     bool
	gen         uint64
	identityKey string
	seen        map[string]bool
	seenPosts   map[string]bool
	// stuck 是连续「续拉失败或 offset 不前进（has_more 仍真）」
	// 的次数；达到 guessStuckThreshold 后会话判死、同身份重走
	// plan 重建（seen/seenPosts 保留，不重复出已见内容），不再
	// 原样重试同一 offset 到天荒地老。rebuild 表示下一次调用
	// 必须重建（offset 不前进时本轮内容已返回，重建留到下轮；
	// 续拉失败达阈值时同一次调用内立即重建）。
	stuck   int
	rebuild bool
}

// guessStuckThreshold 是会话自愈阈值：连续 2 次续拉失败或
// offset 不前进即重建。1 次可能是瞬时抖动，原样重试一轮
// 不丢不跳；2 次仍卡在同一 offset，服务端 session 多半已
// 失效/过期，继续重试只会无限重复同一轮。
const guessStuckThreshold = 2

// GuessYouLike 返回详情页「猜你喜欢」区的一轮内容（官方线程，
// 2026-12-08 静态反编译 classes19/20 后探针复核）。首轮：plan
// （from=detail_page_more_related、scene=10、session_uuid、
// extra_params=with_other_genre+show_double_col）取 506 格——507
// 短剧与 557 图文帖按服务端原序混排；再 cell/change 拉第一轮
// （offset=506 格 next_offset、session_id=plan 顶层、
// limit=10、client_req_type=2、related_book_id=当前剧、
// extra_params=show_double_col+with_other_genre、无 filter_ids；
// plan 格 has_more=false 时也照拉——它只表示同题材池，扩池
// 内容在格 next_offset 之后，2026-12-10 探针锚点 plan 4 部
// has_more=false、offset=6 续拉一路到 118 部）。续拉：offset/session_id
// 按上一轮 cell/change 的 next_offset/session_id 线程推进，
// has_more=false 即停（不换新 session、不重走 plan），后续调用
// 直接返回空列表。帖子只在首轮取一次（续拉回的 557 忽略）。
// 探针 probe-guess-official.txt：废土 plan 6 部 + 续拉每轮 6 部，
// offset 到 60 has_more=false，共 60 部；灵葫 20 轮 118 部仍
// has_more。旧流（recommend + offset=0 + filter_ids）废土只有
// 13–19 部。只返回本轮新出的内容（SDK 按 seen 拦一道）。507
// 短剧直出（剧名、热度文案、评分、集数、
// 标签、.heic 封面），另附批量详情的 JPEG 封面作 .heic 解码失败时的
// 兜底；557 帖子标题/封面直出、正文按 skeleton 顺序、成员剧
// （series_card_id）批量换详情补标题/集数/封面（best-effort，失败
// 不影响主结果）。相关短剧（547）不受影响，仍走 RelatedWorks 的
// more_related plan。失败语义：plan 失败返回 nil + err、不推进
// 会话；首轮 cell/change 失败但 plan 已有短剧/帖子时，先把 plan
// 首批返回并建会话（seen 只记 plan 短剧），续拉再重试 cell/change
// ——否则 plan 明明成功、用户却整区空白。首轮 plan 为空且
// cell/change 失败、或续拉 cell/change 失败，返回 nil + err 且不
// 推进会话，App 的重试原样重发同一轮，不丢、不跳。例外是会话
// 自愈：续拉连续失败或 offset 不前进（has_more 仍真）达
// guessStuckThreshold 次，判定服务端 session 已失效，同身份
// 重走 plan 重建会话（保留 seen/seenPosts 去重，帖子不重复
// 返回）；失败达阈值时在同一次调用内立即重建并返回重建轮
// 内容，offset 不前进时本轮先返回、下一轮重建。设备类错误
// 不换身份、不重调：失败原样上抛，会话不推进，用户手动重置后
// 会话因身份代际变化判为 fresh 并重走 plan。推荐位每次轮换，不缓存；作者/点赞数/评论数接口里没有，
// 不返回。
// 会话推进只在本轮内容确定后发生（首轮含 plan-only 降级），且
// 推进后不再有网络调用，失败不重调整条闭包，已记入内容不会
// 因重试丢出 feed。
// 并发调用切走了会话（另一部剧的详情页正在拉）时本批作废，返回
// 空列表、不记入：App 侧去重 + 0 新 streak 会兜住。
func (c *Client) GuessYouLike(ctx context.Context, seriesID string) (*model.GuessYouLike, error) {
	ctx, cancel := context.WithTimeout(ctx, guessYouLikeTimeout)
	defer cancel()
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.GuessYouLike, error) {
		if !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID %q", seriesID)
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		gen := c.resetter.generation()
		identityKey := p.DeviceID + "/" + p.InstallID
		res, rebuildNow, err := c.guessYouLikeOnce(ctx, seriesID, p, gen, identityKey, false)
		if err != nil && rebuildNow {
			// 续拉连续失败达阈值：服务端 session 已失效，同一次
			// 调用内同身份重走 plan 重建（保留 seen 去重），
			// 不把第二次失败原样抛给 App 再等它重试同一 offset。
			return c.guessYouLikeOnceResult(ctx, seriesID, p, gen, identityKey)
		}
		return res, err
	})
}

// guessYouLikeOnceResult 是重建轮的适配：丢弃 rebuild 标记
// （一次调用最多重建一次，重建轮再失败原样上抛，下一轮
// 调用凭会话上的 rebuild 标记继续重建）。
func (c *Client) guessYouLikeOnceResult(ctx context.Context, seriesID string, p *DeviceProfile, gen uint64, identityKey string) (*model.GuessYouLike, error) {
	res, _, err := c.guessYouLikeOnce(ctx, seriesID, p, gen, identityKey, true)
	return res, err
}

// guessYouLikeOnce 执行 GuessYouLike 的一轮（首轮 plan 或续拉）。
// forceRebuild 表示同身份重建会话：重走 plan，但保留旧会话的
// seen/seenPosts。第二个返回值 rebuildNow 表示本轮续拉失败已
// 达自愈阈值，调用方应在同一次调用内以 forceRebuild 重跑一轮。
func (c *Client) guessYouLikeOnce(ctx context.Context, seriesID string, p *DeviceProfile, gen uint64, identityKey string, forceRebuild bool) (*model.GuessYouLike, bool, error) {
	// 会话：同剧、同身份续拉复用 cell_id + session_id +
	// offset/has_more 线程；切剧、首次调用或用户手动重置身份后先
	// plan 拿 506 格的混排与 cell_id 重开会话。会话判死重建
	// （rebuild 标记或 forceRebuild）同样重走 plan，但保留旧
	// 会话的 seen/seenPosts，已见短剧与帖子不重复返回。
	c.guessMu.Lock()
	oldSess := c.guessSession
	sameSession := oldSess != nil && oldSess.seriesID == seriesID &&
		oldSess.gen == gen && oldSess.identityKey == identityKey
	rebuild := sameSession && (forceRebuild || oldSess.rebuild)
	fresh := !sameSession || rebuild
	var carrySeen, carryPosts map[string]bool
	if rebuild {
		carrySeen = make(map[string]bool, len(oldSess.seen))
		for id := range oldSess.seen {
			carrySeen[id] = true
		}
		carryPosts = make(map[string]bool, len(oldSess.seenPosts))
		for id := range oldSess.seenPosts {
			carryPosts[id] = true
		}
	}
	var cellID string
	var sessionID string
	var offset int64
	hasMore := true
	if !fresh {
		cellID = oldSess.cellID
		sessionID = oldSess.sessionID
		offset = oldSess.offset
		hasMore = oldSess.hasMore
	}
	c.guessMu.Unlock()
	if !fresh && !hasMore {
		// 官方 has_more=false 即停：不换新 session、不重走
		// plan。App 的 0 新 streak/冷却会兜住骨架。
		return &model.GuessYouLike{}, false, nil
	}
	var planDramas []model.GuessDrama
	var planPosts []model.GuessPost
	var planOrder []string
	if fresh {
		raw, err := c.planFromRawExtra(ctx, p, seriesID, "detail_page_more_related", guessPlanExtra)
		if err != nil {
			return nil, false, err
		}
		mixed, err := protocol.ParsePlanGuessMixed(raw)
		if err != nil {
			return nil, false, err
		}
		if mixed.CellID == "" {
			return nil, false, fmt.Errorf("guess: no 506 cell in plan response")
		}
		cellID = mixed.CellID
		sessionID = mixed.SessionID
		offset = mixed.CellNextOffset
		if offset <= 0 {
			offset = mixed.NextOffset
		}
		// plan 格 has_more=false 不能停拉：with_other_genre 扩池
		// 内容在格 next_offset 之后（见上），格 next_offset>0
		// 就先拉一轮 cell/change，以它的 has_more 为准。
		hasMore = mixed.HasMore || mixed.CellNextOffset > 0
		planDramas = mixed.Dramas
		planPosts = mixed.Posts
		planOrder = mixed.Order
	}
	var dramas []model.GuessDrama
	var ccPage protocol.CellChangeGuessPage
	var ccErr error
	ccDone := false
	if hasMore {
		var ccRaw []byte
		ccRaw, ccErr = c.cellChangeGuessOfficialRaw(ctx, p, cellID, offset, sessionID, seriesID, guessCellExtra, nil)
		if ccErr == nil {
			ccPage, ccErr = protocol.ParseCellChangeGuessPage(ccRaw)
			if ccErr == nil {
				dramas = ccPage.Dramas
				ccDone = true
			}
		}
	}
	if ccErr != nil && (!fresh || (len(planDramas) == 0 && len(planPosts) == 0)) {
		// 续拉失败计数：连续达阈值判定服务端 session 失效，
		// 标记重建并通知调用方同一次调用内立即重建。上下文
		// 取消/超时不计数（调用方自己放弃，不怪会话）。
		rebuildNow := false
		if !fresh && ctx.Err() == nil {
			c.guessMu.Lock()
			if c.guessSession == oldSess {
				oldSess.stuck++
				if oldSess.stuck >= guessStuckThreshold {
					oldSess.rebuild = true
					rebuildNow = true
				}
			}
			c.guessMu.Unlock()
		}
		return nil, rebuildNow, ccErr
	}
	// 首轮 ccErr != nil 但 plan 有内容：降级返回 plan 首批并在
	// 下面建会话，续拉以同一身份原样重试 cell/change。
	// .heic 兜底与帖子成员补全：首屏 507 + 本轮 507 + 帖子成员
	// 一次批量详情取 JPEG 封面/标题/集数，失败不影响主结果。
	batchIDs := make([]string, 0, len(planDramas)+len(dramas))
	seenBatch := map[string]bool{}
	addBatch := func(id string) {
		if id != "" && !seenBatch[id] {
			seenBatch[id] = true
			batchIDs = append(batchIDs, id)
		}
	}
	for _, d := range planDramas {
		addBatch(d.SeriesID)
	}
	for _, d := range dramas {
		addBatch(d.SeriesID)
	}
	for i := range planPosts {
		for _, m := range planPosts[i].Members {
			addBatch(m.SeriesID)
		}
	}
	if len(batchIDs) > 0 {
		// 批量部分失败也用已取到的详情补封面/成员；只有整批
		// 成功时才剔除未解析成员（见下方），部分失败时缺席
		// 可能是分块失败，不能当作不可播成员清掉。
		if details, batchErr := c.GetSeriesBatch(ctx, batchIDs); len(details) > 0 {
			byID := make(map[string]*model.Series, len(details))
			for _, d := range details {
				if d.Series != nil {
					byID[d.Series.ID] = d.Series
				}
			}
			for i := range planDramas {
				if s, ok := byID[planDramas[i].SeriesID]; ok {
					planDramas[i].FallbackCover = s.CoverURL
				}
			}
			for i := range dramas {
				if s, ok := byID[dramas[i].SeriesID]; ok {
					dramas[i].FallbackCover = s.CoverURL
				}
			}
			for i := range planPosts {
				for j := range planPosts[i].Members {
					if s, ok := byID[planPosts[i].Members[j].SeriesID]; ok {
						planPosts[i].Members[j].Title = s.Title
						planPosts[i].Members[j].EpisodeCount = s.EpisodeCount
						planPosts[i].Members[j].Cover = s.CoverURL
						planPosts[i].Members[j].Heat = s.Heat
						planPosts[i].Members[j].Category = memberCategory(s)
					}
				}
				// 批量成功才剔掉没解析出来的成员（标题仍为空）：这种
				// id 不是可播的短剧（如下架/小说 id），留着会在卡片
				// 副标题（取首部标题）与详情页成员行里各占一个空行；
				// 批量本身失败时不动——免得一次瞬时失败把全部成员清掉。
				if batchErr == nil {
					kept := planPosts[i].Members[:0]
					for _, m := range planPosts[i].Members {
						if m.Title != "" {
							kept = append(kept, m)
						}
					}
					planPosts[i].Members = kept
				}
			}
		}
	}
	c.guessMu.Lock()
	defer c.guessMu.Unlock()
	sess := c.guessSession
	created := false
	if fresh {
		// 本轮内容确定后才建会话：plan 失败还没建，重试重走
		// plan（可能轮换到另一批混排），不丢、不跳。并发调用
		// 已建了同剧、同身份会话时复用它（首屏内容仍按本轮
		// 的 plan 结果返回，去重在下面拦）；身份不同则整会话
		// 替换，旧线程不带进新身份。首轮 cc 失败降级时会话
		// 线程停在 plan 的 offset/session/has_more，续拉原样
		// 重试同一轮。
		if sess == nil || sess.seriesID != seriesID || sess.gen != gen || sess.identityKey != identityKey ||
			(rebuild && sess == oldSess) {
			seen := carrySeen
			if seen == nil {
				seen = map[string]bool{}
			}
			seenPosts := carryPosts
			if seenPosts == nil {
				seenPosts = map[string]bool{}
			}
			sess = &guessSession{
				seriesID: seriesID, cellID: cellID, sessionID: sessionID,
				offset: offset, hasMore: hasMore,
				gen: gen, identityKey: identityKey, seen: seen, seenPosts: seenPosts,
			}
			if ccErr != nil {
				// 首轮 cc 失败降级：已连续卡一次，续拉再失败即达
				// 阈值重建，不无限重试同一 offset。
				sess.stuck = 1
			}
			c.guessSession = sess
			created = true
		} else {
			// 并发复用会话时把重建携带的去重集并进去。
			if sess.seen == nil {
				sess.seen = map[string]bool{}
			}
			for id := range carrySeen {
				sess.seen[id] = true
			}
			if sess.seenPosts == nil {
				sess.seenPosts = map[string]bool{}
			}
			for id := range carryPosts {
				sess.seenPosts[id] = true
			}
			if sess.sessionID == "" {
				sess.sessionID = sessionID
			}
		}
	}
	if sess == nil || sess.seriesID != seriesID || sess.cellID != cellID ||
		sess.gen != gen || sess.identityKey != identityKey {
		return &model.GuessYouLike{}, false, nil
	}
	if ccDone && (!fresh || created) {
		// 官方线程写回：下一轮 offset/session_id 照带，
		// has_more=false 后停拉。并发复用会话时不回退它的
		// 线程（本轮内容仍按 seen 去重返回）。
		sess.offset = ccPage.NextOffset
		sess.hasMore = ccPage.HasMore
		if ccPage.SessionID != "" {
			sess.sessionID = ccPage.SessionID
		}
		if ccPage.HasMore && ccPage.NextOffset <= offset {
			// offset 不前进却宣称还有更多：原样续拉只会重复
			// 同一批。连续达阈值标记重建（本轮内容照常返回，
			// 下一轮重走 plan 并保留 seen 去重）。
			sess.stuck++
			if sess.stuck >= guessStuckThreshold {
				sess.rebuild = true
			}
		} else {
			sess.stuck = 0
			sess.rebuild = false
		}
	}
	// 先记首屏的 507，再记本轮 cell/change 的 507；两处都按
	// seen 拦一道（首轮 cc 常与 plan 同批）。
	var newPlanDramas []model.GuessDrama
	for _, d := range planDramas {
		if d.SeriesID == "" || sess.seen[d.SeriesID] {
			continue
		}
		sess.seen[d.SeriesID] = true
		newPlanDramas = append(newPlanDramas, d)
	}
	var newCCDramas []model.GuessDrama
	for _, d := range dramas {
		if d.SeriesID == "" || sess.seen[d.SeriesID] {
			continue
		}
		sess.seen[d.SeriesID] = true
		newCCDramas = append(newCCDramas, d)
	}
	// 帖子按 seenPosts 去重并记录：重建轮 plan 可能再回同一
	// 帖子，不重复返回（首轮语义不变，帖子仍只在 plan 轮出现）。
	if sess.seenPosts == nil {
		sess.seenPosts = map[string]bool{}
	}
	var newPosts []model.GuessPost
	for _, pp := range planPosts {
		if pp.PostID != "" {
			if sess.seenPosts[pp.PostID] {
				continue
			}
			sess.seenPosts[pp.PostID] = true
		}
		newPosts = append(newPosts, pp)
	}
	planPosts = newPosts
	// 首轮混排顺序只保留本轮实际返回的条目（并发调用已把某条
	// 记入 seen 时它不在 Dramas 里，Order 里也不留它），其后
	// 追加本轮 cell/change 新出的短剧；续拉轮次 Order 为空。
	var order []string
	if fresh {
		keptDrama := map[string]bool{}
		for _, d := range newPlanDramas {
			keptDrama[d.SeriesID] = true
		}
		keptPost := map[string]bool{}
		for _, pp := range planPosts {
			keptPost[pp.PostID] = true
		}
		for _, k := range planOrder {
			if strings.HasPrefix(k, "d:") {
				if keptDrama[strings.TrimPrefix(k, "d:")] {
					order = append(order, k)
				}
			} else if strings.HasPrefix(k, "p:") {
				if keptPost[strings.TrimPrefix(k, "p:")] {
					order = append(order, k)
				}
			}
		}
		for _, d := range newCCDramas {
			order = append(order, "d:"+d.SeriesID)
		}
	}
	return &model.GuessYouLike{
		Dramas:  append(newPlanDramas, newCCDramas...),
		Posts:   planPosts,
		HasMore: sess.hasMore,
		Order:   order,
	}, false, nil
}

// ResetGuessYouLike 清掉 GuessYouLike 的分页会话（cell_id + 已见
// series_id）。详情页每次进页（DetailViewModel.load）先调一次：
// 同一部剧重进时 SDK 不能从旧会话续拉——旧会话的已见 id 已满，
// 续拉只会回 0 新内容、整区放空；重开后首轮重新出新。切到别的剧
// 时 GuessYouLike 本来就会因 seriesID 不同重开会话，不调也行；
// 但同一部剧重进必须调。纯内存操作，不发请求。
func (c *Client) ResetGuessYouLike() {
	c.guessMu.Lock()
	defer c.guessMu.Unlock()
	c.guessSession = nil
}

// PlanRelatedRaw 返回 RelatedWorks 同款 plan 请求的原始响应体，供探针
// 检查 video_data 条目里除已映射字段外是否还带有家族标识（如合集 id、
// 小说 id）。不是给 App 用的常驻接口。
func (c *Client) PlanRelatedRaw(ctx context.Context, seriesID string) ([]byte, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) ([]byte, error) {
		if !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID %q", seriesID)
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		pairs := append(protocol.DeviceQueryPairs(c.identity(p)),
			[2]string{"book_id", seriesID},
			[2]string{"from", "detail_page_more_related"},
			[2]string{"scene", "10"},
			[2]string{"new_search_middle_page", "false"},
			[2]string{"bookstore_tab_type", "0"},
			[2]string{"query_history_removed", "false"},
			[2]string{"user_is_login", "0"},
			[2]string{"bookstore_tab", "0"},
			[2]string{"search_middle_page_version", "0"},
			[2]string{"pad_column_detail", "0"},
			[2]string{"hot_word_exchange", "false"},
			[2]string{"device_level", "3"},
			[2]string{"limit", "0"},
			[2]string{"offset", "0"},
			[2]string{"is_horizontal_screen", "false"},
			[2]string{"reader_single_col_from_ip_strategy", "false"},
		)
		ticket := c.clock().UnixMilli()
		rawQuery, headers := sign.SignGET(pairs, ticket, p.DeviceID, protocol.VersionName, nil)
		raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+"/reading/bookapi/plan/v74532/?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
		if err != nil {
			return nil, err
		}
		return raw, nil
	})
}

// RelatedWorks 返回一部短剧的相关作品（详情页「相关短剧」区）。
// 官方来源就是 plan 接口一次 GET（/reading/bookapi/plan/
// v74532/?book_id=<series_id>&from=detail_page_more_related&
// scene=10&...&device_level=3），取其中 show_type=547 那格的
// video_data——2026-12-07 用户转述 TGSEC-Qtzuu 实测后自家栈
// 探针复核通过：废土黑作坊 2.2s 恰 7 条逐条对齐、万妖图录传
// 第九季 1.4s 28 条；条数不封顶，由服务端定；当前剧本身服务
// 端已排除。只要 series_id，不要 novel_id、不要搜索、不要
// 反查——此前 RelatedDramas 的搜索+批量核对整条作废，已删。
//
// 家族季排除（用户 2026-12-07 14:31 定）：plan 同格会连自家
// 季一起返回（如废土 S2/S3/S4），但选季行已经摆了家族季，
// 相关短剧行再摆就是重复；故角标为「第N季」的整条丢弃，行里
// 只留跨改编（角标「同IP」）——角标是服务端原样下发的
// tag_info.text，无需客户端推断。预约壳（episode_cnt=0，如
// 废土 S4）的唯一标志就是集数为 0，见 model.RelatedWork。
// 无跨改编时返回空列表，调用方据此整区不显示。
func (c *Client) RelatedWorks(ctx context.Context, seriesID string) ([]model.RelatedWork, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) ([]model.RelatedWork, error) {
		if !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID %q", seriesID)
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		pairs := append(protocol.DeviceQueryPairs(c.identity(p)),
			[2]string{"book_id", seriesID},
			[2]string{"from", "detail_page_more_related"},
			[2]string{"scene", "10"},
			[2]string{"new_search_middle_page", "false"},
			[2]string{"bookstore_tab_type", "0"},
			[2]string{"query_history_removed", "false"},
			[2]string{"user_is_login", "0"},
			[2]string{"bookstore_tab", "0"},
			[2]string{"search_middle_page_version", "0"},
			[2]string{"pad_column_detail", "0"},
			[2]string{"hot_word_exchange", "false"},
			[2]string{"device_level", "3"},
			[2]string{"limit", "0"},
			[2]string{"offset", "0"},
			[2]string{"is_horizontal_screen", "false"},
			[2]string{"reader_single_col_from_ip_strategy", "false"},
		)
		ticket := c.clock().UnixMilli()
		rawQuery, headers := sign.SignGET(pairs, ticket, p.DeviceID, protocol.VersionName, nil)
		raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+"/reading/bookapi/plan/v74532/?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
		if err != nil {
			return nil, err
		}
		all, err := protocol.ParsePlanRelated(raw)
		if err != nil {
			return nil, err
		}
		seen := map[string]bool{}
		out := make([]model.RelatedWork, 0, len(all))
		for _, w := range all {
			if w.SeriesID == "" || seen[w.SeriesID] {
				continue
			}
			seen[w.SeriesID] = true
			// 家族季（角标「第N季」）丢弃：选季行已有，不重复摆。
			if familySeasonTagRe.MatchString(w.TagText) {
				continue
			}
			out = append(out, w)
		}
		// 同一部剧只留一季、并标真实季数：见 groupRelatedWorks。
		return c.groupRelatedWorks(ctx, out), nil
	})
}

// groupRelatedWorks 把 plan 返回的跨改编条目按部剧归并，每组一张卡，
// 季数取接口真值，不再数 plan 本次回了几条、也不再猜标题。
//
// 分组键是详情里的 RelatedAlbumID（各季共用的合集 id，一次
// GetSeriesBatch 全取到）：同合集的季归一组；没有合集 id 的就是
// 平台认定的单季作品，各自成卡。相关行季数取已上线季的行数
// （用户 2026-12-08 定，推翻 12-07 相关行含待上线的口径）：
// 取 Seasons() 系列剧行逐行判已上线，待上线/预约季不计；季表
// 缺号也按实际行数算（如聚宝仙盆无 S7 行、已上线 15 行，
// 显示 15季）。
// 单季作品（无合集 id 且详情说单季）直接记 1（本身是预约壳则记
// 0），不再多问一次。代表卡取季号最小的一张，顺序保持服务端原序。
//
// 标题推断已证实三处全错（用户 2026-12-07 实测，探针复核）：
//   - 灵葫芦修仙记与「灵葫芦修仙记第二季」是两个单季作品（详情
//     multi=false、无合集 id，各 1 季），标题去尾缀并成 2 季；
//   - 凡人仙葫计划一次只回 18 季，系列剧行实为 19 季；
//   - 车粉人狠 1–7 季的数字嵌在标题中间、聚宝仙盆灵界/仙界/神界
//     三篇同属一个合集（7652284790778891326，季号编到第17季），
//     标题分法全拆散了（各标 1 季 / 5、4、6 季）。
//
// 另：同小说改编的不同剧（如灵葫仙缘与灵葫芦修仙记，共用小说
// 7382148713285684286）绝不能按小说 id 合并，故小说 id 不作分组键。
// 批量详情不可用时退回标题去重（dedupeRelatedByTitle），只作保底。
func (c *Client) groupRelatedWorks(ctx context.Context, out []model.RelatedWork) []model.RelatedWork {
	ids := make([]string, 0, len(out))
	for _, w := range out {
		ids = append(ids, w.SeriesID)
	}
	details, err := c.getSeriesBatchParallel(ctx, ids)
	if err != nil && len(details) == 0 {
		return dedupeRelatedByTitle(out)
	}
	// 部分分块失败时用已取到的详情分组：缺席条目按单季成卡、
	// 季数走 Seasons() 兜底，好过整行退回标题推断。
	byID := make(map[string]model.Series, len(details))
	for _, d := range details {
		if d.Series != nil {
			byID[d.Series.ID] = *d.Series
		}
	}
	// 季号以详情的为准（服务端正数），plan 的季号次之；两者都缺时
	// 从标题末尾「第N季」反推，与季表行的 effectiveSeasonIndex 同口径。
	seasonOf := func(w model.RelatedWork) int {
		if d, ok := byID[w.SeriesID]; ok && d.SeasonIndex > 0 {
			return d.SeasonIndex
		}
		return effectiveRelatedSeasonIndex(w.Title, w.SeasonIndex)
	}
	keyOf := func(w model.RelatedWork) string {
		if d, ok := byID[w.SeriesID]; ok && d.RelatedAlbumID != "" {
			return "album:" + d.RelatedAlbumID
		}
		return "single:" + w.SeriesID
	}
	deduped := make([]model.RelatedWork, 0, len(out))
	// members 只统计 plan 里已上线的条目数：Seasons() 失败时的
	// 季数兜底同样只数已上线行，不把预约壳算进去。
	members := make([]int, 0, len(out))
	pos := map[string]int{}
	for _, w := range out {
		key := keyOf(w)
		if i, ok := pos[key]; ok {
			if !w.Upcoming {
				members[i]++
			}
			if s := seasonOf(w); s > 0 && (seasonOf(deduped[i]) <= 0 || s < seasonOf(deduped[i])) {
				deduped[i] = w
			}
			continue
		}
		pos[key] = len(deduped)
		deduped = append(deduped, w)
		count := 0
		if !w.Upcoming {
			count = 1
		}
		members = append(members, count)
	}
	var wg sync.WaitGroup
	for i := range deduped {
		w := deduped[i]
		if d, ok := byID[w.SeriesID]; ok && d.RelatedAlbumID == "" && !d.IsMultiSeason {
			if w.Upcoming {
				deduped[i].SeasonCount = 0
			} else {
				deduped[i].SeasonCount = 1
			}
			continue
		}
		wg.Add(1)
		go func(i int, seriesID string, fallback int) {
			defer wg.Done()
			if al, err := c.Seasons(ctx, seriesID); err == nil && len(al.Seasons) > 0 {
				// 全未上线的家族算出 0 也是真值（App 据此不显示
				// 「·N季」，副标题本身已是「即将上线」），不退回兜底。
				deduped[i].SeasonCount = releasedSeasonCount(al.Seasons)
				return
			}
			deduped[i].SeasonCount = fallback
		}(i, w.SeriesID, members[i])
	}
	wg.Wait()
	return deduped
}

// getSeriesBatchParallel 与 GetSeriesBatch 相同，但把分块请求并行发出。
// 相关短剧行一次要查几十部剧的合集 id：串行分块 40 条约 7.6 秒，
// 4 路并行约 3.4 秒（2026-12-07 实测）。返回顺序不保证与请求一致，
// 调用方只按 id 查表，不依赖顺序；分块失败保留其余分块的部分
// 结果并返回第一个错误（与 GetSeriesBatch 同口径）。
func (c *Client) getSeriesBatchParallel(ctx context.Context, ids []string) ([]model.SeriesDetail, error) {
	if len(ids) <= seriesBatchSize {
		return c.GetSeriesBatch(ctx, ids)
	}
	type res struct {
		details []model.SeriesDetail
		err     error
	}
	n := (len(ids) + seriesBatchSize - 1) / seriesBatchSize
	ch := make(chan res, n)
	var wg sync.WaitGroup
	for start := 0; start < len(ids); start += seriesBatchSize {
		end := min(start+seriesBatchSize, len(ids))
		wg.Add(1)
		go func(chunk []string) {
			defer wg.Done()
			d, err := c.GetSeriesBatch(ctx, chunk)
			ch <- res{d, err}
		}(ids[start:end])
	}
	wg.Wait()
	close(ch)
	var out []model.SeriesDetail
	var firstErr error
	for r := range ch {
		if r.err != nil && firstErr == nil {
			firstErr = r.err
		}
		out = append(out, r.details...)
	}
	return out, firstErr
}

// seasonIndexTailRe 匹配标题末尾的「第X季」（X 为阿拉伯数字或中文数字）。
var seasonIndexTailRe = regexp.MustCompile(`第\s*([0-9]+|[一二三四五六七八九十百千]+)\s*季\s*$`)

// effectiveRelatedSeasonIndex 保证相关行条目的季号可用（仅供代表卡
// 取最小季号）：结构化季号 >0 时以它为准；否则从标题末尾「第N季」
// 反推（与 protocol 层季表行的 effectiveSeasonIndex 同口径）；标题
// 也推不出时原样返回。
func effectiveRelatedSeasonIndex(title string, raw int) int {
	if raw > 0 {
		return raw
	}
	m := seasonIndexTailRe.FindStringSubmatch(strings.TrimSpace(title))
	if m == nil {
		return raw
	}
	if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
		return n
	}
	if n := chineseSeasonNumber(m[1]); n > 0 {
		return n
	}
	return raw
}

// chineseSeasonNumber 解析一..九千九百九十九类的中文数字（季号够用）。
func chineseSeasonNumber(s string) int {
	digits := map[rune]int{'一': 1, '二': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9}
	units := map[rune]int{'十': 10, '百': 100, '千': 1000}
	total, current := 0, 0
	for _, r := range s {
		if d, ok := digits[r]; ok {
			current = d
		} else if u, ok := units[r]; ok {
			if current == 0 {
				current = 1
			}
			total += current * u
			current = 0
		} else {
			return 0
		}
	}
	return total + current
}

// releasedSeasonCount 数系列剧行里已上线季的行数，供相关行
// 「N季」显示。待上线/预约季的标志（2026-12-08 探针，聚宝仙盆
// S17、废土 S4 实测）：episode_cnt=0 且 sub_title_list 带「预计…
// 上线」/「…人预约」文案（解析为 OnlineText/ReserveText）；已上线
// 季集数 >0 且两文案皆空。Status 不可用——已上线与待上线行同为
// updating。季表缺号按实际行数算：聚宝仙盆无 S7 行、已上线
// 15 行、S17 待上线，显示 15（用户 2026-12-08 定）。
func releasedSeasonCount(seasons []model.Season) int {
	count := 0
	for _, s := range seasons {
		if s.EpisodeCount > 0 && s.OnlineText == "" && s.ReserveText == "" {
			count++
		}
	}
	return count
}

// dedupeRelatedByTitle 是 groupRelatedWorks 的降级路径：批量详情不可
// 用时才按标题去季尾缀归并。标题推断已知三处错位（见上），只作保底。
func dedupeRelatedByTitle(out []model.RelatedWork) []model.RelatedWork {
	// 季数与主路径同口径：只数已上线条目，预约壳不计。
	counts := map[string]int{}
	for _, w := range out {
		if w.Upcoming {
			continue
		}
		stem := dramaStem(w.Title, w.SeasonIndex)
		counts[stem]++
	}
	countOf := func(stem string) int { return counts[stem] }
	deduped := make([]model.RelatedWork, 0, len(out))
	pos := map[string]int{}
	for _, w := range out {
		stem := dramaStem(w.Title, w.SeasonIndex)
		if i, ok := pos[stem]; ok {
			cur := deduped[i]
			wIndex := effectiveRelatedSeasonIndex(w.Title, w.SeasonIndex)
			curIndex := effectiveRelatedSeasonIndex(cur.Title, cur.SeasonIndex)
			if wIndex > 0 && (curIndex <= 0 || wIndex < curIndex) {
				w.SeasonCount = countOf(stem)
				deduped[i] = w
			}
			continue
		}
		pos[stem] = len(deduped)
		w.SeasonCount = countOf(stem)
		deduped = append(deduped, w)
	}
	return deduped
}
