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
	return withFreshDevice(ctx, c, false, func(ctx context.Context) (*model.CategoryPage, error) {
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
	return withFreshDevice(ctx, c, false, func(ctx context.Context) (*model.CategoryPage, error) {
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
// RelatedWorks 的 plan 接口（2026-12-07 起），本方法保留作
// 端点直读（端点将来放数据时优先命中）。列表为空是正常结果
// 而非错误。
func (c *Client) RelatedVideo(ctx context.Context, bookID string) ([]model.RelatedVideo, error) {
	return withFreshDevice(ctx, c, false, func(ctx context.Context) ([]model.RelatedVideo, error) {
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
	return withFreshDevice(ctx, c, false, func(ctx context.Context) ([]byte, error) {
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		return c.cellChangeRaw(ctx, p, cellID, planID)
	})
}

// planFromRaw 是 plan v74532 的原始 GET（from 参数化），供 PlanFromRaw
// 与 GuessYouLike 共用。
func (c *Client) planFromRaw(ctx context.Context, p *DeviceProfile, seriesID, from string) ([]byte, error) {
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
	return withFreshDevice(ctx, c, false, func(ctx context.Context) ([]byte, error) {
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
// 空值）。不带 plan_id、session_id（recommend 的 plan 响应里没有
// session_id，探针证实不传也能跑）。
func (c *Client) cellChangeGuessRaw(ctx context.Context, p *DeviceProfile, cellID, relatedBookID string, filterIDs []string) ([]byte, error) {
	pairs := append(protocol.DeviceQueryPairs(c.identity(p)),
		[2]string{"cell_id", cellID},
		[2]string{"offset", "0"},
		[2]string{"related_book_id", relatedBookID},
		[2]string{"filter_ids", strings.Join(filterIDs, ",")},
	)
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
	return withFreshDevice(ctx, c, false, func(ctx context.Context) ([]byte, error) {
		if cellID == "" {
			return nil, fmt.Errorf("empty cell ID")
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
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
	})
}

// guessYouLikeTimeout 是 GuessYouLike 一次调用的总预算：一次续拉 =
// plan（仅首轮）+ cell/change + 批量详情，设备被拒时
// withFreshDevice 还会整条重调最多 2 次；单次 HTTP 30s 超时只管单
// 请求，不管整条链。健康调用约 1s/轮（探针 probe-guess-v2.txt：
// cell/change 每轮 0.9–1.3s）；无总预算时，一次续拉能
// 在手机上拖几分钟，App 的 loadingMore 一直 true、尾部骨架一直转、
// 守卫拦住一切（2026-12-08 用户录屏：骨架 00:02→00:17 一直不消）。
// 30s 只砍病态调用。传输层用 NewRequestWithContext，ctx 到期会中断
// 在途请求，超时后整条调用返回错误，不留挂起的协程。
const guessYouLikeTimeout = 30 * time.Second

// guessSession 是 GuessYouLike 的分页会话：同一部剧的连续调用共享
// cell_id 与已见 series_id（filter_ids 靠它累积出新）；切到别的剧
// 即重开会话。只在 Client.guessMu 保护下读写；App 侧的 sdk 是进程
// 内单例（HongguoApp.sdk），会话在详情页的多次续拉之间保持。
type guessSession struct {
	seriesID string
	cellID   string
	seen     map[string]bool
	seenList []string
}

// GuessYouLike 返回详情页「猜你喜欢」区的一轮内容（新流，
// 2026-12-08 按用户文档改；2026-12-08 557 图文帖加回，混排）。
// 首轮：plan（from=detail_page_recommend）取 506 格——507 短剧与
// 557 图文帖按服务端原序混排（探针 probe-guess-posts.txt：废土首屏
// 6 剧 + 3 帖）；再 cell/change（related_book_id=当前剧、filter_ids=
// 首屏已见的 507 id）拉一轮新剧。续拉：复用会话的 cell_id，
// filter_ids 带上此前所有已见 id，服务端持续出新；帖子只在首轮
// 出现（cell/change 只回 507，557 只在 plan 首屏，整会话只拉一次）。
// 只返回本轮新出的内容（服务端已按 filter_ids 排除，SDK 再按 seen
// 拦一道）；池子耗尽时服务端反复回同一批，本函数返回空列表（不报错），
// 调用方按连续 0 新判耗尽。507 短剧直出（剧名、热度文案、评分、集数、
// 标签、.heic 封面），另附批量详情的 JPEG 封面作 .heic 解码失败时的
// 兜底；557 帖子标题/封面直出、正文按 skeleton 顺序、成员剧
// （series_card_id）批量换详情补标题/集数/封面（best-effort，失败
// 不影响主结果）。相关短剧（547）不受影响，仍走 RelatedWorks 的
// more_related plan。失败（plan/cell 换失败、无 506 格）返回 nil +
// err，不推进会话，App 的 2 秒重试会原样重发同一轮，不丢、不跳。
// 推荐位每次轮换，不缓存；作者/点赞数/评论数接口里没有，不返回。
// 会话推进只在整轮成功后发生，且推进后不再有网络调用——
// withFreshDevice 只在设备类错误时重调整条闭包，重调发生在推进
// 之前（plan/cell 换失败），故重试不会让已记入的内容丢出 feed。
// 并发调用切走了会话（另一部剧的详情页正在拉）时本批作废，返回
// 空列表、不记入：App 侧去重 + 0 新 streak 会兜住。
func (c *Client) GuessYouLike(ctx context.Context, seriesID string) (*model.GuessYouLike, error) {
	ctx, cancel := context.WithTimeout(ctx, guessYouLikeTimeout)
	defer cancel()
	return withFreshDevice(ctx, c, false, func(ctx context.Context) (*model.GuessYouLike, error) {
		if !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID %q", seriesID)
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		// 会话：同剧续拉复用 cell_id + filter_ids；切剧或首次调用
		// 先 plan 拿 506 格的混排与 cell_id。
		c.guessMu.Lock()
		fresh := c.guessSession == nil || c.guessSession.seriesID != seriesID
		var cellID string
		var filterIDs []string
		if !fresh {
			cellID = c.guessSession.cellID
			filterIDs = append([]string(nil), c.guessSession.seenList...)
		}
		c.guessMu.Unlock()
		var planDramas []model.GuessDrama
		var planPosts []model.GuessPost
		var planOrder []string
		if fresh {
			raw, err := c.planFromRaw(ctx, p, seriesID, "detail_page_recommend")
			if err != nil {
				return nil, err
			}
			mixed, err := protocol.ParsePlanGuessMixed(raw)
			if err != nil {
				return nil, err
			}
			if mixed.CellID == "" {
				return nil, fmt.Errorf("guess: no 506 cell in plan response")
			}
			cellID = mixed.CellID
			planDramas = mixed.Dramas
			planPosts = mixed.Posts
			planOrder = mixed.Order
			// 首屏的 507 已在眼前：cell/change 首轮就用它们当
			// filter_ids，只出新剧，不把同一批再回一遍（探针
			// probe-guess-posts.txt：filter=[] 时 cc 首轮 9 条里
			// 6 条与 plan 重合；带上 filter 后 0 重合）。
			for _, d := range planDramas {
				if d.SeriesID != "" {
					filterIDs = append(filterIDs, d.SeriesID)
				}
			}
		}
		ccRaw, err := c.cellChangeGuessRaw(ctx, p, cellID, seriesID, filterIDs)
		if err != nil {
			return nil, err
		}
		dramas, err := protocol.ParseCellChangeDramas(ccRaw)
		if err != nil {
			return nil, err
		}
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
			if details, err := c.GetSeriesBatch(ctx, batchIDs); err == nil {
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
						}
					}
					// 批量成功才剔掉没解析出来的成员（标题仍为空）：这种
					// id 不是可播的短剧（如下架/小说 id），留着会在卡片
					// 副标题（取首部标题）与详情页成员行里各占一个空行；
					// 批量本身失败时不动——免得一次瞬时失败把全部成员清掉。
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
		c.guessMu.Lock()
		defer c.guessMu.Unlock()
		sess := c.guessSession
		if fresh {
			// 整轮成功后才建会话：plan/cell 任一失败都还没建，
			// 重试重走 plan（可能轮换到另一批混排），不丢、不跳。
			// 并发调用已建了同剧会话时复用它（首屏内容仍按本轮
			// 的 plan 结果返回，去重在下面拦）。
			if sess == nil || sess.seriesID != seriesID {
				sess = &guessSession{seriesID: seriesID, cellID: cellID, seen: map[string]bool{}}
				c.guessSession = sess
			}
		}
		if sess == nil || sess.seriesID != seriesID || sess.cellID != cellID {
			return &model.GuessYouLike{}, nil
		}
		// 先记首屏的 507，再记本轮 cell/change 的 507：seen 决定
		// 下一轮的 filter_ids；两处都按 seen 拦一道。
		var newPlanDramas []model.GuessDrama
		for _, d := range planDramas {
			if d.SeriesID == "" || sess.seen[d.SeriesID] {
				continue
			}
			sess.seen[d.SeriesID] = true
			sess.seenList = append(sess.seenList, d.SeriesID)
			newPlanDramas = append(newPlanDramas, d)
		}
		var newCCDramas []model.GuessDrama
		for _, d := range dramas {
			if d.SeriesID == "" || sess.seen[d.SeriesID] {
				continue
			}
			sess.seen[d.SeriesID] = true
			sess.seenList = append(sess.seenList, d.SeriesID)
			newCCDramas = append(newCCDramas, d)
		}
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
			Dramas: append(newPlanDramas, newCCDramas...),
			Posts:  planPosts,
			Order:  order,
		}, nil
	})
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
	return withFreshDevice(ctx, c, false, func(ctx context.Context) ([]byte, error) {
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
	return withFreshDevice(ctx, c, false, func(ctx context.Context) ([]model.RelatedWork, error) {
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
// 平台认定的单季作品，各自成卡。季数是 Seasons() 的系列剧行——与
// 详情页选季同一份数据；单季作品（无合集 id 且详情说单季）直接记
// 1，不再多问一次。代表卡取季号最小的一张，顺序保持服务端原序。
//
// 标题推断已证实三处全错（用户 2026-12-07 实测，探针复核）：
//   - 灵葫芦修仙记与「灵葫芦修仙记第二季」是两个单季作品（详情
//     multi=false、无合集 id，各 1 季），标题去尾缀并成 2 季；
//   - 凡人仙葫计划一次只回 18 季，系列剧行实为 19 季；
//   - 车粉人狠 1–7 季的数字嵌在标题中间、聚宝仙盆灵界/仙界/神界
//     三篇同属一个合集（7652284790778891326，系列剧行 16 季），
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
	if err != nil {
		return dedupeRelatedByTitle(out)
	}
	byID := make(map[string]model.Series, len(details))
	for _, d := range details {
		if d.Series != nil {
			byID[d.Series.ID] = *d.Series
		}
	}
	// 季号以详情的为准（服务端正数），plan 的季号只作后备。
	seasonOf := func(w model.RelatedWork) int {
		if d, ok := byID[w.SeriesID]; ok && d.SeasonIndex > 0 {
			return d.SeasonIndex
		}
		return w.SeasonIndex
	}
	keyOf := func(w model.RelatedWork) string {
		if d, ok := byID[w.SeriesID]; ok && d.RelatedAlbumID != "" {
			return "album:" + d.RelatedAlbumID
		}
		return "single:" + w.SeriesID
	}
	deduped := make([]model.RelatedWork, 0, len(out))
	members := make([]int, 0, len(out))
	pos := map[string]int{}
	for _, w := range out {
		key := keyOf(w)
		if i, ok := pos[key]; ok {
			members[i]++
			if s := seasonOf(w); s > 0 && (seasonOf(deduped[i]) <= 0 || s < seasonOf(deduped[i])) {
				deduped[i] = w
			}
			continue
		}
		pos[key] = len(deduped)
		deduped = append(deduped, w)
		members = append(members, 1)
	}
	var wg sync.WaitGroup
	for i := range deduped {
		w := deduped[i]
		if d, ok := byID[w.SeriesID]; ok && d.RelatedAlbumID == "" && !d.IsMultiSeason {
			deduped[i].SeasonCount = 1
			continue
		}
		wg.Add(1)
		go func(i int, seriesID string, fallback int) {
			defer wg.Done()
			if al, err := c.Seasons(ctx, seriesID); err == nil && al.SeasonCount > 0 {
				deduped[i].SeasonCount = al.SeasonCount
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
// 调用方只按 id 查表，不依赖顺序；任一分块失败则整体失败。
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
	for r := range ch {
		if r.err != nil {
			return nil, r.err
		}
		out = append(out, r.details...)
	}
	return out, nil
}

// dedupeRelatedByTitle 是 groupRelatedWorks 的降级路径：批量详情不可
// 用时才按标题去季尾缀归并。标题推断已知三处错位（见上），只作保底。
func dedupeRelatedByTitle(out []model.RelatedWork) []model.RelatedWork {
	counts := map[string]int{}
	for _, w := range out {
		counts[dramaStem(w.Title, w.SeasonIndex)]++
	}
	deduped := make([]model.RelatedWork, 0, len(out))
	pos := map[string]int{}
	for _, w := range out {
		stem := dramaStem(w.Title, w.SeasonIndex)
		if i, ok := pos[stem]; ok {
			cur := deduped[i]
			if w.SeasonIndex > 0 && (cur.SeasonIndex <= 0 || w.SeasonIndex < cur.SeasonIndex) {
				w.SeasonCount = counts[stem]
				deduped[i] = w
			}
			continue
		}
		pos[stem] = len(deduped)
		w.SeasonCount = counts[stem]
		deduped = append(deduped, w)
	}
	return deduped
}
