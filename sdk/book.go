package sdk

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/internal/protocol/sign"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// 小说详情/目录/书评/章评（novel phase1）。端点匿名实测见
// docs/novel-phase1-probe.md。全部走 withNoncriticalIdentityGuard：
// 它们是阅读主链，但失败不应累计主身份异常、更不触发轮换——
// 身份守卫口径与 video_detail 一致（D-apis §1）。
// 日志统一 "novel <api> ..." 前缀，只记 id/计数/命中/耗时，
// 不记正文、评论原文、URL 或任何密钥材料，供真机回归对照。

// novelLogf 写一行小说链日志（logger 为空时无操作）。
func (c *Client) novelLogf(format string, args ...any) {
	if c.logger != nil {
		c.logger.Printf("novel "+format, args...)
	}
}

// novelGET 在已备好的身份快照上发一次签名 GET（DeviceQueryPairs +
// 业务对，SignGET），与 SeriesReviewSummary 同一构造口径。
func (c *Client) novelGET(ctx context.Context, p *DeviceProfile, path string, extra [][2]string) ([]byte, error) {
	pairs := append(protocol.DeviceQueryPairs(c.identity(p)), extra...)
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignGET(pairs, ticket, p.DeviceID, protocol.VersionName, nil)
	raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+path+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
	return raw, err
}

// novelCommentGET 是小说社区评论读（书评/章评/二三级回复）的签名
// GET：与 novelGET 同构造，但 query aid 呈现番茄小说的 1967 而非
// 红果 8662——服务端按 aid 决定资料可见性，8662 下每条 user_info
// 都被打码（user_name="用户"+uid 前 8 位、统一默认头像，个人主页
// 同样打码），1967 下同一批条目（id/顺序/赞/回复数不变）回真昵称
// 与真头像（2026-12-26《序列：吃神者》7346057588347259929 实测：
// 书评/章评/二级回复三处对照；x-ss-dp 头不影响，决定项是 query
// aid，头仍随 aid 对齐）。副作用：书评页 score_cnt/context 随之
// 是小说端点评口径（同书 225145/「22.5万人点评」，8662 下
// 57577/「5.8万人点评」），comment_cnt 两口径一致。短剧剧评摘要
// （SeriesReviewSummary，同路由）不走这里，仍 8662。
func (c *Client) novelCommentGET(ctx context.Context, p *DeviceProfile, path string, extra [][2]string) ([]byte, error) {
	pairs := append(protocol.NovelCommentQueryPairs(c.identity(p)), extra...)
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignGET(pairs, ticket, p.DeviceID, protocol.VersionName, nil)
	h := anonymousHeaders(c, p, ticket, headers)
	h["x-ss-dp"] = protocol.NovelAID
	raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+path+"?"+rawQuery, h, nil)
	return raw, err
}

// BookDetail 加载一本小说的详情本体（bookapi/detail/v1/）：
// 作者/字数/评分/首末章/关联有声书等。空响应归 ErrAnonymousLimited，
// 调用方应保留列表面已有字段降级展示，不要白屏。
func (c *Client) BookDetail(ctx context.Context, bookID string) (*model.BookDetail, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.BookDetail, error) {
		if !validID(bookID) {
			return nil, fmt.Errorf("invalid book ID")
		}
		start := c.clock()
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		raw, err := c.novelGET(ctx, p, protocol.PathBookDetail, [][2]string{{"book_id", bookID}})
		if err != nil {
			c.novelLogf("book_detail book=%s err=%v cost_ms=%d", bookID, err, c.clock().Sub(start).Milliseconds())
			return nil, err
		}
		detail, err := protocol.ParseBookDetail(raw)
		if errors.Is(err, protocol.ErrEmptyModel) {
			err = ErrAnonymousLimited
		}
		if err != nil {
			c.novelLogf("book_detail book=%s err=%v cost_ms=%d", bookID, err, c.clock().Sub(start).Milliseconds())
			return nil, err
		}
		c.novelLogf("book_detail book=%s chapters=%d words=%d score=%.1f cost_ms=%d",
			bookID, detail.SerialCount, detail.WordNumber, detail.Score, c.clock().Sub(start).Milliseconds())
		return detail, nil
	})
}

