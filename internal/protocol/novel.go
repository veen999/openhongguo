package protocol

// Novel detail / directory / comment parsing (bookapi/detail/v1/,
// directory/all_items/v1/, ugc/novel_comment/{book,item}/v1/).
// Wire shapes live-verified anonymously 2026-12-20 and re-verified
// 2026-12-23 (see docs/novel-phase1-probe.md). Most numeric fields
// arrive as strings; flex* types absorb both forms. Business-code
// failures are normally classified earlier by the SDK transport
// (readAnonymousForPath -> CodeError); the code checks here keep
// direct parse callers honest.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// flexBool reads a JSON bool, number or numeric/"true" string.
type flexBool bool

func (f *flexBool) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	s := strings.Trim(string(b), `"`)
	switch strings.ToLower(s) {
	case "true", "1":
		*f = true
	default:
		*f = false
	}
	return nil
}

// splitCommaList splits "a,b,c" tag/tone strings, dropping empties.
func splitCommaList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// bookInfoWire is the shared book_info shape: detail data itself,
// directory book_info and multi-detail rows are the same object
// (~160 fields; only UI-used ones are mapped).
type bookInfoWire struct {
	BookID     flexString `json:"book_id"`
	BookName   string     `json:"book_name"`
	Author     string     `json:"author"`
	AuthorID   flexString `json:"author_id"`
	AvatarURL  string     `json:"avatar_url"`
	AuthorInfo struct {
		UserName   string `json:"user_name"`
		UserAvatar string `json:"user_avatar"`
		ExpandUser string `json:"expand_user_avatar"`
	} `json:"author_info"`
	Abstract         string     `json:"abstract"`
	SubAbstract      string     `json:"sub_abstract"`
	ThumbURL         string     `json:"thumb_url"`
	DetailThumbURL   string     `json:"detail_page_thumb_url"`
	Category         string     `json:"category"`
	CompleteCategory string     `json:"complete_category"`
	Tags             string     `json:"tags"`
	Genre            flexInt    `json:"genre"`
	GenreType        flexInt    `json:"genre_type"`
	Gender           flexInt    `json:"gender"`
	CreationStatus   flexInt    `json:"creation_status"`
	UpdateStatus     flexInt    `json:"update_status"`
	Status           flexInt    `json:"status"`
	SerialCount      flexInt    `json:"serial_count"`
	ChapterNumber    flexInt    `json:"chapter_number"`
	WordNumber       flexInt64  `json:"word_number"`
	ReadCount        flexInt64  `json:"read_count"`
	ReadCountAll     flexInt64  `json:"read_count_all"`
	ReadCntText      string     `json:"read_cnt_text"`
	SubInfo          string     `json:"sub_info"`
	Score            flexScore  `json:"score"`
	ScoreText        string     `json:"score_text"`
	FirstItemID      flexString `json:"first_chapter_item_id"`
	FirstTitle       string     `json:"first_chapter_title"`
	LastItemID       flexString `json:"last_chapter_item_id"`
	LastTitle        string     `json:"last_chapter_title"`
	LastUpdateTime   flexInt64  `json:"last_chapter_update_time"`
	KeepPublishDays  flexInt    `json:"keep_publish_days"`
	LastPublishTime  flexInt64  `json:"last_publish_time"`
	RelatedAudioID   flexString `json:"related_audio_book_id"`
	TTSStatus        flexInt    `json:"tts_status"`
	Tones            string     `json:"tones"`
	TotalPrice       flexInt64  `json:"total_price"`
	IsPubPay         flexBool   `json:"is_pub_pay"`
	Publisher        string     `json:"publisher"`
	ISBN             string     `json:"isbn"`
	Role             string     `json:"role"`
}

