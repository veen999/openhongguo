package model

// ShareInfo 是官方分享面板点开时服务端现生成的分享载荷
// （GET /reading/user/share/info/v1/，见 sdk.ShareInfo）。
// 字段原样透传上游 ShareInfo/ShareBookInfo，调用方按官方
// 组装口径拼 title/desc/link/image，不要自己造短链：
//   - 小说 title = Text 非空取 Text，否则「推荐一本好书《BookName》」；
//     desc = SubText 非空取 SubText，否则 BookAbstract；
//     image = ThumbURL；link = ShareURL（ShortURL 为短链形态）。
//   - 短剧 title = BookTitleFmt 以剧名格式化（如「跟我一起免费看
//     《%s》」），缺失时同式兜底；desc = SubText 或 BookAbstract；
//     image = ThumbURL；link = ShareURL。
//
// ClipboardText 是官方「复制链接」整段文案（含口令/短链），
// CopyLinkText 是复制链接标题文案。Schema 是唤起官方 App 的
// dragon8662:// 深链，第三方分享不要用它当 link（微信打不开）。
// DetailOptShareURL、PosterWithQRCodeText、PosterNoQRCodeText、
// WeiboShareText、ScreenshotURL 是官方详情/海报/微博/截图分享
// 字段，原样透传，上游未下发时为空。
type ShareInfo struct {
	Text                 string `json:"text,omitempty"`
	SubText              string `json:"sub_text,omitempty"`
	ShareURL             string `json:"share_url,omitempty"`
	ShortURL             string `json:"short_url,omitempty"`
	DetailOptShareURL    string `json:"detail_opt_share_url,omitempty"`
	Schema               string `json:"schema,omitempty"`
	ClipboardText        string `json:"clipboard_text,omitempty"`
	CopyLinkText         string `json:"copy_link_text,omitempty"`
	CoverURL             string `json:"cover_url,omitempty"`
	PosterCoverURL       string `json:"poster_cover_url,omitempty"`
	VideoCoverURL        string `json:"video_cover_url,omitempty"`
	ScreenshotURL        string `json:"screenshot_url,omitempty"`
	PosterWithQRCodeText string `json:"poster_with_qrcode_text,omitempty"`
	PosterNoQRCodeText   string `json:"poster_no_qrcode_text,omitempty"`
	WeiboShareText       string `json:"weibo_share_text,omitempty"`
	UniqueShareID        string `json:"unique_share_id,omitempty"`
	HasLandingPage       bool   `json:"has_landing_page"`
	Status               int    `json:"status"`
	BookID               string `json:"book_id,omitempty"`
	BookName             string `json:"book_name,omitempty"`
	BookTitleFmt         string `json:"book_title_fmt,omitempty"`
	BookAbstract         string `json:"book_abstract,omitempty"`
	ThumbURL             string `json:"thumb_url,omitempty"`
	Author               string `json:"author,omitempty"`
	Category             string `json:"category,omitempty"`
	Tags                 string `json:"tags,omitempty"`
	SerialCount          int    `json:"serial_count"`
}
