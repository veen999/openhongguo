package model

// ChapterContent 是一章小说的正文，已经解密并解压。
// HTML 是服务端给的章节 HTML（<article> 包裹，段落是 <blk> 元素），
// Paragraphs 是从中按顺序抽出的纯文本段落，供不想解析 HTML 的调用方直接排版。
type ChapterContent struct {
	BookID     string   `json:"book_id,omitempty"`
	ItemID     string   `json:"item_id,omitempty"`
	Title      string   `json:"title"`
	HTML       string   `json:"html"`
	Paragraphs []string `json:"paragraphs,omitempty"`
	// CryptStatus 是 reader/full 的 crypt_status：0 正常加密下发，
	// 2 表示内容键未注册/绑定失效（正文为 "Invalid"，SDK 已自愈
	// 重注册重试后才返回成功；成功结果里通常为 0）。
	CryptStatus int `json:"crypt_status"`
	// CompressStatus 是 compress_status（压缩形态标记，原样透传）。
	CompressStatus int `json:"compress_status"`
	// FreeParaCount / ParaCount 是 free_para_nums / paragraphs_num：
	// 免费段数小于总段数是试读截断的防御信号（匿名实测恒相等，
	// 不得据此预设付费墙文案）。
	FreeParaCount int `json:"free_para_count"`
	ParaCount     int `json:"para_count"`
	// KeyVersion 是 key_version（内容键版本，原样透传）。
	KeyVersion int `json:"key_version"`
	// AuthorSpeak 是正文内嵌的作者有话说（author_speak），
	// 独立端点 ugc/item/author/speak 匿名恒空，只用这份。
	AuthorSpeak string `json:"author_speak,omitempty"`
	// PrevItemID / NextItemID 是 novel_data 的 pre_item_id /
	// next_item_id（翻章校验；目录顺序仍以 BookDirectory 为准）。
	PrevItemID string `json:"prev_item_id,omitempty"`
	NextItemID string `json:"next_item_id,omitempty"`
	// Order / RealChapterOrder 是 novel_data 的 order /
	// real_chapter_order（书内章节序，非列表位置）。
	Order            int     `json:"order"`
	RealChapterOrder int     `json:"real_chapter_order"`
	ProgressRate     float64 `json:"progress_rate"`
}