func (w *bookInfoWire) toModel() *model.BookDetail {
	author := w.Author
	if author == "" {
		author = w.AuthorInfo.UserName
	}
	avatar := w.AvatarURL
	if avatar == "" {
		avatar = w.AuthorInfo.UserAvatar
	}
	if avatar == "" {
		avatar = w.AuthorInfo.ExpandUser
	} else if isHeicURL(avatar) && w.AuthorInfo.ExpandUser != "" && !isHeicURL(w.AuthorInfo.ExpandUser) {
		avatar = w.AuthorInfo.ExpandUser
	}
	avatar = heicAvatarFallback(avatar)
	relatedAudio := w.RelatedAudioID.String()
	if relatedAudio == "0" {
		relatedAudio = ""
	}
	var tones []int
	for _, p := range splitCommaList(w.Tones) {
		if n, err := strconv.Atoi(p); err == nil {
			tones = append(tones, n)
		}
	}
	return &model.BookDetail{
		ID:                    w.BookID.String(),
		Title:                 w.BookName,
		Author:                author,
		AuthorID:              w.AuthorID.String(),
		AuthorAvatar:          httpsURL(avatar),
		Abstract:              w.Abstract,
		SubAbstract:           w.SubAbstract,
		Cover:                 httpsURL(w.ThumbURL),
		DetailCover:           httpsURL(w.DetailThumbURL),
		Category:              w.Category,
		CompleteCategory:      w.CompleteCategory,
		Tags:                  splitCommaList(w.Tags),
		Genre:                 int(w.Genre),
		GenreType:             int(w.GenreType),
		Gender:                int(w.Gender),
		CreationStatus:        int(w.CreationStatus),
		UpdateStatus:          int(w.UpdateStatus),
		Status:                int(w.Status),
		SerialCount:           int(w.SerialCount),
		ChapterNumber:         int(w.ChapterNumber),
		WordNumber:            int64(w.WordNumber),
		ReadCount:             int64(w.ReadCount),
		ReadCountAll:          int64(w.ReadCountAll),
		ReadCountText:         w.ReadCntText,
		SubInfo:               w.SubInfo,
		Score:                 float64(w.Score),
		ScoreText:             w.ScoreText,
		FirstChapterItemID:    w.FirstItemID.String(),
		FirstChapterTitle:     w.FirstTitle,
		LastChapterItemID:     w.LastItemID.String(),
		LastChapterTitle:      w.LastTitle,
		LastChapterUpdateTime: int64(w.LastUpdateTime),
		KeepPublishDays:       int(w.KeepPublishDays),
		LastPublishTime:       int64(w.LastPublishTime),
		RelatedAudioBookID:    relatedAudio,
		TTSStatus:             int(w.TTSStatus),
		Tones:                 tones,
		TotalPrice:            int64(w.TotalPrice),
		IsPubPay:              bool(w.IsPubPay),
		Publisher:             w.Publisher,
		ISBN:                  w.ISBN,
		Roles:                 splitCommaList(w.Role),
	}
}

func checkEnvelopeCode(what string, code flexString, message string) error {
	if code.String() != "" && code.String() != "0" {
		return fmt.Errorf("%s code %s: %s", what, code.String(), message)
	}
	return nil
}

