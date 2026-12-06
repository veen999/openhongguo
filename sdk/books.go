package sdk

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"sync"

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
	// 候选收集分轮进行。首轮按小说标题查（全名 + 冒号前主标题，
	// 各扫 3 页）：搜索排序带随机性且第一页只有 3~4 条、还不稳定
	// （2026-12-05《废土黑作坊》实测：全名查询会把主要改编挤出
	// 候选集，而主标题查询第一页就给全）。
	//
	// 但只按书名查有个结构性盲区（2026-12-06 用户实报
	// 《车越粉人越狠这榜一我当定了》）：同 IP 改编的剧名可以和
	// 书名几乎不沾边（本书实际有 6 个合集的改编，书名查询只够
	// 着 2 个；其余如《公路求生榜一说他要走到公路尽头》与书名
	// 只共「榜一」二字）。改编之间却共享品牌词干（都挂着
	// 「公路求生榜一说她要走到公路尽头」一类长词干），故首轮
	// 命中后以命中剧名为种子再扩展检索（全名 + 主标题，各扫
	// 2 页），新命中继续作种子，最多扩展 2 轮；某轮没有新合集
	// 就停。每轮新候选都过同一道精确等值核对，候选放宽不误伤。
	seenID := map[string]bool{}
	var hitOrder []string
	hitByID := map[string]*model.Series{}
	seenAlbum := map[string]bool{}

	// collect 并行收集候选：每个检索式一个 pager（页内仍串行翻页），
	// 检索式之间并发（上限 4——再高同一设备身份容易被平台限流）。
	// 结果按检索式顺序合并去重，capTotal 在合并时生效。
	// 同一组检索式跑两趟（sweeps=2）：平台搜索排序带随机性，第二趟
	// 是另一副牌面，能捞回第一趟被挤出候选窗的合集（2026-12-07
	// 用户真机实报：单趟只出 2 张卡且全程串行要 ~20s）。
	//
	// 时间预算（同日探针实测：单次搜索调用时延方差极大，慢页能到
	// 数十秒——串行翻页会被一页拖死）：全部收集阶段共享 20s 预算，
	// 单页调用再套 8s 超时，超时即放弃该检索式的后续页；已收集的
	// 候选照常进核对，慢只会少捞、不会拖垮整行。核对（check）走
	// 原始 ctx，不吃收集预算。
	collectCtx, stopCollect := context.WithTimeout(ctx, 25*time.Second)
	defer stopCollect()
	collect := func(queries []string, pages, capTotal, sweeps int) []string {
		var ids []string
		for sweep := 0; sweep < sweeps && len(seenID) < capTotal; sweep++ {
			perQuery := make([][]string, len(queries))
			var wg sync.WaitGroup
			sem := make(chan struct{}, 4)
			for qi, q := range queries {
				wg.Add(1)
				go func(qi int, q string) {
					defer wg.Done()
					sem <- struct{}{}
					defer func() { <-sem }()
					pager := c.SearchPager(q, SearchOptions{})
					var got []string
					for pg := 0; pg < pages; pg++ {
						pageCtx, cancelPage := context.WithTimeout(collectCtx, 8*time.Second)
						items, more, err := pager.Next(pageCtx)
						cancelPage()
						if err != nil {
							break
						}
						for _, it := range items {
							if it.ID != "" {
								got = append(got, it.ID)
							}
						}
						if !more {
							break
						}
					}
					perQuery[qi] = got
				}(qi, q)
			}
			wg.Wait()
			for _, got := range perQuery {
				for _, id := range got {
					if seenID[id] || len(seenID) >= capTotal {
						continue
					}
					seenID[id] = true
					ids = append(ids, id)
				}
			}
		}
		return ids
	}
	// check 把一批候选过批量详情 + 精确等值核对，返回本批新命中
	// 的剧（按详情序）。首轮的批量错误是致命的（整区靠它），
	// 扩展轮的错误由调用方吞掉（已有命中不受影响）。
	check := func(ids []string) ([]*model.Series, error) {
		if len(ids) == 0 {
			return nil, nil
		}
		// 批量详情按 10 个一包并发拉（上限 3 包）：GetSeriesBatch 内部
		// 是串行分包，候选一多核对本身就要十几秒（探针实测 34 个
		// 候选串行 9s）。按包序合并，结果顺序与串行一致。
		var chunks [][]string
		for start := 0; start < len(ids); start += 10 {
			chunks = append(chunks, ids[start:min(start+10, len(ids))])
		}
		perChunk := make([][]model.SeriesDetail, len(chunks))
		chunkErrs := make([]error, len(chunks))
		var wg sync.WaitGroup
		sem := make(chan struct{}, 3)
		for ci, chunk := range chunks {
			wg.Add(1)
			go func(ci int, chunk []string) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				perChunk[ci], chunkErrs[ci] = c.GetSeriesBatch(ctx, chunk)
			}(ci, chunk)
		}
		wg.Wait()
		var details []model.SeriesDetail
		for ci := range chunks {
			if chunkErrs[ci] != nil {
				return nil, chunkErrs[ci]
			}
			details = append(details, perChunk[ci]...)
		}
		var hits []*model.Series
		for _, d := range details {
			s := d.Series
			if s.RelatedNovelBookID != bookID {
				continue
			}
			if _, dup := hitByID[s.ID]; dup {
				continue
			}
			hitByID[s.ID] = s
			hitOrder = append(hitOrder, s.ID)
			hits = append(hits, s)
		}
		return hits, nil
	}

	ids := collect(titleQueries(book.Title), 2, 48, 2)
	if len(ids) == 0 {
		return nil, nil
	}
	hits, err := check(ids)
	if err != nil {
		return nil, err
	}
	for _, s := range hits {
		seenAlbum[s.RelatedAlbumID] = true
	}
	// 扩展轮：种子 = 上一轮新命中剧的标题（全名 + 主标题 + 词干），
	// 每轮最多取 6 部新命中作种子；全局候选上限 120。第一扩展轮
	// 同样跑两趟捞漏，第二轮单趟收尾。
	for round := 0; round < 2 && len(hits) > 0; round++ {
		var queries []string
		seenQ := map[string]bool{}
		for _, title := range seedTitles(hits) {
			for _, q := range titleQueries(title) {
				if !seenQ[q] {
					seenQ[q] = true
					queries = append(queries, q)
				}
			}
		}
		sweeps := 1
		if round == 0 {
			sweeps = 2
		}
		newIDs := collect(queries, 2, 120, sweeps)
		if len(newIDs) == 0 {
			break
		}
		newHits, err := check(newIDs)
		if err != nil || len(newHits) == 0 {
			break
		}
		freshAlbum := false
		for _, s := range newHits {
			if !seenAlbum[s.RelatedAlbumID] {
				seenAlbum[s.RelatedAlbumID] = true
				freshAlbum = true
			}
		}
		if !freshAlbum {
			break
		}
		hits = newHits
	}
	if len(hitOrder) == 0 {
		return nil, nil
	}
	// 同一合集（多季）只出一张卡：代表取季号最小的一季（搜索序
	// 不稳定，先命中哪季全看运气——2026-12-05 实测同批候选里
	// 第三季排在第一季前面，卡面会误挂「第三季」）。季号相同时
	// 先到者胜；无合集的独立改编各自成卡。卡片顺序按代表在
	// 候选详情里的出现顺序。
	out := make([]model.RelatedVideo, 0, len(hitOrder))
	repAt := map[string]int{}     // albumID -> out 中代表卡的下标
	repSeason := map[string]int{} // albumID -> 已选代表的季号
	for _, id := range hitOrder {
		s := hitByID[id]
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

// seedTitles 从一轮新命中里挑扩展检索的种子标题：每个合集只取
// 季号最小的一部的标题（同合集各季标题只差季号，重复搜无益），
// 无合集的各自入选；最多 6 个种子，控制扩展轮的请求量。
func seedTitles(hits []*model.Series) []string {
	best := map[string]*model.Series{}
	var order []string
	for _, s := range hits {
		key := s.RelatedAlbumID
		if key == "" {
			key = "single:" + s.ID
		}
		cur, ok := best[key]
		if !ok {
			best[key] = s
			order = append(order, key)
			continue
		}
		if s.SeasonIndex > 0 && (cur.SeasonIndex == 0 || s.SeasonIndex < cur.SeasonIndex) {
			best[key] = s
		}
	}
	titles := make([]string, 0, len(order))
	for _, key := range order {
		titles = append(titles, best[key].Title)
		if len(titles) >= 6 {
			break
		}
	}
	return titles
}

// titleQueries 给一个标题派生检索式：全名 + 冒号前主标题
// （主标题查询的排序与全名不同，主要改编常被全名查询挤出、
// 被主标题捞回——2026-12-05《废土黑作坊》实测）+ 词干（剥掉
// 「第X季/弹/部」「合集」与括号尾缀：同 IP 各季的剧名常只差
// 季尾缀，词干查询能把兄弟季一把捞回——2026-12-07 补）。
func titleQueries(title string) []string {
	queries := []string{title}
	seen := map[string]bool{title: true}
	add := func(q string) {
		if q != "" && !seen[q] {
			seen[q] = true
			queries = append(queries, q)
		}
	}
	if i := strings.IndexAny(title, "：:"); i > 0 {
		add(strings.TrimSpace(title[:i]))
	}
	add(titleStem(title))
	return queries
}

var seasonTailRe = regexp.MustCompile(`第[0-9一二三四五六七八九十百]+[季弹部]$`)

// titleStem 剥掉标题尾部的季号/合集/括号尾缀，得到同 IP 共享的
// 品牌词干。词干短于 4 个字时不用（太泛会灌爆候选集）。
func titleStem(title string) string {
	s := strings.TrimSpace(title)
	for {
		prev := s
		if strings.HasSuffix(s, "）") || strings.HasSuffix(s, ")") {
			if i := strings.LastIndexAny(s, "（("); i > 0 {
				s = strings.TrimSpace(s[:i])
			}
		}
		s = strings.TrimSuffix(s, "合集")
		if loc := seasonTailRe.FindStringIndex(s); loc != nil && loc[0] > 0 {
			s = strings.TrimSpace(s[:loc[0]])
		}
		if s == prev {
			break
		}
	}
	if len([]rune(s)) < 4 {
		return ""
	}
	return s
}
