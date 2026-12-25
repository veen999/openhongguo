// Package dispatch 把 SDK 的方法按名字和 JSON 参数调用，供各语言的绑定共用。
//
// Node.js（wasm）、Android 和 iOS 的绑定都只调用 Call：方法名沿用 JS 的
// 驼峰写法，参数是一个 JSON 数组，结果再编码成 JSON。错误用 Error 转成
// 带错误码的对象，各语言据此构造自己的异常类型。
package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/beilunyang/openhongguo/sdk"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// Config 是绑定传来的客户端设置（JSON），字段名与 Node.js 的 ClientOptions 一致。
type Config struct {
	APIOrigin          string `json:"apiOrigin"`
	RegisterOrigin     string `json:"registerOrigin"`
	DistributionOrigin string `json:"distributionOrigin"`
	RetryAttempts      int    `json:"retryAttempts"`
	// DeviceResets 已废弃并忽略：SDK 永不自动换匿名身份。
	DeviceResets *int         `json:"deviceResets"`
	Device       model.Device `json:"device"`
	// SignerURL、SignerToken 见 sdk.Options：设置后由 openhongguo-signer 签名。
	SignerURL   string `json:"signerUrl"`
	SignerToken string `json:"signerToken"`
}

// ParseConfig 解码 raw；raw 为空时返回零值。
func ParseConfig(raw string) (Config, error) {
	var cfg Config
	if raw == "" {
		return cfg, nil
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return cfg, fmt.Errorf("%w: %v", sdk.ErrInvalidOptions, err)
	}
	return cfg, nil
}

// Apply 把 cfg 填进 opts。
func (cfg Config) Apply(opts *sdk.Options) {
	opts.APIOrigin = cfg.APIOrigin
	opts.RegisterOrigin = cfg.RegisterOrigin
	opts.DistributionOrigin = cfg.DistributionOrigin
	opts.RetryAttempts = cfg.RetryAttempts
	opts.DeviceResets = cfg.DeviceResets
	opts.Device = cfg.Device
	opts.SignerURL = cfg.SignerURL
	opts.SignerToken = cfg.SignerToken
}

// method 是一个可按名字调用的 SDK 方法：args 是参数数组的各项。
type method func(ctx context.Context, c *sdk.Client, args []json.RawMessage) (any, error)

// playbackResult 是 resolvePlayback 的结果：加密剧集同时给出内容密钥，
// 因为 Playback 里的密钥材料不会序列化，绑定的另一端拿不到。密钥推导失败时，
// 仍然返回播放模型，并在 ContentKeyError 里说明原因。
type playbackResult struct {
	Playback        *model.Playback   `json:"playback"`
	ContentKey      *model.ContentKey `json:"contentKey,omitempty"`
	ContentKeyError map[string]any    `json:"contentKeyError,omitempty"`
}

// batchPlaybackResult 是 resolvePlaybackBatch 的结果：results 只含成功
// 解析的集，errors 逐集给出失败原因。
type batchPlaybackResult struct {
	Results map[string]playbackResult `json:"results"`
	Errors  map[string]map[string]any `json:"errors,omitempty"`
}

func toPlaybackResult(pb *model.Playback) playbackResult {
	if pb.Protected {
		key, kerr := sdk.ContentKey(pb)
		if kerr != nil {
			return playbackResult{Playback: pb, ContentKeyError: Error(kerr)}
		}
		return playbackResult{Playback: pb, ContentKey: &key}
	}
	return playbackResult{Playback: pb}
}