// BookAdaptations 加载一本小说的改编短剧/漫剧列表（阅读器
// 「更多改编」）：先 GET /reading/reader/book/recommend_data_plan/v1/
// ?book_id=…&source=5 取 show_type=376「关联作品」格的
// video_data（现行官方路径，source=reader 即 5）。但匿名实测
// （2026-12-25《序列：吃神者》7346057588347259929）该格只下发
// 12 部精选、has_more=false，offset/limit/count/source 6/7 均不
// 扩列，年番 8 季等不在内，用户对照官方账号面板明显缺数。
// 完整同 IP 清单在以任一改编剧为锚的 plan 547「相关作品」格
// （同日实测锚首部回 25 条含年番全季），故再以精选首部（已上线）
// 为锚拉 plan 547 并集去重（预约壳/虚拍由解析层排除），合并后
// 按播放量降序。plan 补拉失败不拖垮精选列表，降级返回精选。
// 无改编时服务端回 data.show=false，返回空列表而非错误。
func (c *Client) BookAdaptations(ctx context.Context, bookID string) ([]model.BookAdaptation, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) ([]model.BookAdaptation, error) {
		if !validID(bookID) {
			return nil, fmt.Errorf("invalid book ID")
		}
		start := c.clock()
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		raw, err := c.novelGET(ctx, p, protocol.PathBookRecommendDataPlan, [][2]string{
			{"book_id", bookID},
			{"source", "5"},
		})
		if err != nil {
			c.novelLogf("book_adaptations book=%s err=%v cost_ms=%d", bookID, err, c.clock().Sub(start).Milliseconds())
			return nil, err
		}
		out, err := protocol.ParseBookAdaptations(raw)
		if err != nil {
			c.novelLogf("book_adaptations book=%s err=%v cost_ms=%d", bookID, err, c.clock().Sub(start).Milliseconds())
			return nil, err
		}
		// plan 547 并集补全（见函数注释）：锚 = 精选里首部已上线
		// 改编；补拉/解析失败只降级精选，不报错。
		anchor := ""
		for _, a := range out {
			if a.EpisodeCount > 0 {
				anchor = a.SeriesID
				break
			}
		}
		if anchor != "" {
			if planRaw, perr := c.PlanRelatedRaw(ctx, anchor); perr == nil {
				if extra, perr := protocol.ParsePlanAdaptations(planRaw); perr == nil {
					seen := make(map[string]bool, len(out))
					for _, a := range out {
						seen[a.SeriesID] = true
					}
					for _, a := range extra {
						if !seen[a.SeriesID] {
							seen[a.SeriesID] = true
							out = append(out, a)
						}
					}
					sort.SliceStable(out, func(i, j int) bool {
						return out[i].PlayCount > out[j].PlayCount
					})
				}
			}
		}
		c.novelLogf("book_adaptations book=%s n=%d cost_ms=%d", bookID, len(out), c.clock().Sub(start).Milliseconds())
		return out, nil
	})
}

// BookDirectoryOptions 是目录增量校验参数：填上次落盘的三个 md5
// （BookDirectory 的 BookInfoMD5/CatalogMD5/ItemListMD5），命中的段
// 服务端不再下发（见 model.BookDirectory）。全空 = 全量拉取。
type BookDirectoryOptions struct {
	BookInfoMD5 string `json:"book_info_md5"`
	CatalogMD5  string `json:"catalog_md5"`
	ItemListMD5 string `json:"item_list_md5"`
}