// BookDetail 是一本小说的详情本体（bookapi/detail/v1/，2026-12-23
// 匿名实测 code=0；目录 all_items 的 book_info 同形）。
// TotalPrice / IsPubPay 只是展示元数据：匿名正文全通实测已证它们
// 不拦截阅读，不得用作门控或付费墙文案依据。
type BookDetail struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	Author           string   `json:"author,omitempty"`
	AuthorID         string   `json:"author_id,omitempty"`
	AuthorAvatar     string   `json:"author_avatar,omitempty"`
	Abstract         string   `json:"abstract,omitempty"`
	SubAbstract      string   `json:"sub_abstract,omitempty"`
	Cover            string   `json:"cover,omitempty"`
	DetailCover      string   `json:"detail_cover,omitempty"`
	Category         string   `json:"category,omitempty"`
	CompleteCategory string   `json:"complete_category,omitempty"`
	Tags             []string `json:"tags,omitempty"`
	Genre            int      `json:"genre"`
	GenreType        int      `json:"genre_type"`
	Gender           int      `json:"gender"`
	// CreationStatus / UpdateStatus / Status 原样透传上游状态码
	// （creation_status / update_status / status），语义随书型而变，
	// 调用方不要写死枚举文案之外的逻辑。
	CreationStatus int   `json:"creation_status"`
	UpdateStatus   int   `json:"update_status"`
	Status         int   `json:"status"`
	SerialCount    int   `json:"serial_count"`
	ChapterNumber  int   `json:"chapter_number"`
	WordNumber     int64 `json:"word_number"`
	ReadCount      int64 `json:"read_count"`
	ReadCountAll   int64 `json:"read_count_all"`
	// ReadCountText / SubInfo 是上游原文案（如「1680人在读」）。
	ReadCountText string  `json:"read_count_text,omitempty"`
	SubInfo       string  `json:"sub_info,omitempty"`
	Score         float64 `json:"score"`
	ScoreText     string  `json:"score_text,omitempty"`
	// FirstChapterItemID / LastChapterItemID 是首末章 item_id，
	// 标题原样（禁止用序号合成「第N章」）。
	FirstChapterItemID string `json:"first_chapter_item_id,omitempty"`
	FirstChapterTitle  string `json:"first_chapter_title,omitempty"`
	LastChapterItemID  string `json:"last_chapter_item_id,omitempty"`
	LastChapterTitle   string `json:"last_chapter_title,omitempty"`
	// LastChapterUpdateTime 是 last_chapter_update_time（Unix 秒）。
	LastChapterUpdateTime int64 `json:"last_chapter_update_time"`
	// KeepPublishDays / LastPublishTime 是 keep_publish_days /
	// last_publish_time：官方目录头行「连载至N章 · 连续更新N天」
	// 的入参（TabCatalogFragment 传 isSerial/lastPublishTime/
	// keepPublishDays/serialCount，2026-12-26 匿名实测连载书
	// keep_publish_days=1018、完结书为 0 且无 keep_update_days）。
	// CreationStatus 语义：0=已完结、1=连载中、4=停更
	// （BookCreationStatus 枚举），isSerial 含停更与未知值。
	KeepPublishDays int   `json:"keep_publish_days"`
	LastPublishTime int64 `json:"last_publish_time"`
	// RelatedAudioBookID 是 related_audio_book_id（"0"/空 = 无独立
	// 有声书；真人主播挂在该 id 下，见 ToneInfo）。
	RelatedAudioBookID string `json:"related_audio_book_id,omitempty"`
	TTSStatus          int    `json:"tts_status"`
	// Tones 是 tones 字段拆出的 TTS 音色 id（详情面口径，
	// 完整音色表走 ToneInfo）。
	Tones      []int    `json:"tones,omitempty"`
	TotalPrice int64    `json:"total_price"`
	IsPubPay   bool     `json:"is_pub_pay"`
	Publisher  string   `json:"publisher,omitempty"`
	ISBN       string   `json:"isbn,omitempty"`
	Roles      []string `json:"roles,omitempty"`
}

// Chapter 是目录里的一章（directory/all_items 的 item_data_list 一条）。
// Title 原样展示，禁止用列表序号合成「第N章」（书内编号与位置
// 经常不一致，2026-12-20 探针实证）。
type Chapter struct {
	ItemID     string `json:"item_id"`
	Title      string `json:"title"`
	VolumeName string `json:"volume_name,omitempty"`
	WordNumber int    `json:"word_number"`
	// ContentMD5 / Version 是正文缓存失效键：任一变化才需重拉正文。
	// Version 同时是段评 idea/list 的 item_version 必填参数
	// （不带回 101003，2026-12-23 实测）。
	ContentMD5 string `json:"content_md5,omitempty"`
	Version    string `json:"version,omitempty"`
	// FirstPassTime 是 first_pass_time（Unix 秒）。
	FirstPassTime int64 `json:"first_pass_time"`
	ChapterType   int   `json:"chapter_type"`
	// NeedUnlock 只是信息角标：need_unlock 章匿名正文可读已实证，
	// 不得据此禁用点击或显示付费墙。
	NeedUnlock bool `json:"need_unlock"`
	IsReview   bool `json:"is_review"`
}

// ChapterSummary 是目录「详细（显示摘要）」模式的一章摘要
// （reader/item_summary/mget/v1/ 的 summary_item_data 一条，
// 官方 CatalogAigcHelper 以 100 章/批拉取；2026-12-26 匿名实测
// code=0、每章约 300 字、返回顺序与请求顺序无关、按 ItemID 对齐）。
// IsReview 为真时官方不展示该摘要（审核中），调用方应同样隐藏。
type ChapterSummary struct {
	ItemID   string `json:"item_id"`
	Summary  string `json:"summary,omitempty"`
	IsReview bool   `json:"is_review"`
}

