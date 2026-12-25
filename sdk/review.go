package sdk

import (
	"context"
	"fmt"
	"strings"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/internal/protocol/sign"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// SeriesReviewOptions 是剧评流的一页请求。Cursor 是上一页给出的游标
// （首页为空，服务端原样回传）；Count 是每页条数（<=0 时用 10）；
// TagID 非空时按该筛选标签过滤（extra.filter_tag 里的 tag_id）。
type SeriesReviewOptions struct {
	Cursor string `json:"cursor"`
	Count  int    `json:"count"`
	TagID  string `json:"tag_id"`
}

// SeriesReviews 加载一页剧评（整部剧维度的带分评论）：与分集评论面板
// 是同一条 comment/list 路由的另一种请求形状——剧评页形状
// （group_type=Book、comment_source=NovelBookComment、server_channel=
// NovelPlayletCommentInnerList、comment_type=Book，参数形状 2026-12-05
// 匿名实测打通）。首页除评论条目外还带 AI 总结、筛选标签与可信分
// （见 model.SeriesReviewPage）。seriesID 是某一季的剧 id（book_id），
// 剧评按季独立。翻页把返回的 Cursor 填回继续调用，HasMore 为假即到底。
func (c *Client) SeriesReviews(ctx context.Context, seriesID string, opts SeriesReviewOptions) (*model.SeriesReviewPage, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.SeriesReviewPage, error) {
		if strings.TrimSpace(seriesID) == "" || strings.TrimSpace(seriesID) == "0" || !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID: series reviews need the real series ID as book_id")
		}
		body, err := protocol.SeriesReviewListBody(seriesID, opts.Cursor, opts.Count, opts.TagID)
		if err != nil {
			return nil, err
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		path := fmt.Sprintf(protocol.PathCommentList, seriesID)
		ticket := c.clock().UnixMilli()
		rawQuery, headers := sign.SignPOST(path, protocol.DeviceQueryPairs(c.identity(p)), ticket, p.DeviceID, protocol.VersionName, body, nil)
		raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+path+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), body)
		if err != nil {
			return nil, err
		}
		res, err := protocol.ParseSeriesReviewList(raw)
		if err != nil {
			return nil, err
		}
		page := res.Page
		return &page, nil
	})
}

// SeriesReviewReplyOptions 是剧评二级回复流的一页请求。
type SeriesReviewReplyOptions struct {
	Cursor string `json:"cursor"`
	Count  int    `json:"count"`
}

// SeriesReviewReplies 加载一条剧评的二级回复（剧评页点「全部 N 条
// 回复」展开时的请求）：专用 reply/list 路由、路径参数为父剧评 id，
// body 是剧评形状（comment_source=NovelBookReply=501、server_channel=34、
// comment_type=Book、group_id/book_id=剧 id、ref_comment_id=父剧评 id；
// 2026-12-05 匿名实测）。响应形状与分集回复流相同，复用其解析；
// 条目复用面板条目模型。翻页把返回的 Cursor 填回继续调用。
//
// 三级回复：commentID 传一条二级回复的 id 再调本方法即得其下挂
// 三级全量（平铺一列，互回靠 ReplyToReplyID 指认、
// ReplyToNickname 是被回者；2026-12-25 实测锚点 reply_count=16
// 一页取全 16/16）。二级条目的 ReplyCount 是其三级数，>0 才有
// 三级可展开。Total 是二级+三级合计（实测 97=37 二级+60 三级），
// 不是本层条数，勿拿它当二级总数。顺序原样保留上游（服务端
// 最新/热度优先，小页热度混排并与后续页重叠），不按时间重排；
// 跨页拼全量按返回先后拼接、只按 id 去重保留首次位置。逐页
// 反转会分块倒挂、全局反转也不等于时间正序，都不做。Count 建议 50
// 一页取全常见热帖，减少混排重叠面。
func (c *Client) SeriesReviewReplies(ctx context.Context, commentID, seriesID string, opts SeriesReviewReplyOptions) (*model.CommentPanelPage, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.CommentPanelPage, error) {
		if !validID(commentID) {
			return nil, fmt.Errorf("invalid comment ID")
		}
		if strings.TrimSpace(seriesID) == "" || strings.TrimSpace(seriesID) == "0" || !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID: series review replies need the real series ID as book_id")
		}
		body, err := protocol.SeriesReviewReplyBody(commentID, seriesID, opts.Cursor, opts.Count)
		if err != nil {
			return nil, err
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		path := fmt.Sprintf(protocol.PathCommentReplyList, commentID)
		ticket := c.clock().UnixMilli()
		rawQuery, headers := sign.SignPOST(path, protocol.DeviceQueryPairs(c.identity(p)), ticket, p.DeviceID, protocol.VersionName, body, nil)
		raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+path+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), body)
		if err != nil {
			return nil, err
		}
		res, err := protocol.ParseReplyList(raw)
		if err != nil {
			return nil, err
		}
		return &model.CommentPanelPage{
			Items:   res.Items,
			Cursor:  res.Cursor,
			HasMore: res.HasMore,
			Total:   res.Total,
		}, nil
	})
}

// SeriesReviewSummary 加载详情页剧评入口行的摘要（旧版 book 剧评接口
// 的平台原文文案与首条剧评）：Context 形如「114人点评」，是平台自己
// 的计数口径；整页剧评走 SeriesReviews，两条流的计数口径不同是平台
// 本身如此。无剧评的剧 Context/计数为空、HasFirst 为假，调用方据此
// 不显示入口行。2026-12-04/05 匿名实测。
func (c *Client) SeriesReviewSummary(ctx context.Context, seriesID string) (*model.SeriesReviewSummary, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.SeriesReviewSummary, error) {
		if strings.TrimSpace(seriesID) == "" || strings.TrimSpace(seriesID) == "0" || !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID: series review summary needs the real series ID as book_id")
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		pairs := append(protocol.DeviceQueryPairs(c.identity(p)),
			[2]string{"book_id", seriesID},
			[2]string{"series_id", seriesID},
			[2]string{"offset", "0"},
			[2]string{"count", "10"},
			[2]string{"sort_type", "1"},
			[2]string{"comment_type", "6"},
		)
		ticket := c.clock().UnixMilli()
		rawQuery, headers := sign.SignGET(pairs, ticket, p.DeviceID, protocol.VersionName, nil)
		raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathSeriesReviewSummary+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
		if err != nil {
			return nil, err
		}
		return protocol.ParseSeriesReviewSummary(raw)
	})
}
