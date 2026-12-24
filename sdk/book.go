package sdk

import (
	"context"
	"errors"
	"fmt"
	"strconv"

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
// 「更多改编」）：GET /reading/reader/book/recommend_data_plan/v1/
// ?book_id=…&source=5，取 show_type=376「关联作品」格的
// video_data。2026-12-25 匿名实测：《序列：吃神者》
// （7346057588347259929）回 12 部漫剧（封面/集数/评分齐全），
// 同书 related_video/v1/ 恒空、书籍详情无改编字段——本端点是
// 现行官方路径（BookDetailRepository.requestAdaptIp 同源，
// source=reader 即 5）。无改编时服务端回 data.show=false，
// 本方法返回空列表而非错误，调用方据此显示空态。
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
// 平台原文案 Context。失败应降级隐藏评论区，绝不阻断阅读。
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
	raw, err := c.novelGET(ctx, p, path, pairs)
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