// BookVolume 是目录分卷（catalog_data 一条，出版书有、网文为 null）。
type BookVolume struct {
	CatalogID string   `json:"catalog_id,omitempty"`
	Title     string   `json:"title,omitempty"`
	ItemIDs   []string `json:"item_ids,omitempty"`
}

// BookDirectory 是 directory/all_items/v1/ 的结果：整本目录一次下发。
// 带 md5 回传（BookDirectoryOptions）时，命中的段服务端不再下发：
// ItemListHit 为真时 Chapters 为空、CatalogHit 为真时 Volumes 为空，
// 调用方应保留本地快照；BookInfo 段实测不命中（计数易变），
// Book 恒有值。三个 MD5 是本次 field_cache_status 给出的新值，
// 落盘后下次回传；注意命中段不回 md5（为空），此时保留旧值，
// 且 item 段 md5 实测在两个值间交替，偶发不命中属正常、
// 以返回的章节为准刷新快照即可（2026-12-23 实测）。
type BookDirectory struct {
	Book     *BookDetail  `json:"book,omitempty"`
	Chapters []Chapter    `json:"chapters,omitempty"`
	Volumes  []BookVolume `json:"volumes,omitempty"`

	BookInfoMD5 string `json:"book_info_md5,omitempty"`
	CatalogMD5  string `json:"catalog_md5,omitempty"`
	ItemListMD5 string `json:"item_list_md5,omitempty"`

	BookInfoHit bool `json:"book_info_hit"`
	CatalogHit  bool `json:"catalog_hit"`
	ItemListHit bool `json:"item_list_hit"`
}

// NovelCommentReply 是一条小说评论回复：书评条目内嵌预览
// （detail_reply_list）、二级全量列表（NovelBookCommentReplies）与
// 三级全量列表（NovelBookReplyReplies）共用同一形状，2026-12-25
// 匿名实测。CreateTimestamp 是 Unix 秒，UI 据此做相对时间分档。
// ReplyCount 是该条下挂的三级回复数（服务端字段 reply_cnt；三级
// 条目恒 0——三级之间互回仍平铺在同一三级列表里，靠
// ReplyToReplyID 指认被回的那条，服务端 level 恒为 2 不区分）。
// ReplyToCommentID 二级时是父书评 id、三级时是锚定的二级 id；
// ReplyToReplyID 为 "0"/空表示直接回锚点，非空是被回的具体回复
// id（其作者名服务端不下发，调用方按 id 在同列表/锚点里查）。
// SubReplies 是服务端随二级条目下发的三级预览（sub_reply，
// 实测至多 10 条，顺序原样保留上游），全量走 NovelBookReplyReplies。
type NovelCommentReply struct {
	ID               string              `json:"id"`
	Text             string              `json:"text"`
	DiggCount        int64               `json:"digg_count"`
	ReplyCount       int64               `json:"reply_count"`
	CreateTimestamp  int64               `json:"create_timestamp"`
	UserID           string              `json:"user_id,omitempty"`
	UserName         string              `json:"user_name,omitempty"`
	UserAvatar       string              `json:"user_avatar,omitempty"`
	Level            int                 `json:"level,omitempty"`
	ServiceID        int                 `json:"service_id,omitempty"`
	ReplyToCommentID string              `json:"reply_to_comment_id,omitempty"`
	ReplyToReplyID   string              `json:"reply_to_reply_id,omitempty"`
	SubReplies       []NovelCommentReply `json:"sub_replies,omitempty"`
	// Images 是附图/表情包贴纸（条目顶层 image_data/image_url），
	// 纯贴纸回复 Text 为空、只有这一项。
	Images []CommentImage `json:"images,omitempty"`
}

