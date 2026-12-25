package protocol

// Public application constants observed on com.phoenix.read 7.4.5.16.
// They are app identity, not a copied device credential.
const (
	Package     = "com.phoenix.read"
	VersionName = "7.4.5.16"
	VersionCode = "74516"
	AID         = "8662"
	// NovelAID is the TomatoNovel app id (official AppID enum:
	// TomatoNovel=1967, Hongguo=8662). The novel-community UGC
	// reads (ugc/novel_comment/*, ugc/reply/*) key profile
	// visibility on the query aid: under 8662 every reviewer is
	// masked server-side (user_name="用户"+uid 前 8 位、统一默认
	// 头像，2026-12-26《序列：吃神者》实测书评/章评/二级回复
	// 全打码，个人主页同样打码）, under 1967 the same comment
	// ids/order/counts come back with the real nickname/avatar.
	// Only those novel-comment reads present NovelAID; everything
	// else (incl. the series-review summary on the same legacy
	// route) stays on AID.
	NovelAID       = "1967"
	AppName        = "novelread"
	DevicePlatform = "android"

	// APIHost is the host the captured client sends every /reading/ and
	// /novel/ request to (1508 of 1508, 2026-10-24). reading.snssdk.com
	// answers the same reads but 404s the distribution and activity families.
	APIHost = "api5-normal-sinfonlinea.fqnovel.com"
	// APIHostB is the alternate API host the shipped client also uses;
	// the multi playback endpoints were observed answering there
	// (2026-11-10).
	APIHostB = "api5-normal-sinfonlineb.fqnovel.com"
	// The multi playback channels keep the per-channel version profiles
	// the shipped client generations used when they were introduced:
	// the player multi channel presents 7.4.3.32, the video_tab multi
	// channel 7.3.9.32, while the app as a whole presents VersionName.
	PlaybackVersionName = "7.4.3.32"
	PlaybackVersionCode = "74332"
	TabVersionName      = "7.3.9.32"
	TabVersionCode      = "73932"
	// RegisterHost is the doc §5 captured registration host
	// (log5-applog-lq.fqnovel.com), retained unused with the doc
	// registration builder for rollback/probe comparison: sandbox
	// probe 2026-12-15 showed a doc-registered identity (lq host,
	// 74732 header, OAID object) empty on the PLAYER channel
	// where a TV-registered identity (RegisterHostLF, 74332
	// header, no OAID) issued at t0, so live registration follows
	// the TV wire shape on RegisterHostLF. The official
	// UrlConfig.CHINA host log.snssdk.com is kept below as the
	// alternate.
	RegisterHost = "log5-applog-lq.fqnovel.com"
	// RegisterHostOfficial is the official UrlConfig.CHINA
	// registration host, kept as the alternate.
	RegisterHostOfficial = "log.snssdk.com"

	PathDiscover   = "/reading/bookapi/bookmall/tab/v"
	PathCellChange = "/reading/bookapi/bookmall/cell/change/v"
	PathSearch     = "/reading/bookapi/search/tab/v"
	PathSeries     = "/novel/player/video_detail/v1/"
	// PathSeriesBatch is the batch detail read (multi_video_detail).
	// It used to carry the player scene segment (observed 2026-10-24),
	// but by 2026-12-05 that shape is answered with an empty 200 body
	// while the scene-less V1 shape (same as PathSeriesDetailV1)
	// serves comma-joined multi-id requests normally — probed live:
	// Batch[4] returns full details incl. video_relate_book. The two
	// constants now name the same path; the batch body follows the
	// V1 flavour (see SeriesBatchBody).
	PathSeriesBatch = "/novel/player/multi_video_detail/v1/"
	// PathSeriesDetailV1 是 multi_video_detail 的无场景段版式
	// （2026-11-25 探针实证：全量详情含 video_relate_book，签名
	// 家族与 /player/ 版同源）。详情页优先走它，失败回退批量版。
	PathSeriesDetailV1 = "/novel/player/multi_video_detail/v1/"
	// PathRelatedVideo 是小说侧「相关短剧」读取（reader 家族）：
	// 给小说 book_id，返回改编短剧的版本列表（小说→短剧方向，
	// 与详情页 video_relate_book 的短剧→小说方向互补）。
	PathRelatedVideo = "/reading/reader/related_video/v1/"
	// 上游 AB 配置面（2026-11-25 探针实证，匿名目录身份可拉）：
	// ab_result 的 data 即开关表本体；continue_watch_ab 给续看
	// 分组；ugc/ab/config 是另一配置源（默认组）；switch/info
	// 给个人化开关。官方读取点见 sdk/config.go 文件头注。
	PathABResult        = "/reading/bookapi/video_tab/ab_result/v1/"
	PathContinueWatchAB = "/reading/bookapi/video_tab/continue_watch_ab/v1/"
	PathUGCABConfig     = "/reading/ugc/ab/config/v1/"
	PathSwitchInfo      = "/reading/user/switch/info"
	PathPlayback        = "/novel/player/video_model/v1/"
	// PathPlaybackMulti is the player channel's batch model read
	// (seriessdk mGetVideoModel; one episode per call here). Since
	// 2026-11-10 it is the player-side issuance path that still answers
	// anonymous requests; the singular read returns empty.
	PathPlaybackMulti = "/novel/player/multi_video_model/v1/"
	// PathPlaybackMobileV5 is the mobile v5 playback model read the
	// official client (metasec v04.10.03) switched to on 2026-11-16,
	// when the platform retired the previous playback chains: POST,
	// gzipped body, signed with only x-khronos / x-helios / x-medusa
	// under the v5 tables (see sign.SignPlaybackV5). The model sits at
	// data["1004"][episode].video_model in the response.
	PathPlaybackMobileV5 = "/novel/player/multi_video_model/player/v1"
	// PlaybackV041003VersionCode / Name 是 v04.10.03 档（player/v1 通道
	// 与新版 v5 信封 medusa）配套的客户端画像版本，与 PlaybackV5Pairs
	// 的 7.4.3.32 档分开：两个档的查询画像、body 与签名常量成套使用，
	// 不可混搭。
	PlaybackV041003VersionCode = "74532"
	PlaybackV041003VersionName = "7.4.5.32"
	// PathPlaybackMultiV2Fmt is the seriessdk V2 batch model read: the
	// dr_scene rides in the path (and again in the body's dr_scene).
	PathPlaybackMultiV2Fmt = "/novel/player/multi_video_model/%s/v1/"
	// PathVideoTabMulti is the reading-side batch model read
	// (BookApiService.mGetVideoModel, added in the 7.4.x client
	// generation); it shares GetVideoModelRequest with the singular
	// tab read.
	PathVideoTabMulti = "/reading/bookapi/video_tab/multi_video_model/v1/"
	// PathAudioPlayInfo is the audiobook chapter model read
	// (reader-side, guest-issued per chapter; verified 2026-11-06).
	PathAudioPlayInfo = "/reading/reader/audio/playinfo/"
	// PathAudioToneInfo lists an audiobook's tones and its related novel.
	PathAudioToneInfo = "/reading/bookapi/audio/toneinfo/"
	// PathRegisterKey binds a novel content key to the guest identity
	// (one POST per identity; see crypt.go).
	PathRegisterKey = "/reading/crypt/registerkey"
	// PathReaderFull is the novel chapter content read (encrypted until
	// the identity has registered a content key).
	PathReaderFull = "/reading/reader/full/v"
	// PathVideoTabModel is the reading-side video tab model read
	// (BookApiService.getVideoModel). Its anonymous issuance is independent
	// of the player channel's one-model-per-device trial: the same guest
	// identity can fetch many episodes here (verified 2026-11-06).
	PathVideoTabModel   = "/reading/bookapi/video_tab/video_model/v"
	PathAlbum           = "/novel/player/album_detail/v1/"
	PathSuggest         = "/reading/bookapi/search/suggest/v1/"
	PathCue             = "/reading/bookapi/search/cue/v1/"
	PathCategory        = "/reading/bookapi/new_category/front/v1/"
	PathCategoryLanding = "/reading/bookapi/new_category/landing/v1/"
	PathRank            = "/reading/ugc/rank_book/get/v1/"
	PathPlan            = "/reading/bookapi/plan/v1/"
	PathRankActivity    = "/novel/reading/activity_api/get_rank_activity/v1/"
	PathRankCells       = "/reading/bookapi/bookmall/cell/change/v1/"
	// PathSubscribeList serves the 上新 calendar (tab_type 5); PathProfile
	// and PathUserWorks a person's page and their works (observed 2026-10-24).
	PathSubscribeList = "/reading/user/subscribe/list/v1/"
	PathProfile       = "/reading/user/profile/get/v1/"
	PathUserWorks     = "/novel/commentapi/user/profile/%s/v1"
	// PathCommentList is the commentapi stream behind a video's comments
	// and danmaku (comment_type 20); observed 2026-11-05.
	PathCommentList = "/novel/commentapi/comment/list/%s/v1/"
	// PathDanmaku is the comment list the player's 弹幕 layer reads; %s is
	// the episode id (observed 2026-11-11). 与 PathCommentList 同一路由。
	PathDanmaku = "/novel/commentapi/comment/list/%s/v1/"
	// PathCommentReplyList is the reply （二级评论） stream behind one
	// comment; %s is the parent comment id. Route string read from the
	// official APK's RPC stub (classes10.dex: "POST /novel/commentapi/
	// reply/list/:comment_id/v1/"), live-verified 2026-11-22.
	PathCommentReplyList = "/novel/commentapi/reply/list/%s/v1/"
	// PathSeriesReviewSummary is the legacy UGC book-review endpoint
	// behind the detail page's review entry row (people-count context
	// string + first review). The full review page rides PathCommentList
	// with the book-shaped body instead (see SeriesReviewListBody);
	// live-verified anonymously 2026-12-04/05.
	PathSeriesReviewSummary = "/reading/ugc/novel_comment/book/v1/"
	// PathBookDetail is the novel detail body (bookapi/detail/v1/,
	// anonymous code=0 verified 2026-12-20 and 2026-12-23; book_id
	// alone suffices).
	PathBookDetail = "/reading/bookapi/detail/v1/"
	// PathBookDirectory is the whole-book chapter directory
	// (directory/all_items/v1/ with need_version=true; the three
	// field_cache_status md5s echo back as book_info_md5 /
	// catalog_data_md5 / item_data_list_md5 and hit segments come
	// back null — verified 2026-12-23).
	PathBookDirectory = "/reading/bookapi/directory/all_items/v1/"
	// PathChapterSummary 是目录「详细（显示摘要）」的章节摘要
	// 批量端点（reader/item_summary/mget/v1/，参数 book_id +
	// item_ids 逗号拼接，官方 100 章/批；2026-12-26 匿名实测
	// code=0，data.summary_item_data[]={item_id,summary,is_review}）。
	PathChapterSummary = "/reading/reader/item_summary/mget/v1/"
	// PathBookRecommendDataPlan 是阅读器「更多改编」/详情改编区的
	// 关联作品 plan（reader/book/recommend_data_plan/v1/，参数
	// book_id + source；source=5 为阅读器 more_genre 面，响应带
	// more_genre_* 字段，show_type=376「关联作品」格的 video_data
	// 即改编短剧/漫剧、book_data 为有声版；2026-12-25 匿名实测
	// 《序列：吃神者》12 部漫剧。related_video/v1/ 同书恒空，
	// 本端点是现行官方路径，见 BookDetailRepository.requestAdaptIp）。
	PathBookRecommendDataPlan = "/reading/reader/book/recommend_data_plan/v1/"
	// PathShareInfo 是官方分享载荷端点（user/share/info/v1/）：
	// share_type（0 小说/1 有声/7 短剧）+ group_id 为核，短剧
	// 另带 album_id/current_chapter_id/first_chapter_id/entrance/
	// share_timestamp。服务端现生成 share_url/short_url/
	// clipboard_text/book_info，详情接口不下发。
	PathShareInfo = "/reading/user/share/info/v1/"
	// PathNovelCommentBook / PathNovelCommentItem are the novel
	// book-review / chapter-comment lists (ugc/novel_comment/*,
	// anonymous code=0 verified 2026-12-20 and 2026-12-23; no
	// service_id needed). The book path is the same route the
	// series-review summary rides.
	PathNovelCommentBook = "/reading/ugc/novel_comment/book/v1/"
	PathNovelCommentItem = "/reading/ugc/novel_comment/item/v1/"
	// PathNovelCommentBookDetail 是单条书评详情：data.comment 本体 +
	// comment.reply_list 二级回复全量分页（offset/count，热度序，
	// data.reply_count/has_more/next_offset）。service_id 必传（取
	// 书评条目的 service_id，书评实测 2），缺失回 101003；
	// 2026-12-25 匿名实测 110 条二级 50/页三页取全。
	PathNovelCommentBookDetail = "/reading/ugc/novel_comment/book_detail/v1/"
	// PathNovelReplyBookDetail 是锚定一条二级回复的三级全量分页：
	// reply_id=二级 id（必传，缺失 101003），data.reply_list 平铺
	// 全部三级（互回靠 reply_to_reply_id 指认，level 恒 2），
	// 时间正序，data.count 为总数；同日实测 117 条取全。
	PathNovelReplyBookDetail = "/reading/ugc/reply/book_detail/v1/"
	// DefaultRankCell is the bookmall cell the 经典 channel serves for the
	// ranking page (observed: algo 179 推荐榜).
	DefaultRankCell = "7224069876808155173"
	// ShortRankCell is the bookmall cell behind the short-drama ranking page
	// (tab_type 26); cell/change on it serves every content and list.
	ShortRankCell = "7470092475068071998"
	// PathShortFilter is the short-drama filter page (筛选). The reading host
	// answers 404; it lives on DistributionHost.
	PathShortFilter = "/reading/distribution/category/landpage/v1/"
	// DistributionHost serves the /reading/distribution/ and activity_api
	// families. It is APIHost; it stays separate so APIOrigin can point at
	// reading.snssdk.com, which answers 404 for them.
	DistributionHost = APIHost
	// DefaultRankActivity and DefaultRankList are the hard-coded ids of the
	// 星粉榜 activity in the shipped client.
	DefaultRankActivity = "hongguo_actor_fans_ranklist_activity"
	DefaultRankList     = "hongguo_actor_fans_ranklist"
	PathRegister        = "/service/2/device_register/"
	PathLogSettings     = "/service/2/log_settings/"
	PathAppAlertCheck   = "/service/2/app_alert_check/"
	PathAppLog          = "/service/2/app_log/"
	// RegisterHostLF is the live registration host: the TV wire
	// shape registers on log5-applog-lf.fqnovel.com (first-install
	// and manual-reset only; see sdk registerIdentityLocked).
	RegisterHostLF = "log5-applog-lf.fqnovel.com"

	SearchTabShortPlay = "11"
	// Search tabs filled by an anonymous search response.
	// SeriesVideo is 剧集, PugcVideo is 视频, Discussion is 讨论,
	// Common is 小说, HgUser is 用户, and Voice is 听书.
	SearchTabSeriesVideo = "29"
	SearchTabPugcVideo   = "30"
	SearchTabDiscussion  = "31"
	SearchTabCommon      = "1"
	SearchTabHgUser      = "27"
	SearchTabVoice       = "2"
	// SearchSourceHome is the home-search first page (search_source=1, tab_name=feed).
	SearchSourceHome = "1"
	SearchTabName    = "feed"
)

// CredentialHeaderNames are account credentials. Anonymous search does not send them.
// A guest cookie from this installation and lc=101 are not account credentials.
var CredentialHeaderNames = []string{
	"Authorization",
	"X-Tt-Token",
	"Openid",
}