var methods = map[string]method{
	"discover": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var o sdk.DiscoverOptions
		if err := arg(a, 0, &o); err != nil {
			return nil, err
		}
		return c.Discover(ctx, o)
	},
	"search": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var q string
		var o sdk.SearchOptions
		if err := args2(a, &q, &o); err != nil {
			return nil, err
		}
		return c.Search(ctx, q, o)
	},
	"suggest": oneString(func(ctx context.Context, c *sdk.Client, s string) (any, error) { return c.Suggest(ctx, s) }),
	"hotSearch": func(ctx context.Context, c *sdk.Client, _ []json.RawMessage) (any, error) {
		return c.HotSearch(ctx)
	},
	"searchCues": func(ctx context.Context, c *sdk.Client, _ []json.RawMessage) (any, error) {
		return c.SearchCues(ctx)
	},
	"newReleases": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var q sdk.NewReleaseQuery
		if err := arg(a, 0, &q); err != nil {
			return nil, err
		}
		return c.NewReleases(ctx, q)
	},
	"upcoming": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var cursor string
		if err := arg(a, 0, &cursor); err != nil {
			return nil, err
		}
		return c.Upcoming(ctx, cursor)
	},
	"getSeries": oneString(func(ctx context.Context, c *sdk.Client, id string) (any, error) { return c.GetSeries(ctx, id) }),
	"getSeriesDetailV1": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var id string
		if err := arg(a, 0, &id); err != nil {
			return nil, err
		}
		return c.GetSeriesDetailV1(ctx, id)
	},
	"relatedVideo": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var id string
		if err := arg(a, 0, &id); err != nil {
			return nil, err
		}
		return c.RelatedVideo(ctx, id)
	},
	"relatedWorks": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var id string
		if err := arg(a, 0, &id); err != nil {
			return nil, err
		}
		return c.RelatedWorks(ctx, id)
	},
	"guessYouLike": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var id string
		if err := arg(a, 0, &id); err != nil {
			return nil, err
		}
		return c.GuessYouLike(ctx, id)
	},
	"resetGuessYouLike": func(ctx context.Context, c *sdk.Client, _ []json.RawMessage) (any, error) {
		c.ResetGuessYouLike()
		return nil, nil
	},
	"getSeriesBatch": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var ids []string
		if err := arg(a, 0, &ids); err != nil {
			return nil, err
		}
		return c.GetSeriesBatch(ctx, ids)
	},
	"listEpisodes": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var id string
		var o sdk.EpisodeOptions
		if err := args2(a, &id, &o); err != nil {
			return nil, err
		}
		return c.ListEpisodes(ctx, id, o)
	},
	"listDanmaku": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var series, episode string
		var o sdk.DanmakuOptions
		if err := args2(a, &series, &episode); err != nil {
			return nil, err
		}
		if err := arg(a, 2, &o); err != nil {
			return nil, err
		}
		return c.ListDanmaku(ctx, series, episode, o)
	},
	"seasons":         oneString(func(ctx context.Context, c *sdk.Client, id string) (any, error) { return c.Seasons(ctx, id) }),
	"seriesRecommend": oneString(func(ctx context.Context, c *sdk.Client, id string) (any, error) { return c.SeriesRecommend(ctx, id) }),
	"getAlbum": oneString(func(ctx context.Context, c *sdk.Client, id string) (any, error) {
		return c.GetAlbum(ctx, id, sdk.AlbumOptions{})
	}),
	"shortRank": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var q sdk.ShortRankQuery
		if err := arg(a, 0, &q); err != nil {
			return nil, err
		}
		return c.ShortRank(ctx, q)
	},
	"shortFilterPanel": oneString(func(ctx context.Context, c *sdk.Client, genre string) (any, error) {
		return c.ShortFilterPanel(ctx, genre)
	}),
	"shortFilter": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var q sdk.ShortFilterQuery
		if err := arg(a, 0, &q); err != nil {
			return nil, err
		}
		return c.ShortFilter(ctx, q)
	},
	"ranking": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var activity, list string
		if err := args2(a, &activity, &list); err != nil {
			return nil, err
		}
		return c.Ranking(ctx, activity, list)
	},
	"rankRows": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var cell string
		var offset int
		if err := args2(a, &cell, &offset); err != nil {
			return nil, err
		}
		return c.RankRows(ctx, cell, offset)
	},
	"rankGroups": func(ctx context.Context, c *sdk.Client, _ []json.RawMessage) (any, error) {
		return c.RankGroups(ctx)
	},
	"person": oneString(func(ctx context.Context, c *sdk.Client, id string) (any, error) { return c.Person(ctx, id) }),
	"personWorks": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var id, cursor string
		if err := args2(a, &id, &cursor); err != nil {
			return nil, err
		}
		return c.PersonWorks(ctx, id, cursor)
	},
	"commentList": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var episodeID, seriesID string
		var o sdk.CommentOptions
		if err := arg(a, 0, &episodeID); err != nil {
			return nil, err
		}
		if err := arg(a, 1, &seriesID); err != nil {
			return nil, err
		}
		if err := arg(a, 2, &o); err != nil {
			return nil, err
		}
		return c.CommentList(ctx, episodeID, seriesID, o)
	},
	"commentPanelList": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var episodeID, seriesID string
		var o sdk.PanelCommentOptions
		if err := arg(a, 0, &episodeID); err != nil {
			return nil, err
		}
		if err := arg(a, 1, &seriesID); err != nil {
			return nil, err
		}
		if err := arg(a, 2, &o); err != nil {
			return nil, err
		}
		return c.CommentPanelList(ctx, episodeID, seriesID, o)
	},
	"commentReplyList": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var commentID, episodeID, seriesID string
		var o sdk.ReplyCommentOptions
		if err := arg(a, 0, &commentID); err != nil {
			return nil, err
		}
		if err := arg(a, 1, &episodeID); err != nil {
			return nil, err
		}
		if err := arg(a, 2, &seriesID); err != nil {
			return nil, err
		}
		if err := arg(a, 3, &o); err != nil {
			return nil, err
		}
		return c.CommentReplyList(ctx, commentID, episodeID, seriesID, o)
	},
	"seriesReviews": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var seriesID string
		var o sdk.SeriesReviewOptions
		if err := arg(a, 0, &seriesID); err != nil {
			return nil, err
		}
		if err := arg(a, 1, &o); err != nil {
			return nil, err
		}
		return c.SeriesReviews(ctx, seriesID, o)
	},
	"seriesReviewReplies": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var commentID, seriesID string
		var o sdk.SeriesReviewReplyOptions
		if err := arg(a, 0, &commentID); err != nil {
			return nil, err
		}
		if err := arg(a, 1, &seriesID); err != nil {
			return nil, err
		}
		if err := arg(a, 2, &o); err != nil {
			return nil, err
		}
		return c.SeriesReviewReplies(ctx, commentID, seriesID, o)
	},
	"seriesReviewSummary": oneString(func(ctx context.Context, c *sdk.Client, id string) (any, error) {
		return c.SeriesReviewSummary(ctx, id)
	}),
	"categories": oneString(func(ctx context.Context, c *sdk.Client, id string) (any, error) { return c.Categories(ctx, id) }),
	"categoryLanding": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var id string
		var o sdk.LandingOptions
		if err := args2(a, &id, &o); err != nil {
			return nil, err
		}
		return c.CategoryLanding(ctx, id, o)
	},
	// 第二参可选 PlaybackOptions（{"for_download":true} 为下载取址；
	// {"speculative":true} 为预加载投机取址，单遍不轮换）；
	// 缺省与旧调用完全一致。
	"resolvePlayback": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var id string
		var opts sdk.PlaybackOptions
		if err := args2(a, &id, &opts); err != nil {
			return nil, err
		}
		pb, err := c.ResolvePlayback(ctx, id, opts)
		if errors.Is(err, sdk.ErrDRMProtected) && pb != nil {
			key, kerr := sdk.ContentKey(pb)
			if kerr != nil {
				return playbackResult{Playback: pb, ContentKeyError: Error(kerr)}, nil
			}
			return playbackResult{Playback: pb, ContentKey: &key}, nil
		}
		if err != nil {
			return nil, err
		}
		return playbackResult{Playback: pb}, nil
	},
	"setSigningMode": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var mode string
		if err := arg(a, 0, &mode); err != nil {
			return nil, err
		}
		c.SetSigningMode(mode)
		return nil, nil
	},
	"userConfirmSigningMode": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var mode string
		if err := arg(a, 0, &mode); err != nil {
			return nil, err
		}
		c.UserConfirmSigningMode(mode)
		return nil, nil
	},
	"setSigningModeAuto": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var mode string
		if err := arg(a, 0, &mode); err != nil {
			return nil, err
		}
		c.SetSigningModeAuto(mode)
		return nil, nil
	},
	"effectiveSigningMode": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		return c.EffectiveSigningMode(), nil
	},
	"probePlaybackChannels": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		return c.ProbePlaybackChannels(ctx), nil
	},
	"configSnapshot": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		return c.FetchConfigSnapshot(ctx)
	},
	"probeSigningMode": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var mode string
		if err := arg(a, 0, &mode); err != nil {
			return nil, err
		}
		return c.ProbeSigningMode(ctx, mode), nil
	},
	"resolvePlaybackBatch": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var ids []string
		var opts sdk.PlaybackOptions
		if err := args2(a, &ids, &opts); err != nil {
			return nil, err
		}
		pbs, errs := c.ResolvePlaybackBatchWithOptions(ctx, ids, opts)
		out := batchPlaybackResult{Results: make(map[string]playbackResult, len(pbs))}
		for id, pb := range pbs {
			out.Results[id] = toPlaybackResult(pb)
		}
		if len(errs) > 0 {
			out.Errors = make(map[string]map[string]any, len(errs))
			for id, e := range errs {
				out.Errors[id] = Error(e)
			}
		}
		return out, nil
	},
	"audioPlayback": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var bookID, itemID string
		var toneID int
		if err := arg(a, 0, &bookID); err != nil {
			return nil, err
		}
		if err := arg(a, 1, &itemID); err != nil {
			return nil, err
		}
		if len(a) > 2 {
			if err := arg(a, 2, &toneID); err != nil {
				return nil, err
			}
		}
		pb, err := c.AudioPlayback(ctx, bookID, itemID, toneID)
		if errors.Is(err, sdk.ErrDRMProtected) && pb != nil {
			key, kerr := sdk.ContentKey(pb)
			if kerr != nil {
				return playbackResult{Playback: pb, ContentKeyError: Error(kerr)}, nil
			}
			return playbackResult{Playback: pb, ContentKey: &key}, nil
		}
		if err != nil {
			return nil, err
		}
		return playbackResult{Playback: pb}, nil
	},
	"toneInfo": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var bookID string
		if err := arg(a, 0, &bookID); err != nil {
			return nil, err
		}
		return c.ToneInfo(ctx, bookID)
	},
	"chapterContent": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var bookID, itemID string
		if err := args2(a, &bookID, &itemID); err != nil {
			return nil, err
		}
		return c.ChapterContent(ctx, bookID, itemID)
	},
	"bookDetail": oneString(func(ctx context.Context, c *sdk.Client, id string) (any, error) {
		return c.BookDetail(ctx, id)
	}),
	"bookAdaptations": oneString(func(ctx context.Context, c *sdk.Client, id string) (any, error) {
		return c.BookAdaptations(ctx, id)
	}),
	"shareInfo": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var o sdk.ShareInfoOptions
		if err := arg(a, 0, &o); err != nil {
			return nil, err
		}
		return c.ShareInfo(ctx, o)
	},
	"bookDirectory": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var bookID string
		var o sdk.BookDirectoryOptions
		if err := args2(a, &bookID, &o); err != nil {
			return nil, err
		}
		return c.BookDirectory(ctx, bookID, o)
	},
	"chapterSummaries": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var bookID string
		var itemIDs []string
		if err := args2(a, &bookID, &itemIDs); err != nil {
			return nil, err
		}
		return c.ChapterSummaries(ctx, bookID, itemIDs)
	},
	"novelBookComments": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var bookID string
		var o sdk.NovelCommentOptions
		if err := args2(a, &bookID, &o); err != nil {
			return nil, err
		}
		return c.NovelBookComments(ctx, bookID, o)
	},
	"novelChapterComments": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var bookID, itemID string
		var o sdk.NovelCommentOptions
		if err := args2(a, &bookID, &itemID); err != nil {
			return nil, err
		}
		if err := arg(a, 2, &o); err != nil {
			return nil, err
		}
		return c.NovelChapterComments(ctx, bookID, itemID, o)
	},
	"novelBookCommentReplies": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var bookID, commentID string
		var o sdk.NovelCommentReplyOptions
		if err := args2(a, &bookID, &commentID); err != nil {
			return nil, err
		}
		if err := arg(a, 2, &o); err != nil {
			return nil, err
		}
		return c.NovelBookCommentReplies(ctx, bookID, commentID, o)
	},
	"novelBookReplyReplies": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var bookID, commentID, replyID string
		var o sdk.NovelCommentReplyOptions
		if err := arg(a, 0, &bookID); err != nil {
			return nil, err
		}
		if err := arg(a, 1, &commentID); err != nil {
			return nil, err
		}
		if err := arg(a, 2, &replyID); err != nil {
			return nil, err
		}
		if err := arg(a, 3, &o); err != nil {
			return nil, err
		}
		return c.NovelBookReplyReplies(ctx, bookID, commentID, replyID, o)
	},
	"resetDevice": func(ctx context.Context, c *sdk.Client, _ []json.RawMessage) (any, error) {
		return nil, c.ResetDevice(ctx)
	},
	"identityHealth": func(ctx context.Context, c *sdk.Client, _ []json.RawMessage) (any, error) {
		return c.IdentityHealth(ctx)
	},
	"setAutoRotateIdentity": func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var enabled bool
		if err := arg(a, 0, &enabled); err != nil {
			return nil, err
		}
		c.SetAutoRotateIdentity(enabled)
		return nil, nil
	},
}

