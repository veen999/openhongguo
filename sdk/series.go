package sdk

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/internal/protocol/sign"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// EpisodeOptions 选择一个分集页。游标不在第 1 阶段的范围内。
type EpisodeOptions struct {
	Cursor   string
	PageSize int
}

// GetSeries 加载一部短剧的详情。
func (c *Client) GetSeries(ctx context.Context, seriesID string) (*model.Series, error) {
	// 目录与播放共用同一身份（hongguoTV 口径）；详情失败不累计主身份异常。
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.Series, error) {
		series, _, err := c.seriesDetailOrMulti(ctx, seriesID)
		return series, err
	})
}

// seriesBatchSize 是一次批量请求查询的短剧数。服务端接受 20，
// 拒绝 30 并返回 100001（2026-10-24 实测）；取 10 可让响应保持在约 1 MB 以内。
const seriesBatchSize = 10

// GetSeriesBatch 加载多部短剧及其分集，按请求顺序返回。
// 服务端不认识的 ID 会被略去；重复的 ID 只查询一次。
//
// 播放器的 multi_video_detail 读取接口为每部短剧返回与 GetSeries 相同的结构；
// 更长的列表按 seriesBatchSize 分批请求。某一分块失败不丢弃其余
// 分块已取到的详情：返回部分结果（按请求顺序）与第一个分块错误，
// 调用方可用部分结果降级（猜你喜欢封面/成员补全、相关短剧分组）；
// 全部失败时结果为空、错误非空。
func (c *Client) GetSeriesBatch(ctx context.Context, seriesIDs []string) ([]model.SeriesDetail, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) ([]model.SeriesDetail, error) {
		var ids []string
		seen := map[string]bool{}
		for _, id := range seriesIDs {
			if !validID(id) {
				return nil, fmt.Errorf("invalid series ID %q", id)
			}
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		found := make(map[string]model.SeriesDetail, len(ids))
		var firstErr error
		for start := 0; start < len(ids); start += seriesBatchSize {
			if ctx.Err() != nil {
				if firstErr == nil {
					firstErr = ctx.Err()
				}
				break
			}
			chunk := ids[start:min(start+seriesBatchSize, len(ids))]
			body, err := protocol.SeriesBatchBody(chunk)
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			p, err := c.ensureGuest(ctx)
			if err != nil {
				// 身份拿不到时后续分块同样无从发请求，停在这里，
				// 已取到的部分照常返回。
				if firstErr == nil {
					firstErr = err
				}
				break
			}
			ticket := c.clock().UnixMilli()
			rawQuery, headers := sign.SignPOST(protocol.PathSeriesBatch, protocol.DeviceQueryPairs(c.identity(p)), ticket, p.DeviceID, protocol.VersionName, body, nil)
			raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+protocol.PathSeriesBatch+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), body)
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			got, err := protocol.ParseSeriesBatch(raw)
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			for id, d := range got {
				found[id] = d
			}
		}
		out := make([]model.SeriesDetail, 0, len(found))
		for _, id := range ids {
			if d, ok := found[id]; ok {
				out = append(out, d)
			}
		}
		return out, firstErr
	})
}

// GetSeriesDetailV1 加载单部短剧的全量详情（multi_video_detail
// 无场景段版式）：返回结构与 GetSeriesBatch 的单条一致（同一解
// 析器），但一次只查一部、响应含 video_relate_book 全量字段。
// 详情页优先走它；端点或签名形状被平台调整时调用方回退
// GetSeriesBatch 的 /player/ 版式。
func (c *Client) GetSeriesDetailV1(ctx context.Context, seriesID string) (*model.SeriesDetail, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.SeriesDetail, error) {
		if !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID %q", seriesID)
		}
		body, err := protocol.SeriesDetailV1Body(seriesID)
		if err != nil {
			return nil, err
		}
		p, err := c.ensureGuest(ctx)
		if err != nil {
			return nil, err
		}
		ticket := c.clock().UnixMilli()
		rawQuery, headers := sign.SignPOST(protocol.PathSeriesDetailV1, protocol.DeviceQueryPairs(c.identity(p)), ticket, p.DeviceID, protocol.VersionName, body, nil)
		raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+protocol.PathSeriesDetailV1+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), body)
		if err != nil {
			return nil, err
		}
		got, err := protocol.ParseSeriesBatch(raw)
		if err != nil {
			return nil, err
		}
		d, ok := got[seriesID]
		if !ok {
			return nil, ErrContentUnavailable
		}
		return &d, nil
	})
}