// ParseBookDetail reads a bookapi/detail/v1/ envelope. Empty data
// (no book_id) is ErrEmptyModel so the SDK can degrade to
// ErrAnonymousLimited instead of showing a blank detail page.
func ParseBookDetail(raw []byte) (*model.BookDetail, error) {
	var env struct {
		Code    flexString   `json:"code"`
		Message string       `json:"message"`
		Data    bookInfoWire `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if err := checkEnvelopeCode("book detail", env.Code, env.Message); err != nil {
		return nil, err
	}
	if env.Data.BookID.String() == "" {
		return nil, fmt.Errorf("%w: book detail returned no book", ErrEmptyModel)
	}
	return env.Data.toModel(), nil
}

// cacheStatusWire is one field_cache_status segment: hit=true means
// the echoed md5 matched and the segment body was withheld (null).
type cacheStatusWire struct {
	Hit bool   `json:"hit"`
	MD5 string `json:"md5"`
}

// ParseBookDirectory reads a directory/all_items/v1/ envelope.
// item_list is always empty upstream and ignored; chapters come from
// item_data_list (null when the md5 echo hit), volumes from
// catalog_data (null for web novels and on hit).
func ParseBookDirectory(raw []byte) (*model.BookDirectory, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    struct {
			BookInfo *bookInfoWire `json:"book_info"`
			Items    []struct {
				ItemID        flexString `json:"item_id"`
				Title         string     `json:"title"`
				VolumeName    string     `json:"volume_name"`
				WordNumber    flexInt    `json:"chapter_word_number"`
				ContentMD5    string     `json:"content_md5"`
				Version       string     `json:"version"`
				FirstPassTime flexInt64  `json:"first_pass_time"`
				ChapterType   flexInt    `json:"chapter_type"`
				NeedUnlock    flexBool   `json:"need_unlock"`
				IsReview      flexBool   `json:"is_review"`
			} `json:"item_data_list"`
			Catalog []struct {
				CatalogID    flexString      `json:"catalog_id"`
				CatalogTitle string          `json:"catalog_title"`
				ItemID       json.RawMessage `json:"item_id"`
				ItemIDs      json.RawMessage `json:"item_ids"`
			} `json:"catalog_data"`
			FieldCacheStatus struct {
				BookInfo     cacheStatusWire `json:"book_info"`
				CatalogData  cacheStatusWire `json:"catalog_data"`
				ItemDataList cacheStatusWire `json:"item_data_list"`
			} `json:"field_cache_status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if err := checkEnvelopeCode("book directory", env.Code, env.Message); err != nil {
		return nil, err
	}
	out := &model.BookDirectory{
		BookInfoMD5: env.Data.FieldCacheStatus.BookInfo.MD5,
		CatalogMD5:  env.Data.FieldCacheStatus.CatalogData.MD5,
		ItemListMD5: env.Data.FieldCacheStatus.ItemDataList.MD5,
		BookInfoHit: env.Data.FieldCacheStatus.BookInfo.Hit,
		CatalogHit:  env.Data.FieldCacheStatus.CatalogData.Hit,
		ItemListHit: env.Data.FieldCacheStatus.ItemDataList.Hit,
	}
	if env.Data.BookInfo != nil && env.Data.BookInfo.BookID.String() != "" {
		out.Book = env.Data.BookInfo.toModel()
	}
	for _, it := range env.Data.Items {
		if it.ItemID.String() == "" {
			continue
		}
		out.Chapters = append(out.Chapters, model.Chapter{
			ItemID:        it.ItemID.String(),
			Title:         it.Title,
			VolumeName:    it.VolumeName,
			WordNumber:    int(it.WordNumber),
			ContentMD5:    it.ContentMD5,
			Version:       it.Version,
			FirstPassTime: int64(it.FirstPassTime),
			ChapterType:   int(it.ChapterType),
			NeedUnlock:    bool(it.NeedUnlock),
			IsReview:      bool(it.IsReview),
		})
	}
	for _, vol := range env.Data.Catalog {
		ids := parseIDList(vol.ItemIDs, vol.ItemID)
		// catalog_data 并不恒是分卷：2026-12-26 实测《序列：吃神者》
		// 回 2137 条逐章条目（catalog_id==item_id、catalog_title=
		// 章名），与 item_data_list 一一对应；只有多章聚合（或无
		// 单章 id）的条目才是真分卷，逐章条目丢弃，卷名以每章
		// volume_name 为准。
		if len(ids) == 1 && ids[0] == vol.CatalogID.String() {
			continue
		}
		out.Volumes = append(out.Volumes, model.BookVolume{
			CatalogID: vol.CatalogID.String(),
			Title:     vol.CatalogTitle,
			ItemIDs:   ids,
		})
	}
	if out.Book == nil && !out.ItemListHit && len(out.Chapters) == 0 {
		return nil, fmt.Errorf("%w: book directory returned nothing", ErrEmptyModel)
	}
	return out, nil
}

// parseIDList accepts an id list, a single id, or a comma-joined
// string (catalog_data item_id shape varies by book type).
func parseIDList(raws ...json.RawMessage) []string {
	for _, raw := range raws {
		raw = bytes.TrimSpace(raw)
		if len(raw) == 0 || string(raw) == "null" {
			continue
		}
		var list []flexString
		if err := json.Unmarshal(raw, &list); err == nil {
			var out []string
			for _, id := range list {
				if id.String() != "" {
					out = append(out, id.String())
				}
			}
			if len(out) > 0 {
				return out
			}
			continue
		}
		var single flexString
		if err := json.Unmarshal(raw, &single); err == nil && single.String() != "" {
			return splitCommaList(single.String())
		}
	}
	return nil
}

type novelUserWire struct {
	UserID     flexString `json:"user_id"`
	UserName   string     `json:"user_name"`
	UserAvatar string     `json:"user_avatar"`
	ExpandUser string     `json:"expand_user_avatar"`
}