// NovelReplyPage 是二级/三级回复全量列表的一页。翻页把
// NextOffset 填回 NovelCommentReplyOptions.Offset；HasMore 为假即
// 到底。Total 是该层总数（二级=data.reply_count，三级=
// data.count），与父条目 ReplyCount 同口径。Items 顺序原样
// 保留上游（二级热度序分页、三级服务端时间正序分页），解析层
// 不重排；跨页拼全量按返回先后拼接、只按 id 去重保留首次
// 位置。注意逐页反转≠全局倒序：每页单独反转再拼接会在页
// 边界形成分块倒挂；全局反转上游序也不等于时间正序（热度
// 混排），两者都不做。
type NovelReplyPage struct {
	Items      []NovelCommentReply `json:"items"`
	Total      int64               `json:"total"`
	HasMore    bool                `json:"has_more"`
	NextOffset int                 `json:"next_offset"`
}

// NovelComment 是小说书评/章评一条（ugc/novel_comment/{book,item}/v1/，
// 2026-12-20 + 2026-12-23 匿名实测 code=0）。与短剧剧评
// （SeriesReviews，commentapi 体系）是两套，勿混计数口径。
// UserName/UserAvatar 是真昵称/真头像的前提是请求呈现小说端
// aid=1967（aid=8662 下服务端把每条打码成「用户+数字」+统一
// 默认头像，2026-12-26 实测，见 protocol.NovelAID）。
type NovelComment struct {
	ID              string              `json:"id"`
	GroupID         string              `json:"group_id,omitempty"`
	BookID          string              `json:"book_id,omitempty"`
	ItemID          string              `json:"item_id,omitempty"`
	Text            string              `json:"text"`
	Score           float64             `json:"score"`
	DiggCount       int64               `json:"digg_count"`
	ReplyCount      int64               `json:"reply_count"`
	CreateTimestamp int64               `json:"create_timestamp"`
	UserID          string              `json:"user_id,omitempty"`
	UserName        string              `json:"user_name,omitempty"`
	UserAvatar      string              `json:"user_avatar,omitempty"`
	Level           int                 `json:"level"`
	ServiceID       int                 `json:"service_id"`
	Replies         []NovelCommentReply `json:"replies,omitempty"`
	// Images 是附图/表情包贴纸（条目顶层 image_data，另有平行的
	// image_url/expand_image_url 数组，2026-12-25 样本实测）。
	Images []CommentImage `json:"images,omitempty"`
}

// NovelCommentPage 是书评/章评一页。翻页把 NextOffset 填回
// NovelCommentOptions.Offset；HasMore 为假即到底。ScoreCount /
// Context 只在书评首页有（score_cnt 与平台原文案）。
type NovelCommentPage struct {
	Items      []NovelComment `json:"items"`
	Total      int64          `json:"total"`
	ScoreCount int64          `json:"score_count"`
	HasMore    bool           `json:"has_more"`
	NextOffset int            `json:"next_offset"`
	Context    string         `json:"context,omitempty"`
}

// ToneInfo 是有声书的音色信息：这本书是否有可播的音色，
// 以及（当本书本身是有声书时）它对应的小说 book_id。
type ToneInfo struct {
	RelateNovelID string `json:"relate_novel_id,omitempty"`
	HasTones      bool   `json:"has_tones"`
	// HasAudioTones 表示本书有真人主播录制音色（audio_tones 非空）：
	// 这类书 playinfo 用 tone_id=0 即主播原声。
	HasAudioTones bool `json:"has_audio_tones"`
	// RecommendTone 是服务端推荐的 TTS 音色 id（recommend_tone）；
	// 纯 TTS 书没有 0 号音色，playinfo 必须传真实音色 id。
	RecommendTone int `json:"recommend_tone,omitempty"`
	// TTSToneIDs 是本书可用的 TTS 音色 id 列表（tts_tones）。
	TTSToneIDs []int `json:"tts_tone_ids,omitempty"`
	// Tones 是完整的音色表（真人主播在前、TTS 在后），带名称，供
	// 调用方做音色选择。注意音色表要查「小说 id」的那份：小说的真人
	// 主播是独立的有声书（ABookID），TTS 音色挂在小说 id 下；有声书
	// 自身的音色表里 audio_tones 只含它自己。
	Tones []ToneEntry `json:"tones,omitempty"`
}