// BookDirectory 加载整本章节目录（directory/all_items/v1/，
// need_version=true）：章节标题/字数/分卷/content_md5/version
// 一次下发，大书（2000+ 章约 700KB）调用方应落盘快照并带 md5
// 增量回传。目录拉取失败不得清阅读进度（调用方保留快照）。
func (c *Client) BookDirectory(ctx context.Context, bookID string, opts BookDirectoryOptions) (*model.BookDirectory, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.BookDirectory, error) {
		if !validID(bookID) {
			return nil, fmt.Errorf("invalid book ID")
		}
		start := c.clock()
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		pairs := [][2]string{{"book_id", bookID}, {"need_version", "true"}}
		if opts.BookInfoMD5 != "" {
			pairs = append(pairs, [2]string{"book_info_md5", opts.BookInfoMD5})
		}
		if opts.CatalogMD5 != "" {
			pairs = append(pairs, [2]string{"catalog_data_md5", opts.CatalogMD5})
		}
		if opts.ItemListMD5 != "" {
			pairs = append(pairs, [2]string{"item_data_list_md5", opts.ItemListMD5})
		}
		raw, err := c.novelGET(ctx, p, protocol.PathBookDirectory, pairs)
		if err != nil {
			c.novelLogf("book_directory book=%s err=%v cost_ms=%d", bookID, err, c.clock().Sub(start).Milliseconds())
			return nil, err
		}
		dir, err := protocol.ParseBookDirectory(raw)
		if errors.Is(err, protocol.ErrEmptyModel) {
			err = ErrAnonymousLimited
		}
		if err != nil {
			c.novelLogf("book_directory book=%s err=%v cost_ms=%d", bookID, err, c.clock().Sub(start).Milliseconds())
			return nil, err
		}
		c.novelLogf("book_directory book=%s chapters=%d volumes=%d hit_book=%v hit_catalog=%v hit_items=%v cost_ms=%d",
			bookID, len(dir.Chapters), len(dir.Volumes), dir.BookInfoHit, dir.CatalogHit, dir.ItemListHit,
			c.clock().Sub(start).Milliseconds())
		return dir, nil
	})
}

// ChapterSummaries 加载目录「详细（显示摘要）」模式的章节摘要
// （reader/item_summary/mget/v1/）：itemIDs 任意多，内部按官方
// CatalogAigcHelper 的 100 章/批串行分批（大书 2000+ 章即 20+
// 请求，调用方应只在用户切到详细模式时拉并缓存结果）。返回
// 顺序与请求无关、按 ItemID 对齐；IsReview 的摘要官方不展示。
// 任一批失败即整体报错（已拉批次丢弃），调用方降级回精简模式，
// 不得拿半份摘要冒充全量。空 itemIDs 返回空列表不发请求。
func (c *Client) ChapterSummaries(ctx context.Context, bookID string, itemIDs []string) ([]model.ChapterSummary, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) ([]model.ChapterSummary, error) {
		if !validID(bookID) {
			return nil, fmt.Errorf("invalid book ID")
		}
		ids := make([]string, 0, len(itemIDs))
		seen := make(map[string]bool, len(itemIDs))
		for _, id := range itemIDs {
			if id != "" && !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			return []model.ChapterSummary{}, nil
		}
		start := c.clock()
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]model.ChapterSummary, 0, len(ids))
		for i := 0; i < len(ids); i += 100 {
			batch := ids[i:min(i+100, len(ids))]
			raw, err := c.novelGET(ctx, p, protocol.PathChapterSummary, [][2]string{
				{"book_id", bookID},
				{"item_ids", strings.Join(batch, ",")},
			})
			if err != nil {
				c.novelLogf("chapter_summaries book=%s batch=%d err=%v cost_ms=%d",
					bookID, i/100, err, c.clock().Sub(start).Milliseconds())
				return nil, err
			}
			items, err := protocol.ParseChapterSummaries(raw)
			if err != nil {
				c.novelLogf("chapter_summaries book=%s batch=%d err=%v cost_ms=%d",
					bookID, i/100, err, c.clock().Sub(start).Milliseconds())
				return nil, err
			}
			out = append(out, items...)
		}
		c.novelLogf("chapter_summaries book=%s requested=%d got=%d cost_ms=%d",
			bookID, len(ids), len(out), c.clock().Sub(start).Milliseconds())
		return out, nil
	})
}

// NovelCommentOptions 是书评/章评一页请求。Offset 是上一页给出的
// NextOffset（首页 0）；Count <=0 时用 10。
type NovelCommentOptions struct {
	Offset int `json:"offset"`
	Count  int `json:"count"`
}