// Methods 返回全部方法名，按字母排序。
func Methods() []string {
	names := make([]string, 0, len(methods))
	for n := range methods {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Call 调用名为 name 的方法，raw 是参数数组的 JSON（可以为空）。
// 结果可以直接编码成 JSON；ctx 取消时，进行中的请求随之取消。
func Call(ctx context.Context, c *sdk.Client, name, raw string) (any, error) {
	m, ok := methods[name]
	if !ok {
		return nil, fmt.Errorf("%w: unknown method %q", sdk.ErrInvalidOptions, name)
	}
	var a []json.RawMessage
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &a); err != nil {
			return nil, fmt.Errorf("%w: arguments: %v", sdk.ErrInvalidOptions, err)
		}
	}
	v, err := m(ctx, c, a)
	if err != nil && ctx.Err() != nil && !errors.Is(err, ctx.Err()) {
		// transport 不一定用 %w 包装取消的原因；ctx 已结束时以它为准。
		err = fmt.Errorf("%w: %v", ctx.Err(), err)
	}
	return v, err
}

// arg 把第 i 个参数解码到 v；参数缺省或为 null 时保留 v 的零值。
func arg(a []json.RawMessage, i int, v any) error {
	if i >= len(a) || string(a[i]) == "null" {
		return nil
	}
	if err := json.Unmarshal(a[i], v); err != nil {
		return fmt.Errorf("%w: argument %d: %v", sdk.ErrInvalidOptions, i+1, err)
	}
	return nil
}