func (u novelUserWire) avatar() string {
	// 实测小说 ugc 评论 user_avatar 与 expand_user_avatar 常同为
	// .heic（打码时无签名默认头像、真头像时签名链），没有
	// jpeg/png 版字段；只剩 .heic 时走 heicAvatarFallback（无
	// 签名换 .png 模板、签名原样透传），而不是丢弃成空串让
	// App 只剩首字占位（书评/回复/详情预览头像不加载的根因）。
	avatar := u.UserAvatar
	if avatar == "" {
		avatar = u.ExpandUser
	} else if isHeicURL(avatar) && u.ExpandUser != "" && !isHeicURL(u.ExpandUser) {
		avatar = u.ExpandUser
	}
	return httpsURL(heicAvatarFallback(avatar))
}

// novelImageWire 是 ugc 条目顶层 image_data[] 的一项（书评实测
// 2026-12-25 probe-reviews2 样本：web_uri 是 300 宽缩略图、
// expand_web_url 是原图，width/height 实测为 0；同条目另有平行的
// image_url[]（缩略图）与 expand_image_url[]（原图）数组）。
type novelImageWire struct {
	WebURI       string    `json:"web_uri"`
	WebURL       string    `json:"web_url"`
	ExpandWebURL string    `json:"expand_web_url"`
	Width        flexInt64 `json:"width"`
	Height       flexInt64 `json:"height"`
}

// novelImages 把 ugc 条目的附图转成模型形：优先 image_data[]（带
// 尺寸），为空时退到平行的 image_url[]/expand_image_url[] 按下标
// 配对。纯贴纸条目 text 为空、只有图，调用方不能按 text 丢弃。
func novelImages(data []novelImageWire, thumbs, fulls []string) []model.CommentImage {
	var out []model.CommentImage
	for _, im := range data {
		thumb := httpsURL(im.WebURI)
		full := httpsURL(im.ExpandWebURL)
		if full == "" {
			full = httpsURL(im.WebURL)
		}
		if thumb == "" {
			thumb = full
		}
		if full == "" {
			full = thumb
		}
		if thumb == "" {
			continue
		}
		out = append(out, model.CommentImage{
			URL: thumb, FullURL: full,
			Width: int(im.Width), Height: int(im.Height),
		})
	}
	if len(out) > 0 {
		return out
	}
	for i, t := range thumbs {
		thumb := httpsURL(t)
		full := ""
		if i < len(fulls) {
			full = httpsURL(fulls[i])
		}
		if thumb == "" {
			thumb = full
		}
		if full == "" {
			full = thumb
		}
		if thumb == "" {
			continue
		}
		out = append(out, model.CommentImage{URL: thumb, FullURL: full})
	}
	// 只有原图数组时也不能丢。
	if len(out) == 0 {
		for _, f := range fulls {
			if u := httpsURL(f); u != "" {
				out = append(out, model.CommentImage{URL: u, FullURL: u})
			}
		}
	}
	return out
}

// novelReplyWire 是 ugc 回复条目的统一线形：书评内嵌预览
// detail_reply_list、book_detail 的 comment.reply_list（二级）、
// reply/book_detail 的 data.reply_list（三级）与二级条目内嵌的
// sub_reply 三级预览同形（2026-12-25 匿名实测）。reply_cnt 是
// 下挂三级数；sub_reply 仅二级全量条目带（至多 10 条）。
type novelReplyWire struct {
	ReplyID          flexString       `json:"reply_id"`
	Text             string           `json:"text"`
	DiggCount        flexInt64        `json:"digg_count"`
	ReplyCnt         flexInt64        `json:"reply_cnt"`
	CreateTimestamp  flexInt64        `json:"create_timestamp"`
	Level            flexInt          `json:"level"`
	ServiceID        flexInt          `json:"service_id"`
	ReplyToCommentID flexString       `json:"reply_to_comment_id"`
	ReplyToReplyID   flexString       `json:"reply_to_reply_id"`
	UserInfo         novelUserWire    `json:"user_info"`
	SubReply         []novelReplyWire `json:"sub_reply"`
	ImageData        []novelImageWire `json:"image_data"`
	ImageURL         []string         `json:"image_url"`
	ExpandImageURL   []string         `json:"expand_image_url"`
}