func (o NovelCommentOptions) normalized() (offset, count int) {
	offset = o.Offset
	if offset < 0 {
		offset = 0
	}
	count = o.Count
	if count <= 0 {
		count = 10
	}
	return offset, count
}

// NovelBookComments 加载一页小说书评（ugc/novel_comment/book/v1/，
// 详情页书评区）：条目带评分与回复预览，首页另带 ScoreCount 与
// 平台原文案 Context（小说端点评口径，见 novelCommentGET 的
// aid=1967 说明——8662 下昵称/头像全被服务端打码）。失败应降级
// 隐藏评论区，绝不阻断阅读。
func (c *Client) NovelBookComments(ctx context.Context, bookID string, opts NovelCommentOptions) (*model.NovelCommentPage, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.NovelCommentPage, error) {
		if !validID(bookID) {
			return nil, fmt.Errorf("invalid book ID")
		}
		return c.novelComments(ctx, "book", protocol.PathNovelCommentBook,
			[][2]string{{"book_id", bookID}}, bookID, "", opts)
	})
}

// NovelChapterComments 加载一页章节评论（ugc/novel_comment/item/v1/，
// 章末评论区）。分页口径同 NovelBookComments。
func (c *Client) NovelChapterComments(ctx context.Context, bookID, itemID string, opts NovelCommentOptions) (*model.NovelCommentPage, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.NovelCommentPage, error) {
		if !validID(bookID) || !validID(itemID) {
			return nil, fmt.Errorf("invalid book or item ID")
		}
		return c.novelComments(ctx, "item", protocol.PathNovelCommentItem,
			[][2]string{{"book_id", bookID}, {"item_id", itemID}}, bookID, itemID, opts)
	})
}

func (c *Client) novelComments(ctx context.Context, kind, path string, base [][2]string, bookID, itemID string, opts NovelCommentOptions) (*model.NovelCommentPage, error) {
	start := c.clock()
	p, err := c.ensureSearchGuest(ctx)
	if err != nil {
		return nil, err
	}
	offset, count := opts.normalized()
	pairs := append(append([][2]string{}, base...),
		[2]string{"offset", strconv.Itoa(offset)},
		[2]string{"count", strconv.Itoa(count)},
	)
	raw, err := c.novelCommentGET(ctx, p, path, pairs)
	if err != nil {
		c.novelLogf("novel_comment_%s book=%s item=%s offset=%d err=%v cost_ms=%d",
			kind, bookID, itemID, offset, err, c.clock().Sub(start).Milliseconds())
		return nil, err
	}
	page, err := protocol.ParseNovelCommentPage(raw)
	if err != nil {
		c.novelLogf("novel_comment_%s book=%s item=%s offset=%d err=%v cost_ms=%d",
			kind, bookID, itemID, offset, err, c.clock().Sub(start).Milliseconds())
		return nil, err
	}
	c.novelLogf("novel_comment_%s book=%s item=%s offset=%d items=%d total=%d has_more=%v next_offset=%d cost_ms=%d",
		kind, bookID, itemID, offset, len(page.Items), page.Total, page.HasMore, page.NextOffset,
		c.clock().Sub(start).Milliseconds())
	return page, nil
}

// NovelCommentReplyOptions 是二级/三级回复全量列表的一页请求。
// Offset 是上一页给出的 NextOffset（首页 0）；Count <=0 时用 20
// （服务端 50/页实测可取，热帖建议 50 减少往返）。ServiceID 取
// 父条目的 ServiceID（书评实测 2、章评 4），服务端必传、缺失回
// 101003；<=0 时按书评的 2 发送。
type NovelCommentReplyOptions struct {
	Offset    int `json:"offset"`
	Count     int `json:"count"`
	ServiceID int `json:"service_id"`
}

func (o NovelCommentReplyOptions) normalized() (offset, count, serviceID int) {
	offset = o.Offset
	if offset < 0 {
		offset = 0
	}
	count = o.Count
	if count <= 0 {
		count = 20
	}
	serviceID = o.ServiceID
	if serviceID <= 0 {
		serviceID = 2
	}
	return offset, count, serviceID
}