func args2(a []json.RawMessage, v0, v1 any) error {
	if err := arg(a, 0, v0); err != nil {
		return err
	}
	return arg(a, 1, v1)
}

func oneString(f func(context.Context, *sdk.Client, string) (any, error)) method {
	return func(ctx context.Context, c *sdk.Client, a []json.RawMessage) (any, error) {
		var s string
		if err := arg(a, 0, &s); err != nil {
			return nil, err
		}
		return f(ctx, c, s)
	}
}

// ErrorCode 是绑定使用的一个错误码，以及它对应的错误。
type ErrorCode struct {
	Err  error
	Code string
}

// ErrorCodes 把 SDK 的哨兵错误映射成绑定使用的错误码，按匹配的先后排列。
// 文档生成器也读取它。
var ErrorCodes = []ErrorCode{
	// 取消排在最前：取消导致的失败可能同时包装了其他哨兵错误。
	{context.Canceled, "CANCELLED"},
	{sdk.ErrInvalidOptions, "INVALID_OPTIONS"},
	{sdk.ErrProfileNotFound, "PROFILE_NOT_FOUND"},
	{sdk.ErrSignerUnavailable, "SIGNER_UNAVAILABLE"},
	{sdk.ErrAuthenticationRequired, "AUTHENTICATION_REQUIRED"},
	{sdk.ErrNotProtected, "NOT_PROTECTED"},
	{sdk.ErrDRMProtected, "DRM_PROTECTED"},
	{sdk.ErrManualResetRecommended, "MANUAL_RESET_RECOMMENDED"},
	{sdk.ErrRegistrationBackoff, "REGISTRATION_BACKOFF"},
	{sdk.ErrAnonymousLimited, "ANONYMOUS_LIMITED"},
	{sdk.ErrNoPlayableStream, "NO_PLAYABLE_STREAM"},
	{sdk.ErrRateLimited, "RATE_LIMITED"},
	{sdk.ErrTransport, "TRANSPORT"},
	{sdk.ErrSignatureRejected, "SIGNATURE_REJECTED"},
	{sdk.ErrContentUnavailable, "CONTENT_UNAVAILABLE"},
	{sdk.ErrContentLocked, "CONTENT_LOCKED"},
	{sdk.ErrParamInvalid, "PARAM_INVALID"},
	{sdk.ErrChallengeRequired, "CHALLENGE_REQUIRED"},
	{sdk.ErrDeviceRejected, "DEVICE_REJECTED"},
	{sdk.ErrEndOfList, "END_OF_LIST"},
	{sdk.ErrAlbumUnavailable, "ALBUM_UNAVAILABLE"},
}

// Error 把 err 转成 {code, message, retryable, retryAfterMs}。
// 不对应任何哨兵错误时，code 是 "UNKNOWN"。
func Error(err error) map[string]any {
	code := "UNKNOWN"
	for _, e := range ErrorCodes {
		if errors.Is(err, e.Err) {
			code = e.Code
			break
		}
	}
	return map[string]any{
		"code":         code,
		"message":      err.Error(),
		"retryable":    sdk.Retryable(err),
		"retryAfterMs": sdk.RetryAfter(err, 0).Milliseconds(),
	}
}