func (r novelReplyWire) toModel() model.NovelCommentReply {
	out := model.NovelCommentReply{
		ID:               r.ReplyID.String(),
		Text:             r.Text,
		DiggCount:        int64(r.DiggCount),
		ReplyCount:       int64(r.ReplyCnt),
		CreateTimestamp:  int64(r.CreateTimestamp),
		UserID:           r.UserInfo.UserID.String(),
		UserName:         r.UserInfo.UserName,
		UserAvatar:       r.UserInfo.avatar(),
		Level:            int(r.Level),
		ServiceID:        int(r.ServiceID),
		ReplyToCommentID: r.ReplyToCommentID.String(),
		ReplyToReplyID:   r.ReplyToReplyID.String(),
		Images:           novelImages(r.ImageData, r.ImageURL, r.ExpandImageURL),
	}
	for _, s := range r.SubReply {
		if s.ReplyID.String() == "" && s.Text == "" &&
			len(novelImages(s.ImageData, s.ImageURL, s.ExpandImageURL)) == 0 {
			continue
		}
		out.SubReplies = append(out.SubReplies, s.toModel())
	}
	return out
}

func novelReplyItems(wires []novelReplyWire) []model.NovelCommentReply {
	out := []model.NovelCommentReply{}
	for _, r := range wires {
		if r.ReplyID.String() == "" && r.Text == "" &&
			len(novelImages(r.ImageData, r.ImageURL, r.ExpandImageURL)) == 0 {
			continue
		}
		out = append(out, r.toModel())
	}
	return out
}