// ListEpisodes 加载一部短剧的分集列表。集数从 1 开始。
func (c *Client) ListEpisodes(ctx context.Context, seriesID string, opts EpisodeOptions) (*Page[model.Episode], error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*Page[model.Episode], error) {
		if opts.Cursor != "" || opts.PageSize < 0 {
			return nil, fmt.Errorf("episode pagination is not verified")
		}
		_, episodes, err := c.seriesDetailOrMulti(ctx, seriesID)
		if err != nil {
			return nil, err
		}
		if len(episodes) == 0 {
			return nil, ErrAnonymousLimited
		}
		return &Page[model.Episode]{Items: episodes}, nil
	})
}

// seriesDetailOrMulti 先走 video_detail；该端点对新身份/部分
// 出口会回 110001 device_rejected（目录形状与旧播放形状新
// 身份探针均复现，multi_video_detail 同身份立即给全集，见
// probe-registration-shape.txt）。被拒时同身份换路由走
// multi_video_detail 取详情+选集，绝不换身份；拒绝状态内存
// 冷却 30 分钟，冷却内直走 multi。multi 也失败时返回
// video_detail 的原始错误，供上层友好映射/手动重置引导。
func (c *Client) seriesDetailOrMulti(ctx context.Context, seriesID string) (*model.Series, []model.Episode, error) {
	if c.videoDetailDownUntilMs.Load() > c.clock().UnixMilli() {
		if series, episodes, err := c.multiSeriesDetail(ctx, seriesID); err == nil {
			return series, episodes, nil
		}
	}
	series, episodes, err := c.seriesDetail(ctx, seriesID)
	if err == nil {
		c.videoDetailDownUntilMs.Store(0)
		return series, episodes, nil
	}
	var codeErr *CodeError
	if !(errors.As(err, &codeErr) && codeErr.Code == 110001) && !errors.Is(err, ErrDeviceRejected) {
		return series, episodes, err
	}
	mSeries, mEpisodes, mErr := c.multiSeriesDetail(ctx, seriesID)
	if mErr != nil {
		return series, episodes, err
	}
	c.videoDetailDownUntilMs.Store(c.clock().Add(30 * time.Minute).UnixMilli())
	return mSeries, mEpisodes, nil
}

func (c *Client) multiSeriesDetail(ctx context.Context, seriesID string) (*model.Series, []model.Episode, error) {
	d, err := c.GetSeriesDetailV1(ctx, seriesID)
	if err != nil {
		return nil, nil, err
	}
	series, episodes := d.Series, d.Episodes
	if series != nil && series.ContentType == model.ContentAlbum && len(episodes) == 0 {
		if araw, aerr := c.albumRaw(ctx, seriesID); aerr == nil {
			if album, aeps, perr := protocol.ParseAlbumUGC(araw, seriesID); perr == nil && len(aeps) > 0 {
				episodes = aeps
				if series.EpisodeCount == 0 {
					series.EpisodeCount = len(aeps)
				}
				if series.Platform == model.PlatformUnknown {
					series.Platform = model.PlatformUGCVideo
				}
				if series.CoverURL == "" {
					series.CoverURL = album.CoverURL
				}
				if series.Description == "" {
					series.Description = album.Description
				}
			}
		}
	}
	c.noteEpisodeContentTypes(episodes)
	return series, episodes, nil
}

