package sdk

import (
	"context"
	"fmt"
	"slices"
	"strings"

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
// RelatedDramas 的反查兜底，本方法保留作端点直读（端点将来
// 放数据时优先命中）。列表为空是正常结果而非错误。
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

// RelatedDramas 返回一部小说的改编短剧（小说页「相关短剧」区
// 的数据）。先直读 related_video 端点；端点匿名恒空（见
// RelatedVideo 注释），故兜底走反查：短剧详情匿名可读且带
// related_novel_book_id（短剧→小说方向是通的），于是以小说
// 标题搜索短剧、对候选批量取详情、只保留
// related_novel_book_id 与本书一致的——核对是精确等值，不是
// 标题模糊匹配。2026-12-05 修复：批量详情旧请求版式被服务端
// 空回，RelatedDramas 一步报错、整区消失（《废土黑作坊》用户
// 实报）；批量已换 V1 版式（见 SeriesBatchBody），且候选改为
// 扫 3 页搜索（第一页不稳定、主要改编常在第二页）。
// 2026-11-25 双例实证：《仙界闭关小能手》→
// 《聚宝仙盆之杂灵根才是真BOSS》季条目命中，同页其他候选被
// 正确滤除；《开局迎娶亡国女帝，系统激活！》→《乱世边军：
// 儒骨人屠》命中。同一合集（多季）只留搜索序最靠前的一条。
// 无改编时返回空列表，调用方据此整区不显示。
func (c *Client) RelatedDramas(ctx context.Context, bookID string) ([]model.RelatedVideo, error) {
	if direct, err := c.RelatedVideo(ctx, bookID); err == nil && len(direct) > 0 {
		return direct, nil
	}
	book, err := c.GetSeries(ctx, bookID)
	if err != nil {
		return nil, err
	}
	if book.Title == "" {
		return nil, nil
	}
	// 候选收集：搜索排序带随机性且第一页只有 3~4 条、还不稳定
	// （2026-12-05《废土黑作坊》实测：全名查询会把主要改编挤出
	// 候选集，而冒号前的主标题查询第一页就给全）。故两个查询
	// 都扫：全名 + 主标题（冒号前段），各扫 3 页，id 去重合并，
	// 上限 40 条；核对仍靠 related_novel_book_id 精确等值，候选
	// 宽一点不误伤。
	queries := []string{book.Title}
	if i := strings.IndexAny(book.Title, "：:"); i > 0 {
		if head := strings.TrimSpace(book.Title[:i]); head != "" && head != book.Title {
			queries = append(queries, head)
		}
	}
	ids := make([]string, 0, 24)
	seenID := map[string]bool{}
	for qi, q := range queries {
		pager := c.SearchPager(q, SearchOptions{})
		for pg := 0; pg < 3 && len(ids) < 40; pg++ {
			items, more, err := pager.Next(ctx)
			if err != nil {
				if qi == 0 && pg == 0 {
					return nil, err
				}
				break
			}
			for _, it := range items {
				if it.ID == "" || seenID[it.ID] {
					continue
				}
				seenID[it.ID] = true
				ids = append(ids, it.ID)
			}
			if !more {
				break
			}
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	details, err := c.GetSeriesBatch(ctx, ids)
	if err != nil {
		return nil, err
	}
	// 同一合集（多季）只出一张卡：代表取季号最小的一季（搜索序
	// 不稳定，先命中哪季全看运气——2026-12-05 实测同批候选里
	// 第三季排在第一季前面，卡面会误挂「第三季」）。季号相同时
	// 先到者胜；无合集的独立改编各自成卡。卡片顺序按代表在
	// 候选详情里的出现顺序。
	out := make([]model.RelatedVideo, 0, len(details))
	repAt := map[string]int{}     // albumID -> out 中代表卡的下标
	repSeason := map[string]int{} // albumID -> 已选代表的季号
	for _, d := range details {
		s := d.Series
		if s.RelatedNovelBookID != bookID {
			continue
		}
		sub := s.HeatText
		if s.EpisodeCount > 0 {
			sub = fmt.Sprintf("共%d集", s.EpisodeCount)
		}
		card := model.RelatedVideo{
			VideoVersionID: s.ID,
			Title:          s.Title,
			Cover:          s.CoverURL,
			SubTitle:       sub,
		}
		if s.RelatedAlbumID == "" {
			out = append(out, card)
			continue
		}
		if at, ok := repAt[s.RelatedAlbumID]; ok {
			// 已有代表：季号更小才替换（需要拿到已选代表的季号，
			// 另存一份）。
			if s.SeasonIndex > 0 && (repSeason[s.RelatedAlbumID] == 0 || s.SeasonIndex < repSeason[s.RelatedAlbumID]) {
				out[at] = card
				repSeason[s.RelatedAlbumID] = s.SeasonIndex
			}
			continue
		}
		repAt[s.RelatedAlbumID] = len(out)
		repSeason[s.RelatedAlbumID] = s.SeasonIndex
		out = append(out, card)
	}
	return out, nil
}
