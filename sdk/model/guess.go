package model

// GuessYouLike 是详情页「猜你喜欢」区的一轮取回：plan（from=
// detail_page_more_related + extra_params）取 506 格（507 短剧与
// 557 图文帖混排），首轮再 cell/change 按官方 offset/session 线程
// 拉一轮；续拉只走 cell/change 线程推进，has_more=false 即停。
// Posts 只在
// 首轮出现（plan 首屏的 557，整会话只拉一次，不重复请求）；Dramas
// 是首轮 plan 的 507（按原序在前）加本轮 cell/change 新出的 507。
// Order 是首轮混排顺序："d:<series_id>" 短剧、"p:<post_id>" 图文帖，
// 按 plan 的 506 cell_data 原序，其后追加本轮 cell/change 新出的
// 短剧；续拉轮次为空。推荐位每次轮换，不缓存。
type GuessYouLike struct {
	Dramas []GuessDrama `json:"dramas,omitempty"`
	Posts  []GuessPost  `json:"posts,omitempty"`
	// HasMore 是本轮之后服务端是否还有续拉内容（cell/change 的
	// has_more；首轮 plan 格 has_more=false 但扩池续拉仍有内容时
	// 也为 true）。App 以它判耗尽，不能只看本轮有没有新短剧：
	// offset 前进的轮次可能整轮是已见/帖子，0 新不等于池尽。
	HasMore bool `json:"has_more"`
	// Order 是首轮混排顺序（见上）；续拉轮次为空。
	Order []string `json:"order,omitempty"`
}

// GuessDrama 是 506 里 507 子 cell 的一部短剧。
type GuessDrama struct {
	SeriesID string `json:"series_id"`
	Title    string `json:"title"`
	// Cover 是 507 下发的 .heic 封面（带签名的 fqnovelpic 链接，有过期时间）。
	Cover string `json:"cover,omitempty"`
	// RecText 是服务端原样下发的热度文案，如「7368万热度」，直接展示。
	RecText string `json:"rec_text,omitempty"`
	Score   string `json:"score,omitempty"`
	// EpisodeCount 是集数；0 表示待上线（与 content_type=1007 同义）。
	EpisodeCount int `json:"episode_count"`
	// Tags 是 category_schema 拆出的标签，App 取前 3 个展示。
	Tags []string `json:"tags,omitempty"`
	// ContentType 是 507 的内容类型：1 真人剧、1004 漫剧、1007 待上线。
	ContentType int `json:"content_type,omitempty"`
	// Vertical 是竖屏剧：封面高比 3:4；横屏剧封面宽比 4:3。
	Vertical bool `json:"vertical"`
	// Upcoming 是待上线（集数为 0 或 content_type=1007）。
	Upcoming bool `json:"upcoming"`
	// FallbackCover 是批量详情取到的 JPEG 封面：.heic 在真机上解不出来时兜底用。
	FallbackCover string `json:"fallback_cover,omitempty"`
}

// GuessPost 是 plan 首屏 506 格里的一篇 557 图文帖（post_type=22）：
// 标题、正文（按 skeleton 顺序）、配图、帖子里的剧。作者、点赞数、
// 评论数接口里没有，不造假、不展示。504 剧单广场帖（cell/change 展
// 开的全局池）不再经此返回。
type GuessPost struct {
	PostID string `json:"post_id"`
	Title  string `json:"title"`
	// Cover 是帖子的第一张 img-list 配图（.heic），剧单卡的封面就用它。
	Cover string `json:"cover,omitempty"`
	// FallbackCover 是同一张配图的未签名 bytedance 原图链接（datas[0].web_uri）：
	// .heic 在真机上解不出来时兜底用，空表示没有。
	FallbackCover string `json:"fallback_cover,omitempty"`
	// Images 是帖子全部配图，按 img-list 的 datas[] 原序；详情页轮播用。
	// 实测一篇帖子一个 img-list 素材、datas[] 1–12 张，尺寸在每项的
	// width/height（素材顶层恒为 0）。Cover/FallbackCover 即 Images[0]。
	Images []GuessImage `json:"images,omitempty"`
	// Segments 是正文段落，按 skeleton 里的出现顺序：文字段与配图交错。
	// img-list 在此按 datas[] 展开成逐张 image 段，与 Images 同序。
	Segments []GuessSegment `json:"segments,omitempty"`
	// Members 是帖子里的剧（series_card_id 批量换详情后），按帖子里的出现顺序。
	Members []GuessMember `json:"members,omitempty"`
}

// GuessImage 是图文帖的一张配图（img-list 的 datas[] 一项）。
type GuessImage struct {
	// URL 是配图地址（datas[].web_url，签名的 .heic）。
	URL string `json:"url"`
	// FallbackURL 是同一张图的 datas[].web_uri（未签名 TOS 对象键），
	// .heic 解不出来时兜底用，空表示没有。
	FallbackURL string `json:"fallback_url,omitempty"`
	// Width/Height 是原图尺寸（datas[].width/height，接口给了才填）。
	Width  int `json:"width,omitempty"`
	Height int `json:"height,omitempty"`
}

// GuessSegment 是帖子正文的一段：文字或配图。
type GuessSegment struct {
	// Kind 是段落类型："text" 文字、"image" 配图。
	Kind string `json:"kind"`
	// Parts 是文字段的片段：普通文字与 #话题 交错，话题段橙色显示。
	Parts []GuessTextPart `json:"parts,omitempty"`
	// URL 是配图的地址（img-list 的 web_url，.heic）。
	// FallbackURL 是同一张配图的未签名原图链接（datas[0].web_uri），.heic 解不出来时兜底用。
	// Width/Height 是原图尺寸（接口给了才填，供 App 按比例排版）。
	URL         string `json:"url,omitempty"`
	FallbackURL string `json:"fallback_url,omitempty"`
	Width       int    `json:"width,omitempty"`
	Height      int    `json:"height,omitempty"`
}

// GuessTextPart 是文字段里的一个片段。
type GuessTextPart struct {
	Text string `json:"text"`
	// Topic 是 #话题：橙色显示，v1 不做点开动作。
	Topic bool `json:"topic"`
}

// GuessMember 是帖子里的一部剧。
type GuessMember struct {
	SeriesID string `json:"series_id"`
	Title    string `json:"title"`
	// EpisodeCount 是集数。
	EpisodeCount int `json:"episode_count"`
	// Cover 是批量详情取到的封面（JPEG）。
	Cover string `json:"cover,omitempty"`
	// Heat 是详情里的原始热度分（批量详情给了才填）。
	Heat int64 `json:"heat,omitempty"`
	// Category 是分类副标题（批量详情 secondary_infos 中 data_type=3
	// 的前两项以「·」连接，如「奇幻·系统」）；待上线成员常为空。
	Category string `json:"category,omitempty"`
}