func (c *Client) seriesDetail(ctx context.Context, seriesID string) (*model.Series, []model.Episode, error) {
	if !validID(seriesID) {
		return nil, nil, fmt.Errorf("invalid series ID")
	}
	p, err := c.ensureGuest(ctx)
	if err != nil {
		return nil, nil, err
	}
	body, err := protocol.SeriesBody(seriesID)
	if err != nil {
		return nil, nil, err
	}
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignPOST(protocol.PathSeries, protocol.DeviceQueryPairs(c.identity(p)), ticket, p.DeviceID, protocol.VersionName, body, nil)
	raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+protocol.PathSeries+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), body)
	if err != nil {
		return nil, nil, err
	}
	series, episodes, err := protocol.ParseSeries(raw)
	if err != nil || series == nil {
		return series, episodes, err
	}
	// UGC 合集（content_type 1003）：video_detail 只回一个空壳
	// （episode_cnt=0、无分集），真正的分集在 album_detail 里，
	// 每项是一集单集 PUGC 剧。这里把分集并回来，让 GetSeries /
	// ListEpisodes 对合集和普通剧表现一致；合集专属请求失败时
	// 保持原样返回空壳，不连累普通详情。
	if series.ContentType == model.ContentAlbum && len(episodes) == 0 {
		if araw, aerr := c.albumRaw(ctx, seriesID); aerr == nil {
			if album, aeps, perr := protocol.ParseAlbumUGC(araw, seriesID); perr == nil && len(aeps) > 0 {
				episodes = aeps
				if series.EpisodeCount == 0 {
					series.EpisodeCount = len(aeps)
				}
				if series.Platform == model.PlatformUnknown {
					series.Platform = model.PlatformUGCVideo
				}
				if series.CoverURL == "" {
					series.CoverURL = album.CoverURL
				}
				if series.Description == "" {
					series.Description = album.Description
				}
			}
		}
	}
	c.noteEpisodeContentTypes(episodes)
	return series, episodes, nil
}

// AlbumOptions 留作选择合集界面之用。
type AlbumOptions struct{}

// albumRaw 拉取 album_detail 接口的原始响应（多季合集与 UGC 合集
// 共用同一接口、不同形态，分别由 ParseAlbum / ParseAlbumUGC 解析）。
func (c *Client) albumRaw(ctx context.Context, albumID string) ([]byte, error) {
	if !validID(albumID) {
		return nil, fmt.Errorf("invalid album ID")
	}
	p, err := c.ensureGuest(ctx)
	if err != nil {
		return nil, err
	}
	body, err := protocol.AlbumBody(albumID)
	if err != nil {
		return nil, err
	}
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignPOST(protocol.PathAlbum, protocol.DeviceQueryPairs(c.identity(p)), ticket, p.DeviceID, protocol.VersionName, body, nil)
	raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+protocol.PathAlbum+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), body)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// GetAlbum 加载一个合集（多季合集）及其各季。
//
// 路径和请求类来自对 APK 的观察：GetVideoAlbumDetailRequest 携带 albumId、
// seriesIds 和 needVideoDetailInfo；响应列出该合集的各季。
func (c *Client) GetAlbum(ctx context.Context, albumID string, _ AlbumOptions) (*model.Album, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.Album, error) {
		raw, err := c.albumRaw(ctx, albumID)
		if err != nil {
			return nil, err
		}
		return protocol.ParseAlbum(raw, albumID)
	})
}

// SeriesRecommend 加载一部短剧的相关推荐。
//
// 该界面没有专门的 RPC：客户端复用通用的 plan feed（GET
// /reading/bookapi/plan/v:version/），带上 from=select_panel_recommend 和
// scene=10，再取 show_type 为 160 的那个 cell。匿名时，
// 服务端返回一个通用的更多好剧 cell（show_type 401），其中的行不随该短剧而定，
// 每次调用都会变化，也不带 session id。
func (c *Client) SeriesRecommend(ctx context.Context, seriesID string) (*model.Recommend, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.Recommend, error) {
		if !validID(seriesID) {
			return nil, fmt.Errorf("invalid series ID")
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		ticket := c.clock().UnixMilli()
		session := randomUUID()
		rawQuery, headers := sign.SignGET(protocol.SignedPlanPairs(c.identity(p), seriesID, session), ticket, p.DeviceID, protocol.VersionName, nil)
		raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathPlan+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
		if err != nil {
			return nil, err
		}
		cells, err := protocol.ParsePlanCell(raw)
		if err != nil {
			return nil, err
		}

		for _, cell := range cells {
			if cell.ShowType == model.ShowTypeDetailRelatedVideo && len(cell.Items) > 0 {
				return &model.Recommend{CellTitle: cell.CellName, SessionID: cell.SessionID, Items: cell.Items}, nil
			}
		}
		// 匿名界面返回它自己的 cell 类型（实测：401 “更多好剧”），而不是 160，
		// 所以任何有内容的 cell 都是可用的结果。
		for _, cell := range cells {
			if len(cell.Items) > 0 {
				return &model.Recommend{CellTitle: cell.CellName, SessionID: cell.SessionID, Items: cell.Items}, nil
			}
		}
		return nil, ErrContentUnavailable
	})
}