// NovelBookCommentReplies 加载一条书评的二级回复全量一页
// （ugc/novel_comment/book_detail/v1/，2026-12-25 匿名实测：
// 《序列：吃神者》一条 reply_count=110 的书评 50/页三页取全
// 110/110）。条目带 ReplyCount（下挂三级数）与 SubReplies 三级
// 预览（至多 10 条）。服务端热度序分页，顺序原样保留上游
// 不重排；跨页按返回先后拼接、只按 id 去重保留首次位置。
// commentID 是书评 id，opts.ServiceID 传该书评
// 条目的 ServiceID。
func (c *Client) NovelBookCommentReplies(ctx context.Context, bookID, commentID string, opts NovelCommentReplyOptions) (*model.NovelReplyPage, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.NovelReplyPage, error) {
		if !validID(bookID) || !validID(commentID) {
			return nil, fmt.Errorf("invalid book or comment ID")
		}
		return c.novelReplies(ctx, "book_comment_replies", protocol.PathNovelCommentBookDetail,
			[][2]string{{"book_id", bookID}, {"comment_id", commentID}},
			bookID, commentID, "", opts, protocol.ParseNovelCommentReplies)
	})
}

// NovelBookReplyReplies 加载一条二级回复下挂的三级回复全量一页
// （ugc/reply/book_detail/v1/，reply_id=二级 id 锚点；同日实测
// 一条 reply_cnt=117 的二级三页取全 117/117）。三级平铺一列、
// 服务端时间正序分页，顺序原样保留上游；互回靠条目的
// ReplyToReplyID 指认被回的那条（"0"=直接回锚点二级），被回者
// 昵称服务端不下发，按 id 在本列表与锚点条目里查。commentID 是
// 根书评 id，replyID 是二级回复 id。
func (c *Client) NovelBookReplyReplies(ctx context.Context, bookID, commentID, replyID string, opts NovelCommentReplyOptions) (*model.NovelReplyPage, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.NovelReplyPage, error) {
		if !validID(bookID) || !validID(commentID) || !validID(replyID) {
			return nil, fmt.Errorf("invalid book, comment or reply ID")
		}
		return c.novelReplies(ctx, "book_reply_replies", protocol.PathNovelReplyBookDetail,
			[][2]string{{"book_id", bookID}, {"comment_id", commentID},
				{"group_id", bookID}, {"reply_id", replyID}},
			bookID, commentID, replyID, opts, protocol.ParseNovelReplyReplies)
	})
}

func (c *Client) novelReplies(ctx context.Context, kind, path string, base [][2]string,
	bookID, commentID, replyID string, opts NovelCommentReplyOptions,
	parse func([]byte) (*model.NovelReplyPage, error)) (*model.NovelReplyPage, error) {
	start := c.clock()
	p, err := c.ensureSearchGuest(ctx)
	if err != nil {
		return nil, err
	}
	offset, count, serviceID := opts.normalized()
	pairs := append(append([][2]string{}, base...),
		[2]string{"offset", strconv.Itoa(offset)},
		[2]string{"count", strconv.Itoa(count)},
		[2]string{"service_id", strconv.Itoa(serviceID)},
	)
	raw, err := c.novelCommentGET(ctx, p, path, pairs)
	if err != nil {
		c.novelLogf("%s book=%s comment=%s reply=%s offset=%d err=%v cost_ms=%d",
			kind, bookID, commentID, replyID, offset, err, c.clock().Sub(start).Milliseconds())
		return nil, err
	}
	page, err := parse(raw)
	if err != nil {
		c.novelLogf("%s book=%s comment=%s reply=%s offset=%d err=%v cost_ms=%d",
			kind, bookID, commentID, replyID, offset, err, c.clock().Sub(start).Milliseconds())
		return nil, err
	}
	c.novelLogf("%s book=%s comment=%s reply=%s offset=%d items=%d total=%d has_more=%v next_offset=%d cost_ms=%d",
		kind, bookID, commentID, replyID, offset, len(page.Items), page.Total, page.HasMore,
		page.NextOffset, c.clock().Sub(start).Milliseconds())
	return page, nil
}