// ParseNovelCommentReplies 读 novel_comment/book_detail/v1/ 信封：
// 一条书评的二级回复全量一页在 data.comment.reply_list，
// data.reply_count/has_more/next_offset 是分页口径（服务端热度序
// 分页，顺序原样保留上游不重排）。comment 本体不回传，调用方已有。
func ParseNovelCommentReplies(raw []byte) (*model.NovelReplyPage, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    struct {
			Comment struct {
				ReplyList []novelReplyWire `json:"reply_list"`
			} `json:"comment"`
			ReplyCount flexInt64 `json:"reply_count"`
			HasMore    flexBool  `json:"has_more"`
			NextOffset flexInt   `json:"next_offset"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if err := checkEnvelopeCode("novel comment replies", env.Code, env.Message); err != nil {
		return nil, err
	}
	return &model.NovelReplyPage{
		Items:      novelReplyItems(env.Data.Comment.ReplyList),
		Total:      int64(env.Data.ReplyCount),
		HasMore:    bool(env.Data.HasMore),
		NextOffset: int(env.Data.NextOffset),
	}, nil
}

// ParseNovelReplyReplies 读 ugc/reply/book_detail/v1/ 信封：锚定
// 一条二级回复的三级全量一页在 data.reply_list（平铺，互回靠
// reply_to_reply_id 指认），data.count 是总数，顺序原样保留
// 上游（服务端本身时间正序）不重排。data.book_reply 是锚点
// 本体，不回传。
func ParseNovelReplyReplies(raw []byte) (*model.NovelReplyPage, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    struct {
			ReplyList  []novelReplyWire `json:"reply_list"`
			Count      flexInt64        `json:"count"`
			HasMore    flexBool         `json:"has_more"`
			NextOffset flexInt          `json:"next_offset"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if err := checkEnvelopeCode("novel reply replies", env.Code, env.Message); err != nil {
		return nil, err
	}
	return &model.NovelReplyPage{
		Items:      novelReplyItems(env.Data.ReplyList),
		Total:      int64(env.Data.Count),
		HasMore:    bool(env.Data.HasMore),
		NextOffset: int(env.Data.NextOffset),
	}, nil
}

// ParseNovelCommentPage reads a ugc/novel_comment/{book,item}/v1/
// envelope (same comment array shape both sides; book side adds
// score_cnt/context). Empty comment lists are a normal state.
func ParseNovelCommentPage(raw []byte) (*model.NovelCommentPage, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    struct {
			Comment []struct {
				CommentID       flexString       `json:"comment_id"`
				GroupID         flexString       `json:"group_id"`
				BookID          flexString       `json:"book_id"`
				ItemID          flexString       `json:"item_id"`
				Text            string           `json:"text"`
				Score           flexScore        `json:"score"`
				DiggCount       flexInt64        `json:"digg_count"`
				ReplyCount      flexInt64        `json:"reply_count"`
				CreateTimestamp flexInt64        `json:"create_timestamp"`
				Level           flexInt          `json:"level"`
				ServiceID       flexInt          `json:"service_id"`
				UserInfo        novelUserWire    `json:"user_info"`
				DetailReplies   []novelReplyWire `json:"detail_reply_list"`
				ImageData       []novelImageWire `json:"image_data"`
				ImageURL        []string         `json:"image_url"`
				ExpandImageURL  []string         `json:"expand_image_url"`
			} `json:"comment"`
			CommentCnt flexInt64 `json:"comment_cnt"`
			ScoreCnt   flexInt64 `json:"score_cnt"`
			HasMore    flexBool  `json:"has_more"`
			NextOffset flexInt   `json:"next_offset"`
			Context    string    `json:"context"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if err := checkEnvelopeCode("novel comment", env.Code, env.Message); err != nil {
		return nil, err
	}
	out := &model.NovelCommentPage{
		Items:      []model.NovelComment{},
		Total:      int64(env.Data.CommentCnt),
		ScoreCount: int64(env.Data.ScoreCnt),
		HasMore:    bool(env.Data.HasMore),
		NextOffset: int(env.Data.NextOffset),
		Context:    env.Data.Context,
	}
	for _, cm := range env.Data.Comment {
		images := novelImages(cm.ImageData, cm.ImageURL, cm.ExpandImageURL)
		if cm.CommentID.String() == "" && cm.Text == "" && len(images) == 0 {
			continue
		}
		item := model.NovelComment{
			ID:              cm.CommentID.String(),
			GroupID:         cm.GroupID.String(),
			BookID:          cm.BookID.String(),
			ItemID:          cm.ItemID.String(),
			Text:            cm.Text,
			Score:           float64(cm.Score),
			DiggCount:       int64(cm.DiggCount),
			ReplyCount:      int64(cm.ReplyCount),
			CreateTimestamp: int64(cm.CreateTimestamp),
			UserID:          cm.UserInfo.UserID.String(),
			UserName:        cm.UserInfo.UserName,
			UserAvatar:      cm.UserInfo.avatar(),
			Level:           int(cm.Level),
			ServiceID:       int(cm.ServiceID),
			Images:          images,
		}
		if len(cm.DetailReplies) > 0 {
			item.Replies = novelReplyItems(cm.DetailReplies)
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

// ParseBookAdaptations 解析 recommend_data_plan（source=5）响应：
// data.cell_data 里 show_type=376「关联作品」格的 video_data 是
// 改编短剧/漫剧列表（原序即服务端排序），book_data（有声版）
// 不在此列。data.show=false（无改编/来源不命中）或格子缺失时
// 返回空列表而非错误。虚拍短剧（content_type=1002）按官方
// requestAdaptIp 同口径排除。
func ParseBookAdaptations(raw []byte) ([]model.BookAdaptation, error) {
	var env struct {
		Code int `json:"code"`
		Data struct {
			Show     *bool `json:"show"`
			CellData []struct {
				ShowType  int `json:"show_type"`
				VideoData []struct {
					SeriesID    flexString `json:"series_id"`
					Title       string     `json:"title"`
					Cover       string     `json:"cover"`
					ContentType flexInt    `json:"content_type"`
					EpisodeCnt  flexInt    `json:"episode_cnt"`
					Score       flexString `json:"score"`
					PlayCnt     flexInt64  `json:"play_cnt"`
					Vertical    flexBool   `json:"vertical"`
					VideoDetail struct {
						SeriesCover string `json:"series_cover"`
					} `json:"video_detail"`
				} `json:"video_data"`
			} `json:"cell_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code != 0 {
		return nil, fmt.Errorf("book adaptations: code %d", env.Code)
	}
	out := []model.BookAdaptation{}
	if env.Data.Show != nil && !*env.Data.Show {
		return out, nil
	}
	seen := map[string]bool{}
	for _, cell := range env.Data.CellData {
		if cell.ShowType != 376 {
			continue
		}
		for _, v := range cell.VideoData {
			id := v.SeriesID.String()
			if id == "" || seen[id] || int(v.ContentType) == 1002 {
				continue
			}
			seen[id] = true
			cover := v.Cover
			if cover == "" {
				cover = v.VideoDetail.SeriesCover
			}
			out = append(out, model.BookAdaptation{
				SeriesID:     id,
				Title:        v.Title,
				Cover:        cover,
				ContentType:  int(v.ContentType),
				EpisodeCount: int(v.EpisodeCnt),
				Score:        v.Score.String(),
				PlayCount:    int64(v.PlayCnt),
				Vertical:     bool(v.Vertical),
			})
		}
	}
	return out, nil
}

// ParsePlanAdaptations 解析 plan（detail_page_more_related）响应里
// show_type=547「相关作品」格的 video_data 为改编条目：与
// ParsePlanRelated 同源，但保留 content_type/play_cnt，且不分
// 家族季/同IP——「更多改编」要的是同 IP 全部季（年番各季等），
// recommend_data_plan source=5 匿名只下发 12 部精选（2026-12-25
// 《序列：吃神者》实测：has_more=false、offset/limit/count 均不
// 扩列，年番 8 季不在内），完整 IP 清单在以任一改编剧为锚的
// plan 547 格里（同日实测 25 条含年番全季）。预约壳
// （episode_cnt=0 / content_type=1007 预告）与虚拍（1002）排除：
// 改编面板只列已上线可看的。格子缺失返回空列表而非错误。
func ParsePlanAdaptations(raw []byte) ([]model.BookAdaptation, error) {
	var env struct {
		Code int `json:"code"`
		Data any `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code != 0 {
		return nil, fmt.Errorf("plan adaptations: code %d", env.Code)
	}
	var slot map[string]any
	var find func(v any) bool
	find = func(v any) bool {
		switch t := v.(type) {
		case map[string]any:
			if st, ok := t["show_type"].(float64); ok && st == 547 {
				slot = t
				return true
			}
			for _, child := range t {
				if find(child) {
					return true
				}
			}
		case []any:
			for _, child := range t {
				if find(child) {
					return true
				}
			}
		}
		return false
	}
	if !find(env.Data) {
		return []model.BookAdaptation{}, nil
	}
	items, _ := slot["video_data"].([]any)
	out := make([]model.BookAdaptation, 0, len(items))
	seen := map[string]bool{}
	for _, it := range items {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		str := func(k string) string {
			s, _ := m[k].(string)
			return s
		}
		num := func(k string) int64 {
			f, _ := m[k].(float64)
			return int64(f)
		}
		id := str("series_id")
		ct := int(num("content_type"))
		eps := int(num("episode_cnt"))
		if id == "" || seen[id] || eps <= 0 || ct == 1002 || ct == 1007 {
			continue
		}
		seen[id] = true
		out = append(out, model.BookAdaptation{
			SeriesID:     id,
			Title:        str("title"),
			Cover:        str("cover"),
			ContentType:  ct,
			EpisodeCount: eps,
			Score:        str("score"),
			PlayCount:    num("play_cnt"),
			Vertical:     m["vertical"] == true,
		})
	}
	return out, nil
}

// ParseChapterSummaries 读 reader/item_summary/mget/v1/ 信封：
// data.summary_item_data[]={item_id,summary,is_review}，顺序与
// 请求无关（2026-12-26 匿名实测），调用方按 ItemID 对齐。
// 空列表是正常态（该批无摘要），不报错。
func ParseChapterSummaries(raw []byte) ([]model.ChapterSummary, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    struct {
			Items []struct {
				ItemID   flexString `json:"item_id"`
				Summary  string     `json:"summary"`
				IsReview flexBool   `json:"is_review"`
			} `json:"summary_item_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if err := checkEnvelopeCode("chapter summaries", env.Code, env.Message); err != nil {
		return nil, err
	}
	out := make([]model.ChapterSummary, 0, len(env.Data.Items))
	for _, it := range env.Data.Items {
		if it.ItemID.String() == "" {
			continue
		}
		out = append(out, model.ChapterSummary{
			ItemID:   it.ItemID.String(),
			Summary:  it.Summary,
			IsReview: bool(it.IsReview),
		})
	}
	return out, nil
}