// Seasons 列出多季短剧的全部季。
//
// 详情页的系列剧行列出所有季，包括即将上线的季。
// 没有其他季的作品在那里会得到 101116。读不到该行时，
// 本方法先退回合集接口（在所有抽样的合集上，它都以 101001 拒绝匿名读取），
// 再退回搜索：搜索基础标题，读取候选项的详情，
// 保留合集 id 相同的那些（服务端没有发布合集 id 时，保留基础标题相同的那些）。
// 结果按季序号排序。
func (c *Client) Seasons(ctx context.Context, seriesID string) (*model.Album, error) {
	return withIdentityGuard(ctx, c, false, func(ctx context.Context) (*model.Album, error) {
		series, err := c.GetSeries(ctx, seriesID)
		if err != nil {
			// 详情调用失败（video_detail 对老身份回 110001 是已知常态，
			// 见 protocol.Classify；手机上 2026-12-04/05 实报成片出现）：
			// 季表行（plan feed，详情/搜索等其它接口对同一身份照常返回 0）
			// 不需要详情调用，直接读行。行里自带季标题/集数/预告文案，
			// 够扫描与选季用；拿不到专辑 ID 与详情状态时留空，不冒充。
			// 否则一次详情拒绝就让整条季表作废——预告扫描几十次调用下来，
			// 只要详情端一抖，书架「即将上线」就被连根拔掉（2026-12-07 实报）。
			if seasons, rerr := c.seriesSeasons(ctx, seriesID); rerr == nil && len(seasons) > 0 {
				sortSeasons(seasons)
				title := ""
				for _, s := range seasons {
					if s.SeriesID == seriesID {
						title = seasonBaseTitle(s.Title)
						break
					}
				}
				if title == "" {
					title = seasonBaseTitle(seasons[0].Title)
				}
				return &model.Album{Title: title, SeasonCount: len(seasons), Seasons: seasons}, nil
			}
			return nil, err
		}
		if seasons, err := c.seriesSeasons(ctx, series.ID); err == nil && len(seasons) > 0 {
			seasons = ensureCurrentSeasonRow(seasons, series)
			sortSeasons(seasons)
			return &model.Album{
				ID: series.RelatedAlbumID, Title: seasonBaseTitle(series.Title),
				SeasonCount: len(seasons), Seasons: seasons,
			}, nil
		} else if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if series.RelatedAlbumID != "" {
			if album, err := c.GetAlbum(ctx, series.RelatedAlbumID, AlbumOptions{}); err == nil && len(album.Seasons) > 0 {
				return album, nil
			}
		}
		base := seasonBaseTitle(series.Title)
		out := &model.Album{ID: series.RelatedAlbumID, Title: base}
		if !series.IsMultiSeason && series.RelatedAlbumID == "" {
			// 单季作品只是与无关条目同名；去搜索会把相似条目误当成别的季。
			out.Seasons = []model.Season{{
				SeriesID: series.ID, Title: series.Title, Index: 1,
				CoverURL: series.CoverURL, EpisodeCount: series.EpisodeCount, Status: series.Status,
			}}
			out.SeasonCount = 1
			return out, nil
		}
		out.Seasons = append(out.Seasons, model.Season{
			SeriesID: series.ID, Title: series.Title, Index: series.SeasonIndex,
			CoverURL: series.CoverURL, EpisodeCount: series.EpisodeCount, Status: series.Status,
		})
		// 完整的长标题只会搜出被查询的那一季，
		// 所以查找同系列其他季时搜索一个短前缀，再保留基础标题匹配的行。
		query := base
		if runes := []rune(base); len(runes) > 6 {
			query = string(runes[:6])
		}
		page, err := c.Search(ctx, query, SearchOptions{PageSize: 20})
		if err != nil && !errors.Is(err, ErrAnonymousLimited) {
			return out, err
		}
		// 基础标题匹配的候选项最多取十个，一次批量读取。
		var candidates []string
		if page != nil {
			for _, item := range page.Items {
				if item.ID == series.ID || len(candidates) >= seriesBatchSize {
					continue
				}
				candBase := seasonBaseTitle(item.Title)
				if candBase != base && !strings.HasPrefix(candBase, base) && !strings.HasPrefix(base, candBase) {
					continue
				}
				candidates = append(candidates, item.ID)
			}
		}
		if len(candidates) > 0 {
			details, err := c.GetSeriesBatch(ctx, candidates)
			if err != nil && ctx.Err() != nil {
				return nil, ctx.Err()
			}
			for _, d := range details {
				detail := d.Series
				if series.RelatedAlbumID != "" && detail.RelatedAlbumID != series.RelatedAlbumID {
					continue
				}
				out.Seasons = append(out.Seasons, model.Season{
					SeriesID: detail.ID, Title: detail.Title, Index: detail.SeasonIndex,
					CoverURL: detail.CoverURL, EpisodeCount: detail.EpisodeCount, Status: detail.Status,
				})
			}
		}
		sortSeasons(out.Seasons)
		out.SeasonCount = len(out.Seasons)
		return out, nil
	})
}

