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
	if avatar == "" || isHeicURL(avatar) {
		if w.AuthorInfo.ExpandUser != "" {
			avatar = w.AuthorInfo.ExpandUser
		}
	}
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
		out.Volumes = append(out.Volumes, model.BookVolume{
			CatalogID: vol.CatalogID.String(),
			Title:     vol.CatalogTitle,
			ItemIDs:   parseIDList(vol.ItemIDs, vol.ItemID),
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
	avatar := u.UserAvatar
	if avatar == "" || isHeicURL(avatar) {
		if u.ExpandUser != "" {
			avatar = u.ExpandUser
		}
	}
	if isHeicURL(avatar) {
		return ""
	}
	return httpsURL(avatar)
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
				CommentID       flexString    `json:"comment_id"`
				GroupID         flexString    `json:"group_id"`
				BookID          flexString    `json:"book_id"`
				ItemID          flexString    `json:"item_id"`
				Text            string        `json:"text"`
				Score           flexScore     `json:"score"`
				DiggCount       flexInt64     `json:"digg_count"`
				ReplyCount      flexInt64     `json:"reply_count"`
				CreateTimestamp flexInt64     `json:"create_timestamp"`
				Level           flexInt       `json:"level"`
				ServiceID       flexInt       `json:"service_id"`
				UserInfo        novelUserWire `json:"user_info"`
				DetailReplies   []struct {
					ReplyID          flexString    `json:"reply_id"`
					Text             string        `json:"text"`
					DiggCount        flexInt64     `json:"digg_count"`
					CreateTimestamp  flexInt64     `json:"create_timestamp"`
					ReplyToCommentID flexString    `json:"reply_to_comment_id"`
					UserInfo         novelUserWire `json:"user_info"`
				} `json:"detail_reply_list"`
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
		if cm.CommentID.String() == "" && cm.Text == "" {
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
		}
		for _, r := range cm.DetailReplies {
			item.Replies = append(item.Replies, model.NovelCommentReply{
				ID:               r.ReplyID.String(),
				Text:             r.Text,
				DiggCount:        int64(r.DiggCount),
				CreateTimestamp:  int64(r.CreateTimestamp),
				UserID:           r.UserInfo.UserID.String(),
				UserName:         r.UserInfo.UserName,
				UserAvatar:       r.UserInfo.avatar(),
				ReplyToCommentID: r.ReplyToCommentID.String(),
			})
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