// RelatedVideo 是小说关联的一部改编短剧（related_video 的
// related_video_version_list 一条）：VideoVersionID 是短剧侧的
// series_id，可直接进短剧详情；SubTitle 是副标题行（如集数/
// 播放量文案），服务端给出时才有。
type RelatedVideo struct {
	VideoVersionID string `json:"video_version_id"`
	Title          string `json:"title"`
	Cover          string `json:"cover,omitempty"`
	SubTitle       string `json:"sub_title,omitempty"`
}

// BookAdaptation 是一本小说的一部改编作品（阅读器「更多改编」
// recommend_data_plan source=5 的 show_type=376「关联作品」格
// video_data 一条）：SeriesID 可直接进短剧详情；ContentType 是
// 上游 content_type（1004=漫剧、1/7=短剧，见 ContentType 枚举）；
// Score 是服务端评分原文（如 "8.3"，官方面板作推荐值展示）；
// PlayCount 是 play_cnt；EpisodeCount 为 0 表示预约/未上线壳。
type BookAdaptation struct {
	SeriesID     string `json:"series_id"`
	Title        string `json:"title"`
	Cover        string `json:"cover,omitempty"`
	ContentType  int    `json:"content_type"`
	EpisodeCount int    `json:"episode_count"`
	Score        string `json:"score,omitempty"`
	PlayCount    int64  `json:"play_count,omitempty"`
	Vertical     bool   `json:"vertical"`
}

// RelatedWork 是 plan 接口 show_type=547 格里的一部相关作品：
// SeriesID 可直接进短剧详情；TagText 是服务端原样下发的角标
// 文案（tag_info.text：家族季为「第N季」，跨改编为「同IP」）；
// Upcoming 为真表示预约壳——集数为 0（episode_cnt=0，如废土
// 第四季），此时副标题不写「共0集」，改写「即将上线」。
type RelatedWork struct {
	SeriesID     string `json:"series_id"`
	Title        string `json:"title"`
	Cover        string `json:"cover,omitempty"`
	EpisodeCount int    `json:"episode_count"`
	Score        string `json:"score,omitempty"`
	SeasonIndex  int    `json:"season_index"`
	TagText      string `json:"tag_text,omitempty"`
	Vertical     bool   `json:"vertical"`
	Upcoming     bool   `json:"upcoming"`
	// SeasonCount 是同 IP 该部剧相关行显示的季数：已上线季的
	// 行数，取系列剧行（Seasons，与详情页选季同一份数据）逐行
	// 判已上线后得出，待上线/预约季不计（用户 2026-12-08 定）；
	// 季表缺号也按实际行数算（如聚宝仙盆无 S7 行、已上线
	// 15 行，显示 15）。不是本次 plan 返回里数出来的条数——
	// plan 每次只抽一部分季回来。全未上线时为 0，调用方据此
	// 不显示季数。
	SeasonCount int `json:"season_count,omitempty"`
}

// ToneEntry 是音色表里的一条可选音色。
type ToneEntry struct {
	// ID 是 TTS 音色 id（>0）；真人主播条目为 0。
	ID int `json:"id"`
	// Title 是展示名：TTS 如「成熟大叔音升级版」，真人如「主播：海风飨风林」。
	Title string `json:"title"`
	// Description 是 TTS 音色的风格短描述（如「超自然」），真人条目为空。
	Description string `json:"description,omitempty"`
	// Badge 是 TTS 音色的角标（如「多角色」），无角标时为空。
	Badge string `json:"badge,omitempty"`
	// Human 表示真人主播条目：收听它要切到 ABookID 那本有声书以
	// tone_id=0 播放（章节按序号与小说对齐）。TTS 条目为 false，
	// 直接在小说 id 上以 tone_id=ID 播放。
	Human bool `json:"human"`
	// ABookID 是真人主播的有声书 id；TTS 条目为空。
	ABookID string `json:"abook_id,omitempty"`
}