// ensureCurrentSeasonRow 用详情对账季表里的当前季行：季表按锚点
// 降级——新季上线后以新季为锚只回上一季一行，连自己都不在行里
// （2026-12-10 探针实测《序列：吃神者3d版》Seasons(S5) 只回 S4）。
// 当前行在表里但集数为 0 时按详情回填并清预告文案；不在表里且
// 详情已上线时按详情合成一行。调用方随后 sortSeasons 排序。
func ensureCurrentSeasonRow(seasons []model.Season, series *model.Series) []model.Season {
	idx := effectiveRelatedSeasonIndex(series.Title, series.SeasonIndex)
	for i := range seasons {
		if seasons[i].SeriesID != series.ID {
			continue
		}
		seasons[i].Status = series.Status
		if seasons[i].Index <= 0 && idx > 0 {
			seasons[i].Index = idx
		}
		if series.EpisodeCount > 0 {
			if seasons[i].EpisodeCount <= 0 {
				seasons[i].EpisodeCount = series.EpisodeCount
			}
			seasons[i].OnlineText = ""
			seasons[i].ReserveText = ""
		}
		return seasons
	}
	if series.EpisodeCount > 0 && idx > 0 {
		seasons = append(seasons, model.Season{
			SeriesID: series.ID, Title: series.Title, Index: idx,
			CoverURL: series.CoverURL, EpisodeCount: series.EpisodeCount,
			Status: series.Status,
		})
	}
	return seasons
}

// seriesSeasons 读取详情页的系列剧行，即带 from=single_col_same_ip_series 的
// plan feed。
func (c *Client) seriesSeasons(ctx context.Context, seriesID string) ([]model.Season, error) {
	p, err := c.ensureSearchGuest(ctx)
	if err != nil {
		return nil, err
	}
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignGET(protocol.SignedSeasonPairs(c.identity(p), seriesID, randomUUID()), ticket, p.DeviceID, protocol.VersionName, nil)
	raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathPlan+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
	if err != nil {
		return nil, err
	}
	return protocol.ParseSeasons(raw)
}

func sortSeasons(seasons []model.Season) {
	sort.SliceStable(seasons, func(i, j int) bool {
		if seasons[i].Index != seasons[j].Index {
			return seasons[i].Index < seasons[j].Index
		}
		return seasons[i].SeriesID < seasons[j].SeriesID
	})
}

// seasonSuffix 匹配标题末尾的季标记。
var seasonSuffix = regexp.MustCompile(`(?s)\s*(第\s*[0-9一二三四五六七八九十百]+\s*[季部期]|[0-9]+)\s*$`)

// seasonBaseTitle 去掉标题末尾的季标记（“…第二季”、“…3”），
// 让同系列各季的标题共享一个可搜索的基础标题。
func seasonBaseTitle(title string) string {
	t := strings.TrimSpace(title)
	if t == "" {
		return t
	}
	if loc := seasonSuffix.FindStringIndex(t); loc != nil && loc[0] > 0 {
		t = strings.TrimSpace(t[:loc[0]])
	}
	return t
}
