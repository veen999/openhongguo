package protocol

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// seasonTitleIndexRe 匹配标题末尾的「第X季」（X 为阿拉伯数字或中文数字）。
var seasonTitleIndexRe = regexp.MustCompile(`第\s*([0-9]+|[一二三四五六七八九十百]+)\s*季\s*$`)

// effectiveSeasonIndex 保证季序号可用：平台对刚上线的季会把 season_index
// 下发为 0 并把该行插到季表最前面（2026-12-05 实测《废土黑作坊》第三季），
// 原样透传会让排序与「第X季」标注全乱。raw>0 时以平台为准；否则从标题的
// 「第X季」反推；标题也推不出时原样返回（调用方再兜底）。
func effectiveSeasonIndex(title string, raw int) int {
	if raw > 0 {
		return raw
	}
	m := seasonTitleIndexRe.FindStringSubmatch(strings.TrimSpace(title))
	if m == nil {
		return raw
	}
	if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
		return n
	}
	if n := chineseNumberValue(m[1]); n > 0 {
		return n
	}
	return raw
}

// httpsURL 把图片链接由 http 升为 https：App 的 Manifest 禁了明文流量
// （usesCleartextTraffic=false），http 图片在端内永远加载失败；平台的
// 图片 CDN（fqnovelpic / byteimg）均支持 https，实测 http 会 301 到 https。
func httpsURL(u string) string {
	if strings.HasPrefix(u, "http://") {
		return "https://" + u[len("http://"):]
	}
	return u
}

// isHeicURL 判断头像链接是否以 .heic 结尾（问号前的路径部分）。
func isHeicURL(u string) bool {
	if i := strings.Index(u, "?"); i >= 0 {
		u = u[:i]
	}
	return strings.HasSuffix(strings.ToLower(u), ".heic")
}

// heicAvatarFallback 处理只有 .heic 版的头像链接。小说 ugc 评论的
// user_avatar 与 expand_user_avatar 实测（2026-12-25
// probe-reviews2）经常是同一个无签名 byteimg 链接
// （…/img/novel-static/<hash>~tplv-obj.heic，默认头像），没有
// jpeg/png 版字段可换；此前直接丢弃成空串，App 只剩首字占位。
// byteimg/fqnovelpic 的 ~tplv- 模板靠扩展名选输出格式——同模板
// .heic/.png 成对下发有实测样本（…~tplv-1yzifmftcy-expand:200:0:0
// 的 user_avatar=.heic、expand_user_avatar=.png）——故无签名时把
// 扩展名换成 .png 取同图。带签名的链接改路径会使签名失效
// （x-signature 覆盖路径，2026-12-26 实测换 .jpeg/.png、去签名、
// 换 byteimg 域名全 403），而小说书评真头像恰是这种签名 .heic
// （user_avatar 与 expand 同为 …~tplv-s85hriknmn-jpeg-v1:144:0
// .heic?x-signature=…，无 jpeg 版），原链本身 200 image/heic，
// 故签名 .heic 原样透传给调用方解码（App Coil/ImageDecoder
// Android 9+ 可解，封面/评论附图同口径），不再丢弃成空串让
// 头像只剩首字。非 tplv 模板的 .heic 同理不臆测格式转换、原样
// 透传。
func heicAvatarFallback(u string) string {
	if !isHeicURL(u) {
		return u
	}
	if strings.Contains(u, "x-signature=") || strings.Contains(u, "signature=") {
		return u
	}
	path, query := u, ""
	if i := strings.Index(u, "?"); i >= 0 {
		path, query = u[:i], u[i:]
	}
	host := path
	if i := strings.Index(host, "://"); i >= 0 {
		host = host[i+3:]
	}
	if i := strings.Index(host, "/"); i >= 0 {
		host = host[:i]
	}
	if !strings.Contains(path, "~tplv-") ||
		!(strings.HasSuffix(host, "byteimg.com") || strings.HasSuffix(host, "fqnovelpic.com")) {
		return u
	}
	return path[:len(path)-len(".heic")] + ".png" + query
}

// chineseNumberValue 解析一..九十九类的中文数字（季号够用，兼顾百位）。
func chineseNumberValue(s string) int {
	digits := map[rune]int{'一': 1, '二': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9}
	total, current := 0, 0
	for _, r := range s {
		switch r {
		case '十':
			if current == 0 {
				current = 1
			}
			total += current * 10
			current = 0
		case '百':
			if current == 0 {
				current = 1
			}
			total += current * 100
			current = 0
		default:
			if d, ok := digits[r]; ok {
				current = d
			}
		}
	}
	return total + current
}

// CatalogPage is a parsed anonymous catalog response.
type CatalogPage struct {
	Items      []model.SeriesSummary
	HasMore    bool
	NextOffset int
	// SessionID is the feed handle returned with a cell/change page.
	// It is a continuation value, not an account credential.
	SessionID string
}

type flexString string

func (f *flexString) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = flexString(s)
		return nil
	}
	*f = flexString(b)
	return nil
}

func (f flexString) String() string { return strings.TrimSpace(string(f)) }

// flexInt reads a JSON number or a numeric string. A missing or non-numeric
// value stays 0 so one count field cannot drop the rest of the page.
type flexInt int

func (f *flexInt) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return nil
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil
		}
		*f = flexInt(n)
		return nil
	}
	var n int
	if err := json.Unmarshal(b, &n); err != nil {
		return nil
	}
	*f = flexInt(n)
	return nil
}

// flexInt64 reads a JSON number or a numeric string for unix-second fields.
type flexInt64 int64

func (f *flexInt64) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return nil
		}
		if n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil {
			*f = flexInt64(n)
		}
		return nil
	}
	var n float64
	if err := json.Unmarshal(b, &n); err != nil {
		return nil
	}
	*f = flexInt64(n)
	return nil
}

type subTitleItem struct {
	Content  string `json:"content"`
	DataType int    `json:"data_type"`
}

type categoryName struct {
	Name string `json:"name"`
}

// flexScore 是评分字段：搜索面给字符串（"8.2"），榜单面给数字（8.4）。
type flexScore float64

func (f *flexScore) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	s = strings.Trim(s, `"`)
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		*f = 0
		return nil
	}
	*f = flexScore(n)
	return nil
}

// flexCategories 是分类列表：有的面给数组，有的面给 JSON 编码的字符串。
type flexCategories []categoryName

func (f *flexCategories) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		*f = nil
		return nil
	}
	if s[0] == '"' {
		var inner string
		if err := json.Unmarshal(b, &inner); err != nil {
			*f = nil
			return nil
		}
		s = inner
	}
	var list []categoryName
	if err := json.Unmarshal([]byte(s), &list); err != nil {
		*f = nil
		return nil
	}
	*f = list
	return nil
}

type catalogVideo struct {
	SeriesID          flexString     `json:"series_id"`
	Title             string         `json:"title"`
	Cover             string         `json:"cover"`
	VideoDesc         string         `json:"video_desc"`
	Score             flexScore      `json:"score"`
	PlayCnt           flexInt64      `json:"play_cnt"`
	VideoPlatform     int            `json:"video_platform"`
	SubTitleList      []subTitleItem `json:"sub_title_list"`
	SecondaryInfoList []subTitleItem `json:"secondary_info_list"`
	RecTags           []subTitleItem `json:"rec_tags"`
	RecText           string         `json:"rec_text"`
	CategorySchema    flexCategories `json:"category_schema"`
	ContentType       int            `json:"content_type"`
	// AlbumInfo 只在 UGC 合集格子里出现：这类结果没有 video_detail，
	// 标题/封面/集数都在 album_info 里（content_type 1003）。
	AlbumInfo struct {
		ID           flexString `json:"album_id_str"`
		NumericID    flexString `json:"album_id"`
		Title        string     `json:"title"`
		Intro        string     `json:"intro"`
		Cover        string     `json:"cover"`
		EpisodeCount int        `json:"episode_cnt"`
	} `json:"album_info"`
	VideoDetail struct {
		Title          string            `json:"series_title"`
		Intro          string            `json:"series_intro"`
		Cover          string            `json:"series_cover"`
		EpisodeCount   int               `json:"episode_cnt"`
		VideoList      []json.RawMessage `json:"video_list"`
		Cards          []seriesCard      `json:"video_detail_list"`
		SeriesPlayCnt  flexInt64         `json:"series_play_cnt"`
		CategorySchema flexCategories    `json:"category_schema"`
		VideoPlatform  int               `json:"video_platform"`
	} `json:"video_detail"`
}

// enrichSummary 把列表原始行里的热度/评分/标签/播放量/平台补进 SeriesSummary。
// 不同列表面（推荐流、搜索、榜单）字段位置不同，逐个来源兜底，缺失保持零值。
func enrichSummary(s *model.SeriesSummary, v catalogVideo) {
	if s.Rating == "" && v.Score > 0 {
		s.Rating = strconv.FormatFloat(float64(v.Score), 'f', -1, 64)
	}
	if s.Tags == "" {
		names := make([]string, 0, 4)
		for _, c := range v.CategorySchema {
			if c.Name != "" {
				names = append(names, c.Name)
			}
		}
		if len(names) == 0 {
			for _, c := range v.VideoDetail.CategorySchema {
				if c.Name != "" {
					names = append(names, c.Name)
				}
			}
		}
		if len(names) == 0 {
			for _, it := range v.SubTitleList {
				if it.DataType == 3 && it.Content != "" {
					names = append(names, it.Content)
				}
			}
		}
		if len(names) > 0 {
			s.Tags = strings.Join(names, "·")
		}
	}
	if s.HeatText == "" && v.RecText != "" {
		s.HeatText = v.RecText
	}
	if s.HeatText == "" {
		for _, it := range v.SecondaryInfoList {
			if it.DataType == 1 && it.Content != "" {
				s.HeatText = it.Content
				break
			}
		}
	}
	if s.HeatText == "" {
		for _, it := range v.SubTitleList {
			if it.DataType == 27 && it.Content != "" {
				s.HeatText = it.Content
				if !strings.Contains(s.HeatText, "热度") {
					s.HeatText += "热度"
				}
				break
			}
		}
	}
	if s.HeatText == "" {
		for _, it := range v.RecTags {
			if it.Content != "" {
				s.HeatText = it.Content
				break
			}
		}
	}
	if s.PlayCount == 0 {
		s.PlayCount = int64(v.PlayCnt)
	}
	if s.PlayCount == 0 {
		s.PlayCount = int64(v.VideoDetail.SeriesPlayCnt)
	}
	if s.Platform == 0 {
		s.Platform = v.VideoPlatform
	}
	if s.Platform == 0 {
		s.Platform = v.VideoDetail.VideoPlatform
	}
	if s.CoverURL == "" {
		s.CoverURL = v.Cover
	}
	if s.Description == "" {
		s.Description = v.VideoDesc
	}
}

// enrichCard 把详情卡（video_detail_list）的分类标签补进 SeriesSummary。
func enrichCard(s *model.SeriesSummary, card seriesCard) {
	if s.PlayCount == 0 && card.SeriesPlayCnt > 0 {
		s.PlayCount = int64(card.SeriesPlayCnt)
	}
	if s.Tags != "" {
		return
	}
	names := make([]string, 0, 4)
	for _, c := range card.CategorySchema {
		if c.Name != "" {
			names = append(names, c.Name)
		}
	}
	if len(names) > 0 {
		s.Tags = strings.Join(names, "·")
	}
}

type seriesCard struct {
	SeriesID       flexString     `json:"series_id"`
	SeriesIDStr    flexString     `json:"series_id_str"`
	Title          string         `json:"series_title"`
	Intro          string         `json:"series_intro"`
	Cover          string         `json:"series_cover"`
	EpisodeCount   int            `json:"episode_cnt"`
	CategorySchema flexCategories `json:"category_schema"`
	SeriesPlayCnt  flexInt64      `json:"series_play_cnt"`
}

type cellDetail struct {
	Cards []seriesCard `json:"video_detail_list"`
}

type catalogBook struct {
	BookID      flexString `json:"book_id"`
	Name        string     `json:"book_name"`
	Abstract    string     `json:"abstract"`
	Cover       string     `json:"thumb_url"`
	SerialCount flexInt    `json:"serial_count"`
}

type catalogUser struct {
	UserID flexString `json:"user_id"`
	Base   struct {
		Name string `json:"user_name"`
	} `json:"base_info"`
}

type catalogPost struct {
	PostID flexString `json:"post_id"`
	Title  string     `json:"title"`
}

type catalogCell struct {
	CellIDStr   flexString    `json:"cell_id_str"`
	ShowType    int           `json:"show_type"`
	CellData    []catalogCell `json:"cell_data"`
	VideoData   videoList     `json:"video_data"`
	VideoDetail *cellDetail   `json:"video_detail"`
	Books       bookList      `json:"book_data"`
}

// videoList accepts video_data as one object or as an array.
type videoList []catalogVideo

func (v *videoList) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	switch b[0] {
	case '[':
		var many []catalogVideo
		if err := json.Unmarshal(b, &many); err != nil {
			return err
		}
		*v = many
	case '{':
		var one catalogVideo
		if err := json.Unmarshal(b, &one); err != nil {
			return err
		}
		*v = videoList{one}
	default:
		return fmt.Errorf("video_data")
	}
	return nil
}

// bookList accepts book_data as one object or as an array.
type bookList []catalogBook

func (b *bookList) UnmarshalJSON(raw []byte) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	switch raw[0] {
	case '[':
		var many []catalogBook
		if err := json.Unmarshal(raw, &many); err != nil {
			return err
		}
		*b = many
	case '{':
		var one catalogBook
		if err := json.Unmarshal(raw, &one); err != nil {
			return err
		}
		*b = bookList{one}
	default:
		return fmt.Errorf("book_data")
	}
	return nil
}

// postList accepts post_data as one object or as an array.
type postList []catalogPost

func (p *postList) UnmarshalJSON(raw []byte) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	switch raw[0] {
	case '[':
		var many []catalogPost
		if err := json.Unmarshal(raw, &many); err != nil {
			return err
		}
		*p = many
	case '{':
		var one catalogPost
		if err := json.Unmarshal(raw, &one); err != nil {
			return err
		}
		*p = postList{one}
	default:
		return fmt.Errorf("post_data")
	}
	return nil
}

// ParseDiscover reads the 推荐 tab (video_feed, 16) from a bookmall response.
func ParseDiscover(raw []byte) (*CatalogPage, error) {
	return ParseDiscoverTab(raw, 16)
}

// ParseDiscoverTab reads one bookmall tab_type into public series ids and titles.
func ParseDiscoverTab(raw []byte, tabType int) (*CatalogPage, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    struct {
			TabItems []struct {
				TabType int           `json:"tab_type"`
				HasMore bool          `json:"has_more"`
				Cells   []catalogCell `json:"cell_data"`
			} `json:"tab_item"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("catalog code %s", env.Code.String())
	}
	page := &CatalogPage{Items: []model.SeriesSummary{}}
	for _, tab := range env.Data.TabItems {
		if tab.TabType != tabType {
			continue
		}
		page.HasMore = tab.HasMore
		for _, cell := range tab.Cells {
			appendCatalogCell(page, cell)
		}
	}
	return page, nil
}

func appendCatalogCell(page *CatalogPage, cell catalogCell) {
	for _, v := range cell.VideoData {
		title := v.VideoDetail.Title
		if title == "" {
			title = v.Title
		}
		id := v.SeriesID.String()
		if id == "" || title == "" {
			continue
		}
		count := v.VideoDetail.EpisodeCount
		if count == 0 {
			count = len(v.VideoDetail.VideoList)
		}
		summaryItem := model.SeriesSummary{
			ID: id, Title: title, Description: v.VideoDetail.Intro,
			CoverURL: v.VideoDetail.Cover, EpisodeCount: count,
		}
		enrichSummary(&summaryItem, v)
		page.Items = append(page.Items, summaryItem)
	}
	if cell.VideoDetail != nil {
		for _, card := range cell.VideoDetail.Cards {
			id := card.SeriesIDStr.String()
			if id == "" {
				id = card.SeriesID.String()
			}
			if id == "" || card.Title == "" {
				continue
			}
			cardItem := model.SeriesSummary{
				ID: id, Title: card.Title, Description: card.Intro,
				CoverURL: card.Cover, EpisodeCount: card.EpisodeCount,
			}
			enrichCard(&cardItem, card)
			page.Items = append(page.Items, cardItem)
		}
	}
	for _, book := range cell.Books {
		appendBook(page, book)
	}
	for _, nested := range cell.CellData {
		appendCatalogCell(page, nested)
	}
}

func appendBook(page *CatalogPage, book catalogBook) {
	id := book.BookID.String()
	title := strings.TrimSpace(book.Name)
	if id == "" || title == "" {
		return
	}
	page.Items = append(page.Items, model.SeriesSummary{
		ID: id, Title: title, Description: strings.TrimSpace(book.Abstract),
		CoverURL: book.Cover, EpisodeCount: int(book.SerialCount),
	})
}

// DiscoverContinuation reads the unlimited-feed handle from a bookmall tab response.
// The 推荐 tab (type 16) names that container and returns only its first cards.
func DiscoverContinuation(raw []byte) (FeedContinuation, bool) {
	return DiscoverContinuationTab(raw, 16)
}

// DiscoverContinuationTab reads the unlimited-feed handle for one bookmall tab.
func DiscoverContinuationTab(raw []byte, tabType int) (FeedContinuation, bool) {
	var env struct {
		Data struct {
			Tabs []struct {
				TabType  int           `json:"tab_type"`
				Session  string        `json:"session_id"`
				Template int           `json:"client_template"`
				Cells    []catalogCell `json:"cell_data"`
			} `json:"tab_item"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return FeedContinuation{}, false
	}
	var fallback FeedContinuation
	var haveFallback bool
	for _, tab := range env.Data.Tabs {
		if tab.TabType != tabType || tab.Session == "" {
			continue
		}
		for _, cell := range tab.Cells {
			id := cell.CellIDStr.String()
			if id == "" || cell.ShowType == 0 {
				continue
			}
			next := FeedContinuation{
				CellID: id, SessionID: tab.Session,
				ShowType: strconv.Itoa(cell.ShowType), TabType: strconv.Itoa(tab.TabType),
			}
			if tab.Template > 0 {
				next.ClientTemplate = strconv.Itoa(tab.Template)
			}
			// A cell with nested cards is the unlimited feed. A childless
			// cell is only used when the tab has no nested feed, which is
			// how 找剧 names its double-column page.
			if len(cell.CellData) > 0 {
				return next, true
			}
			if !haveFallback {
				fallback = next
				haveFallback = true
			}
		}
	}
	return fallback, haveFallback
}

// ParseCellChange reads the unlimited page from bookmall cell/change.
func ParseCellChange(raw []byte) (*CatalogPage, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    struct {
			HasMore    bool        `json:"has_more"`
			NextOffset int         `json:"next_offset"`
			Session    string      `json:"session_id"`
			View       catalogCell `json:"cell_view"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("catalog code %s", env.Code.String())
	}
	page := &CatalogPage{
		Items: []model.SeriesSummary{}, HasMore: env.Data.HasMore,
		NextOffset: env.Data.NextOffset, SessionID: env.Data.Session,
	}
	appendCatalogCell(page, env.Data.View)
	return page, nil
}

// ParseSearch reads short-play search results (SearchTabType.ShortPlay, 11).
func ParseSearch(raw []byte) (*CatalogPage, error) {
	return ParseSearchTab(raw, 11)
}

// ParseSearchTab reads one search tab_type. Series cards keep series_title.
func ParseSearchTab(raw []byte, tabType int) (*CatalogPage, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Tabs    []struct {
			TabType    int  `json:"tab_type"`
			HasMore    bool `json:"has_more"`
			NextOffset int  `json:"next_offset"`
			Data       []struct {
				VideoData videoList     `json:"video_data"`
				Books     bookList      `json:"book_data"`
				Users     []catalogUser `json:"celebrity_user_list"`
				Posts     postList      `json:"post_data"`
			} `json:"data"`
		} `json:"search_tabs"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("search code %s", env.Code.String())
	}
	page := &CatalogPage{Items: []model.SeriesSummary{}}
	for _, tab := range env.Tabs {
		if tab.TabType != tabType {
			continue
		}
		page.HasMore = tab.HasMore
		page.NextOffset = tab.NextOffset
		for _, row := range tab.Data {
			for _, v := range row.VideoData {
				// UGC 合集格子（show_type 532）：没有 video_detail，
				// 标题/封面/集数在 album_info 里。此前这类格子被静默丢弃，
				// 于是《我的妹妹不可爱》这类合集在搜索里永远排不出来——
				// 服务端其实把它们放在结果最前面。只在本格子没有自带
				// 剧目载荷时才走合集分支，多季正剧仍走下面的 video_detail。
				aid := v.AlbumInfo.ID.String()
				if aid == "" {
					aid = v.AlbumInfo.NumericID.String()
				}
				if aid != "" && strings.TrimSpace(v.VideoDetail.Title) == "" && len(v.VideoDetail.Cards) == 0 {
					atitle := strings.TrimSpace(v.AlbumInfo.Title)
					if atitle == "" {
						atitle = strings.TrimSpace(v.Title)
					}
					if atitle != "" {
						albumItem := model.SeriesSummary{
							ID: aid, Title: atitle, Description: v.AlbumInfo.Intro,
							CoverURL: v.AlbumInfo.Cover, EpisodeCount: v.AlbumInfo.EpisodeCount,
						}
						if albumItem.Description == "" {
							albumItem.Description = v.VideoDesc
						}
						if albumItem.CoverURL == "" {
							albumItem.CoverURL = v.Cover
						}
						enrichSummary(&albumItem, v)
						// 合集是视频内容；video_platform 字段缺失会让
						// App 把它误判成小说，这里按 UGC 视频归类。
						albumItem.Platform = int(model.PlatformUGCVideo)
						page.Items = append(page.Items, albumItem)
						continue
					}
				}
				// Series cards carry video_detail.series_title. Query and
				// discussion cells reuse title without that field.
				// The 视频 tab nests the series title under video_detail_list.
				title := strings.TrimSpace(v.VideoDetail.Title)
				id := v.SeriesID.String()
				if id != "" && title != "" {
					searchItem := model.SeriesSummary{
						ID: id, Title: title, Description: v.VideoDetail.Intro, EpisodeCount: v.VideoDetail.EpisodeCount,
					}
					enrichSummary(&searchItem, v)
					page.Items = append(page.Items, searchItem)
					continue
				}
				for _, card := range v.VideoDetail.Cards {
					cid := card.SeriesIDStr.String()
					if cid == "" {
						cid = card.SeriesID.String()
					}
					ctitle := strings.TrimSpace(card.Title)
					if cid == "" || ctitle == "" {
						continue
					}
					searchCard := model.SeriesSummary{
						ID: cid, Title: ctitle, Description: card.Intro,
						CoverURL: card.Cover, EpisodeCount: card.EpisodeCount,
					}
					enrichCard(&searchCard, card)
					page.Items = append(page.Items, searchCard)
				}
			}
			for _, book := range row.Books {
				appendBook(page, book)
			}
			for _, user := range row.Users {
				id := user.UserID.String()
				name := strings.TrimSpace(user.Base.Name)
				if id == "" || name == "" {
					continue
				}
				page.Items = append(page.Items, model.SeriesSummary{ID: id, Title: name})
			}
			for _, post := range row.Posts {
				id := post.PostID.String()
				title := strings.TrimSpace(post.Title)
				if id == "" || title == "" {
					continue
				}
				page.Items = append(page.Items, model.SeriesSummary{ID: id, Title: title})
			}
		}
	}
	return page, nil
}

type wireEpisode struct {
	ID           flexString `json:"vid"`
	Number       int        `json:"vid_index"`
	Title        string     `json:"title"`
	Duration     int64      `json:"duration"`
	SeriesID     flexString `json:"series_id"`
	DisablePlay  bool       `json:"disable_play"`
	Vertical     bool       `json:"vertical"`
	IsNewlyUpd   bool       `json:"is_newly_update"`
	Cover        string     `json:"cover"`
	EpisodeCover string     `json:"episode_cover"`
	ContentType  int        `json:"content_type"`
	CommentCount int64      `json:"comment_count"`
	DiggCount    int64      `json:"digged_count"`
}

// wireSeriesPayload is one series of a detail response: the series and the
// novel it is adapted from.
type wireSeriesPayload struct {
	VideoData  wireSeriesData  `json:"video_data"`
	RelateBook *wireRelateBook `json:"video_relate_book"`
}

type wireSeriesData struct {
	ID          flexString    `json:"series_id_str"`
	NumericID   flexString    `json:"series_id"`
	Title       string        `json:"series_title"`
	Intro       string        `json:"series_intro"`
	Cover       string        `json:"series_cover"`
	Count       int           `json:"episode_cnt"`
	List        []wireEpisode `json:"video_list"`
	Status      int           `json:"series_status"`
	MultiSeason bool          `json:"is_multi_season"`
	SeasonIndex int           `json:"season_index"`
	AlbumID     flexString    `json:"related_album_id"`
	NovelID     flexString    `json:"related_novel_book_id"`
	SubTitles   []string      `json:"series_sub_title_list"`
	RightText   string        `json:"episode_right_text"`
	CreateTime  int64         `json:"create_time"`
	HotScore    int64         `json:"hot_score"`
	PlayCount   int64         `json:"series_play_cnt"`
	FollowCnt   int64         `json:"followed_cnt"`
	DiggCnt     int64         `json:"digg_cnt"`
	ContentTyp  int           `json:"content_type"`
	Platform    int           `json:"video_platform"`
	PayInfo     struct {
		PayType int `json:"pay_type"`
	} `json:"pay_info"`
	AgeGate struct {
		AgeGate int `json:"age_gate"`
	} `json:"age_gate_info"`
	SecondaryInfos []struct {
		Content  string `json:"content"`
		DataType int    `json:"data_type"`
		Schema   string `json:"schema"`
	} `json:"secondary_infos"`
}

// wireRelateBook is the source novel of a series (video_relate_book).
type wireRelateBook struct {
	ShowAt []int `json:"ShowInEpisodeIndex"`
	Book   struct {
		ID        flexString `json:"book_id"`
		Name      string     `json:"book_name"`
		ShortName string     `json:"book_short_name"`
		Status    flexString `json:"creation_status"`
		Reads     flexInt64  `json:"read_count"`
		Tags      string     `json:"tags"`
		Cover     string     `json:"thumb_url"`
	} `json:"book_info"`
}

// ParseSeries reads a video_detail response into the series and its episode list.
// Episode numbers shown to callers start at 1.
func ParseSeries(raw []byte) (*model.Series, []model.Episode, error) {
	var env struct {
		Code    flexString        `json:"code"`
		Message string            `json:"message"`
		Data    wireSeriesPayload `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, nil, fmt.Errorf("series code %s", env.Code.String())
	}
	return parseSeriesPayload(env.Data)
}

// ParseSeriesBatch reads a multi_video_detail response: the requested series
// keyed by ID. The service leaves out IDs it does not know.
func ParseSeriesBatch(raw []byte) (map[string]model.SeriesDetail, error) {
	var env struct {
		Code flexString                   `json:"code"`
		Data map[string]wireSeriesPayload `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("series code %s", env.Code.String())
	}
	out := make(map[string]model.SeriesDetail, len(env.Data))
	for key, payload := range env.Data {
		series, episodes, err := parseSeriesPayload(payload)
		if err != nil {
			return nil, fmt.Errorf("series %s: %w", key, err)
		}
		out[series.ID] = model.SeriesDetail{Series: series, Episodes: episodes}
	}
	return out, nil
}

// parseSeriesPayload reads one series and its episodes.
func parseSeriesPayload(payload wireSeriesPayload) (*model.Series, []model.Episode, error) {
	v := payload.VideoData
	id := v.ID.String()
	if id == "" {
		id = v.NumericID.String()
	}
	if id == "" || v.Title == "" {
		return nil, nil, fmt.Errorf("series response missing id or title")
	}
	series := &model.Series{SeriesSummary: model.SeriesSummary{
		ID: id, Title: v.Title, Description: v.Intro, CoverURL: v.Cover, EpisodeCount: v.Count,
		CoverExpiresAt: URLLifetime(v.Cover),
	}}
	series.Status = model.SeriesStatus(v.Status)
	series.PayType = model.PayType(v.PayInfo.PayType)
	series.ContentType = model.ContentType(v.ContentTyp)
	series.Platform = model.PlatformType(v.Platform)
	series.Heat = v.HotScore
	series.PlayCount = v.PlayCount
	series.FollowCount = v.FollowCnt
	series.DiggCount = v.DiggCnt
	series.RightText = strings.TrimSpace(v.RightText)
	series.Subtitles = trimAll(v.SubTitles)
	series.AgeGate = v.AgeGate.AgeGate
	series.IsMultiSeason = v.MultiSeason
	series.SeasonIndex = v.SeasonIndex
	series.RelatedAlbumID = v.AlbumID.String()
	series.RelatedNovelBookID = v.NovelID.String()
	if b := payload.RelateBook; b != nil && b.Book.ID.String() != "" && b.Book.ID.String() != "0" {
		novel := &model.Novel{
			BookID: b.Book.ID.String(), Title: strings.TrimSpace(b.Book.Name), ShortTitle: strings.TrimSpace(b.Book.ShortName),
			Status: model.NovelStatus(-1), Reads: int64(b.Book.Reads),
			CoverURL: b.Book.Cover, CoverExpiresAt: URLLifetime(b.Book.Cover),
		}
		if n, err := strconv.Atoi(b.Book.Status.String()); err == nil {
			novel.Status = model.NovelStatus(n)
		}
		for _, t := range strings.Split(b.Book.Tags, ",") {
			if t = strings.TrimSpace(t); t != "" {
				novel.Tags = append(novel.Tags, t)
			}
		}
		if len(b.ShowAt) > 0 {
			novel.ShowAtEpisode = b.ShowAt[0]
		}
		series.Novel = novel
	}
	if v.CreateTime > 0 {
		series.CreatedAt = time.Unix(v.CreateTime, 0)
	}
	rows := make([]model.InfoRow, 0, len(v.SecondaryInfos))
	for _, row := range v.SecondaryInfos {
		text := strings.TrimSpace(row.Content)
		if text == "" {
			continue
		}
		rows = append(rows, model.InfoRow{
			Kind: model.InfoKind(row.DataType), Text: text, Schema: strings.TrimSpace(row.Schema),
		})
	}
	series.Rows = rows
	if series.EpisodeCount == 0 {
		series.EpisodeCount = len(v.List)
	}
	shift := 0
	if len(v.List) > 0 {
		min := v.List[0].Number
		for _, e := range v.List[1:] {
			if e.Number < min {
				min = e.Number
			}
		}
		if min == 0 {
			shift = 1
		}
	}
	shared, sharedTitle := "", len(v.List) > 1
	for i, e := range v.List {
		title := strings.TrimSpace(e.Title)
		if i == 0 {
			shared = title
			continue
		}
		if title != shared {
			sharedTitle = false
			break
		}
	}
	episodes := make([]model.Episode, 0, len(v.List))
	for _, e := range v.List {
		eid := e.ID.String()
		if eid == "" {
			return nil, nil, fmt.Errorf("malformed episode in series %s", id)
		}
		number := e.Number + shift
		if number < 1 {
			return nil, nil, fmt.Errorf("episode number is not 1-based")
		}
		seriesID := e.SeriesID.String()
		if seriesID == "" {
			seriesID = id
		}
		title := strings.TrimSpace(e.Title)
		// The detail response copies the series synopsis into every episode title.
		// The app labels those rows by episode number.
		if title == "" || title == strings.TrimSpace(v.Intro) || (sharedTitle && title == shared) {
			title = fmt.Sprintf("第%d集", number)
		}
		cover := firstNonEmpty(e.EpisodeCover, e.Cover)
		episodes = append(episodes, model.Episode{
			ID: eid, SeriesID: seriesID, Number: number, Title: title,
			Duration:       time.Duration(e.Duration) * time.Second,
			DurationMs:     int64(e.Duration) * 1000,
			Playable:       !e.DisablePlay,
			Vertical:       e.Vertical,
			IsNew:          e.IsNewlyUpd,
			CoverURL:       cover,
			CoverExpiresAt: URLLifetime(cover),
			ContentType:    model.ContentType(e.ContentType),
			CommentCount:   e.CommentCount,
			DiggCount:      e.DiggCount,
		})
	}
	if len(episodes) > 0 && episodes[0].Number != 1 && shift == 0 && episodes[0].Number > 1 {
		// A page that starts later keeps the wire index. The first full list starts at 1.
	}
	return series, episodes, nil
}

// ParsePlayback reads a video_model response into a media model.
//
// TTVideoEngine 模型位于旧响应的 data.video_model，或 V5 响应的
// data["1004"][episodeID].video_model / data[episodeID].video_model。
// A representation is marked protected when it carries encrypt_info,
// spade_a, kid, encryption_method, or encrypt=true. gear_des_key (a gear
// descriptor string) and check_info (a byte-range checksum) also ride
// on plain, unencrypted PUGC representations, so they never mark a
// stream on their own. Keys are used only to set Protected; they are
// never copied into the returned model.
func ParsePlayback(raw []byte, episodeID string) (*model.Playback, error) {
	var env struct {
		Code    flexString                 `json:"code"`
		Message string                     `json:"message"`
		Data    map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("playback code %s", env.Code.String())
	}
	entry := env.Data
	if group, ok := entry["1004"]; ok {
		var grouped map[string]json.RawMessage
		if err := json.Unmarshal(group, &grouped); err != nil {
			return nil, fmt.Errorf("playback group is not an object: %w", err)
		}
		entry = grouped
	}
	if _, ok := entry["video_model"]; !ok {
		row, ok := entry[episodeID]
		if !ok {
			return nil, fmt.Errorf("playback model missing for requested episode")
		}
		var selected map[string]json.RawMessage
		if err := json.Unmarshal(row, &selected); err != nil {
			return nil, fmt.Errorf("playback entry is not an object: %w", err)
		}
		entry = selected
	}
	var envelopeExpiry int64
	for _, fields := range []map[string]json.RawMessage{entry, env.Data} {
		for _, name := range []string{"url_expire", "expire_time"} {
			if value, ok := fields[name]; ok {
				var expiry flexInt64
				if err := json.Unmarshal(value, &expiry); err != nil {
					return nil, err
				}
				if envelopeExpiry == 0 && expiry > 0 {
					envelopeExpiry = int64(expiry)
				}
			}
		}
	}
	body, err := playbackObject(entry["video_model"])
	if err != nil {
		return nil, err
	}
	var video struct {
		Status     flexInt         `json:"status"`
		VideoID    flexString      `json:"video_id"`
		MediaType  string          `json:"media_type"`
		Duration   float64         `json:"video_duration"`
		URLExpire  flexInt64       `json:"url_expire"`
		ExpireTime flexInt64       `json:"expire_time"`
		KeySeed    string          `json:"key_seed"`
		VideoList  json.RawMessage `json:"video_list"`
		Dynamic    json.RawMessage `json:"dynamic_video"`
		Fallback   json.RawMessage `json:"fallback_api"`
	}
	if err := json.Unmarshal(body, &video); err != nil {
		return nil, fmt.Errorf("playback model is not JSON: %w", err)
	}
	items := []playbackItem{}
	if list := bytes.TrimSpace(video.VideoList); len(list) > 0 && string(list) != "null" && string(list) != "[]" {
		items, err = playbackItems(video.VideoList)
		if err != nil {
			return nil, err
		}
	}
	audioURL := ""
	if len(items) == 0 {
		// Full-length titles are delivered as a segmented (DASH) model: a set
		// of video renditions plus a separate audio track, with no video_list.
		var dynamic struct {
			VideoList []json.RawMessage `json:"dynamic_video_list"`
			AudioList []json.RawMessage `json:"dynamic_audio_list"`
		}
		if raw := nonEmptyJSON(video.Dynamic); len(raw) > 0 {
			if err := json.Unmarshal(raw, &dynamic); err != nil {
				return nil, fmt.Errorf("playback dynamic model is not JSON: %w", err)
			}
		}
		items, err = playbackItemsList(dynamic.VideoList)
		if err != nil {
			return nil, err
		}
		if len(dynamic.AudioList) > 0 {
			var track playbackItem
			if err := json.Unmarshal(dynamic.AudioList[0], &track); err == nil {
				audioURL, _ = playbackURL(track.MainURL, video.KeySeed)
			}
		}
	}
	out := &model.Playback{
		EpisodeID:       episodeID,
		VideoID:         video.VideoID.String(),
		MediaType:       strings.TrimSpace(video.MediaType),
		DurationSeconds: int(video.Duration + 0.5),
		ExpiresAt:       firstInt64(int64(video.URLExpire), int64(video.ExpireTime), envelopeExpiry),
		Streams:         make([]model.Stream, 0, len(items)),
	}
	protected := 0
	for _, item := range items {
		stream := item.stream(video.KeySeed)
		if stream.URL == "" {
			continue
		}
		if stream.Protected {
			protected++
		}
		if out.KeyMaterial == "" {
			out.KeyMaterial = item.wrappedKey()
		}
		out.Streams = append(out.Streams, stream)
	}
	if len(out.Streams) == 0 {
		return nil, fmt.Errorf("playback model unavailable")
	}
	out.AudioURL = audioURL
	out.Protected = protected == len(out.Streams)
	out.FallbackAPI = fallbackAPIURL(video.Fallback)
	return out, nil
}

// fallbackAPIURL 从模型 fallback_api 字段取地址：实测形状是
// {"fallback_api":"https://…/video/fplay/…?codec_type=4&…"}
// （对象套同名字段），也兼容裸字符串与 {"url":…}。
func fallbackAPIURL(raw json.RawMessage) string {
	b := bytes.TrimSpace(raw)
	if len(b) == 0 || string(b) == "null" {
		return ""
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err == nil {
			return strings.TrimSpace(s)
		}
		return ""
	}
	var obj struct {
		FallbackAPI string `json:"fallback_api"`
		URL         string `json:"url"`
	}
	if err := json.Unmarshal(b, &obj); err != nil {
		return ""
	}
	return strings.TrimSpace(firstNonEmpty(obj.FallbackAPI, obj.URL))
}

// ParseFallbackPlayback 解析 fallback_api（fplay）响应：流在
// video_info.data 下（对象带 video_list，或 data 本身是条目
// 数组/模型 JSON 字符串），与 video_model 的信封不同。codec_type=3
// 时下发 bytevc1 明文 HEVC（2026-12-23 ffprobe 实证）。形状未
// 完全钉死，递归找第一个 video_list 数组，找不到再收集带
// main_url 的条目对象；条目解析与 ParsePlayback 同口径。
func ParseFallbackPlayback(raw []byte, episodeID string) (*model.Playback, error) {
	var root any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, err
	}
	var (
		listRaw  json.RawMessage
		itemsRaw []json.RawMessage
		videoID  string
		duration float64
		expiry   int64
		keySeed  string
		fallback string
	)
	var walk func(v any)
	walk = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			if s, ok := t["video_id"].(string); ok && videoID == "" {
				videoID = strings.TrimSpace(s)
			}
			if n, ok := t["video_duration"].(float64); ok && duration == 0 {
				duration = n
			}
			for _, name := range []string{"url_expire", "expire_time"} {
				if n, ok := t[name].(float64); ok && expiry == 0 && n > 0 {
					expiry = int64(n)
				}
			}
			if s, ok := t["key_seed"].(string); ok && keySeed == "" {
				keySeed = s
			}
			if fb, ok := t["fallback_api"]; ok && fallback == "" {
				if b, err := json.Marshal(fb); err == nil {
					fallback = fallbackAPIURL(b)
				}
			}
			if list, ok := t["video_list"]; ok && listRaw == nil {
				if b, err := json.Marshal(list); err == nil && len(bytes.TrimSpace(b)) > 2 {
					listRaw = b
				}
			}
			if _, ok := t["main_url"]; ok {
				if b, err := json.Marshal(t); err == nil {
					itemsRaw = append(itemsRaw, b)
				}
			}
			for _, child := range t {
				walk(child)
			}
		case []any:
			for _, child := range t {
				walk(child)
			}
		case string:
			// data 可能是模型 JSON 字符串：只展开像对象的。
			s := strings.TrimSpace(t)
			if len(s) > 1 && s[0] == '{' {
				var inner any
				if err := json.Unmarshal([]byte(s), &inner); err == nil {
					walk(inner)
				}
			}
		}
	}
	walk(root)
	var items []playbackItem
	var err error
	if listRaw != nil {
		items, err = playbackItems(listRaw)
		if err != nil {
			return nil, err
		}
	} else if len(itemsRaw) > 0 {
		items, err = playbackItemsList(itemsRaw)
		if err != nil {
			return nil, err
		}
	}
	out := &model.Playback{
		EpisodeID:       episodeID,
		VideoID:         videoID,
		DurationSeconds: int(duration + 0.5),
		ExpiresAt:       expiry,
		FallbackAPI:     fallback,
		Streams:         make([]model.Stream, 0, len(items)),
	}
	protected := 0
	for _, item := range items {
		stream := item.stream(keySeed)
		if stream.URL == "" {
			continue
		}
		if stream.Protected {
			protected++
		}
		if out.KeyMaterial == "" {
			out.KeyMaterial = item.wrappedKey()
		}
		out.Streams = append(out.Streams, stream)
	}
	if len(out.Streams) == 0 {
		return nil, fmt.Errorf("fallback playback model unavailable")
	}
	out.Protected = protected == len(out.Streams)
	return out, nil
}

// playbackObject unwraps data.video_model. The service sends a JSON string;
// an object is accepted so fixtures and older responses parse the same way.
func playbackObject(raw json.RawMessage) ([]byte, error) {
	b := bytes.TrimSpace(raw)
	if len(b) == 0 || string(b) == "null" {
		return nil, fmt.Errorf("playback model missing")
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return nil, fmt.Errorf("playback model is not a string: %w", err)
		}
		b = bytes.TrimSpace([]byte(s))
	}
	if len(b) == 0 || b[0] != '{' {
		return nil, fmt.Errorf("playback model is not an object")
	}
	return b, nil
}

// playbackItemsList parses a pre-decoded list of representation objects.
func playbackItemsList(raw []json.RawMessage) ([]playbackItem, error) {
	items := make([]playbackItem, 0, len(raw))
	for _, entry := range raw {
		var item playbackItem
		if err := json.Unmarshal(entry, &item); err != nil {
			return nil, fmt.Errorf("playback representation is not JSON: %w", err)
		}
		items = append(items, item)
	}
	return items, nil
}

// playbackItem is one representation. Resolution fields may sit on the item or
// inside video_meta; the shipped model uses video_meta.
type playbackItem struct {
	MainURL     string          `json:"main_url"`
	BackupURL   string          `json:"backup_url"`
	BackupURL1  string          `json:"backup_url_1"`
	BackupURL2  string          `json:"backup_url_2"`
	HLS         json.RawMessage `json:"hls"`
	M3U8        string          `json:"m3u8"`
	Encrypt     json.RawMessage `json:"encrypt"`
	EncryptInfo json.RawMessage `json:"encrypt_info"`
	GearDESKey  string          `json:"gear_des_key"`
	SpadeA      string          `json:"spade_a"`
	Kid         string          `json:"kid"`
	CheckInfo   json.RawMessage `json:"check_info"`
	Encryption  string          `json:"encryption_method"`
	Definition  string          `json:"definition"`
	Quality     string          `json:"quality"`
	QualityDesc string          `json:"quality_desc"`
	Codec       string          `json:"codec_type"`
	CodecAlt    string          `json:"codec"`
	VCodec      string          `json:"vcodec"`
	Width       int             `json:"vwidth"`
	Height      int             `json:"vheight"`
	Bitrate     int64           `json:"bitrate"`
	Size        int64           `json:"size"`
	VType       string          `json:"vtype"`
	Meta        struct {
		Definition  string `json:"definition"`
		Quality     string `json:"quality"`
		QualityDesc string `json:"quality_desc"`
		Codec       string `json:"codec_type"`
		CodecAlt    string `json:"codec"`
		VCodec      string `json:"vcodec"`
		Width       int    `json:"vwidth"`
		Height      int    `json:"vheight"`
		Bitrate     int64  `json:"bitrate"`
		Size        int64  `json:"size"`
		VType       string `json:"vtype"`
	} `json:"video_meta"`
}

func (it playbackItem) stream(seed string) model.Stream {
	s := model.Stream{
		Definition: firstNonEmpty(it.Meta.Definition, it.Definition),
		Quality:    firstNonEmpty(it.Meta.Quality, it.Quality),
		Codec:      strings.TrimSpace(firstNonEmpty(it.Meta.Codec, it.Meta.CodecAlt, it.Meta.VCodec, it.Codec, it.CodecAlt, it.VCodec)),
		Width:      firstInt(it.Meta.Width, it.Width),
		Height:     firstInt(it.Meta.Height, it.Height),
		Bitrate:    firstInt64(it.Meta.Bitrate, it.Bitrate),
		Size:       firstInt64(it.Meta.Size, it.Size),
		HLS:        jsonTruthy(it.HLS) || strings.TrimSpace(it.M3U8) != "",
		Dash:       strings.EqualFold(it.Meta.VType, "dash") || strings.EqualFold(it.VType, "dash"),
	}
	for _, value := range []string{it.MainURL, it.BackupURL, it.BackupURL1, it.BackupURL2} {
		decoded, err := playbackURL(value, seed)
		if err != nil || decoded == "" {
			continue
		}
		if s.URL == "" {
			s.URL = decoded
			continue
		}
		// 全部备用地址都保留（旧实现只留第一个）：下载传输在主地址
		// 被 CDN 限速/失败时逐个轮换，地址越多越容易换到不限速的边缘。
		if decoded == s.URL {
			continue
		}
		seen := false
		for _, b := range s.BackupURLs {
			if b == decoded {
				seen = true
				break
			}
		}
		if !seen {
			s.BackupURLs = append(s.BackupURLs, decoded)
		}
	}
	if len(s.BackupURLs) > 0 {
		s.BackupURL = s.BackupURLs[0]
	}
	// gear_des_key 是档位描述串，编码信息比 codec_type 更
	// 贴近实际文件：codec_type 写 bytevc1 而 gear 含 bytevc2
	// 时以 gear 为准标 bvc2，否则选流会把黑屏档当可播
	// （hongguoTV 三串拼接判定同口径）。
	if gear := strings.ToLower(it.GearDESKey); strings.Contains(gear, "bytevc2") || strings.Contains(gear, "bvc2") {
		s.Codec = "bytevc2"
	}
	protected, method := it.protection()
	s.Protected = protected
	s.Encryption = method
	if s.Quality == "" && it.QualityDesc != "" {
		s.Quality = it.QualityDesc
	}
	if s.Definition == "" && strings.EqualFold(it.VType, "m3u8") {
		s.HLS = true
	}
	return s
}

// wrappedKey returns the opaque wrapped content key the player consumes. It is
// kept out of Stream so a representation can never carry key material.
func (it playbackItem) wrappedKey() string {
	if raw := nonEmptyJSON(it.EncryptInfo); len(raw) > 0 && raw[0] == '{' {
		var info struct {
			SpadeA string `json:"spade_a"`
		}
		if err := json.Unmarshal(raw, &info); err == nil {
			if k := strings.TrimSpace(info.SpadeA); k != "" {
				return k
			}
		}
	}
	return strings.TrimSpace(it.SpadeA)
}

// protection reads the shipped client's encryption markers.
// It returns only the scheme name, never key material.
func (it playbackItem) protection() (bool, string) {
	method := strings.TrimSpace(it.Encryption)
	if raw := nonEmptyJSON(it.EncryptInfo); len(raw) > 0 && raw[0] == '{' {
		var info struct {
			Encrypt bool   `json:"encrypt"`
			Method  string `json:"encryption_method"`
			Kid     string `json:"kid"`
			SpadeA  string `json:"spade_a"`
		}
		if err := json.Unmarshal(raw, &info); err == nil {
			if method == "" {
				method = strings.TrimSpace(info.Method)
			}
			if info.Encrypt || method != "" || info.Kid != "" || info.SpadeA != "" {
				return true, method
			}
		}
	} else if len(raw) > 0 {
		// A non-object marker such as "protected" still marks the stream.
		return true, method
	}
	if it.SpadeA != "" || it.Kid != "" || method != "" {
		return true, method
	}
	if jsonTruthy(it.Encrypt) {
		return true, method
	}
	// gear_des_key and check_info are NOT consulted: both also appear
	// on unencrypted PUGC representations (verified live — plain hvc1
	// MP4, no tenc/pssh), where they caused false Protected markings
	// with no key material to decrypt with.
	return false, method
}

// playbackItems accepts video_list as an array or as an object keyed by
// definition. Object keys are sorted so output order is stable.
func playbackItems(raw json.RawMessage) ([]playbackItem, error) {
	b := bytes.TrimSpace(raw)
	if len(b) == 0 || string(b) == "null" {
		return nil, fmt.Errorf("playback model unavailable")
	}
	var asList []playbackItem
	if err := json.Unmarshal(b, &asList); err == nil {
		if len(asList) == 0 {
			return nil, fmt.Errorf("playback model unavailable")
		}
		return asList, nil
	}
	var asMap map[string]playbackItem
	if err := json.Unmarshal(b, &asMap); err != nil {
		return nil, fmt.Errorf("playback model video_list is invalid: %w", err)
	}
	if len(asMap) == 0 {
		return nil, fmt.Errorf("playback model unavailable")
	}
	keys := make([]string, 0, len(asMap))
	for k := range asMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]playbackItem, 0, len(keys))
	for _, k := range keys {
		item := asMap[k]
		if item.Definition == "" && item.Meta.Definition == "" {
			item.Definition = k
		}
		out = append(out, item)
	}
	return out, nil
}

// nonEmptyJSON trims a raw JSON value and rejects null and empty containers.
func nonEmptyJSON(raw json.RawMessage) json.RawMessage {
	b := bytes.TrimSpace(raw)
	if len(b) == 0 || string(b) == "null" || string(b) == `""` || string(b) == "{}" || string(b) == "[]" {
		return nil
	}
	return b
}

// jsonTruthy reads the boolean, numeric, and string spellings the model uses.
func jsonTruthy(raw json.RawMessage) bool {
	b := nonEmptyJSON(raw)
	if len(b) == 0 {
		return false
	}
	switch strings.ToLower(string(b)) {
	case "true", "1":
		return true
	case "false", "0":
		return false
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err == nil {
			return strings.TrimSpace(s) != ""
		}
	}
	if b[0] == '{' || b[0] == '[' {
		return true
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func firstInt(values ...int) int {
	for _, v := range values {
		if v != 0 {
			return v
		}
	}
	return 0
}

func firstInt64(values ...int64) int64 {
	for _, v := range values {
		if v != 0 {
			return v
		}
	}
	return 0
}

// BusinessCode returns the envelope code when the body is JSON.
func BusinessCode(raw []byte) (code string, message string, ok bool) {
	var env struct {
		Code    json.RawMessage `json:"code"`
		Message string          `json:"message"`
	}
	if err := json.Unmarshal(raw, &env); err != nil || len(env.Code) == 0 {
		return "", "", false
	}
	var asString string
	if err := json.Unmarshal(env.Code, &asString); err == nil {
		return asString, env.Message, true
	}
	var asNumber json.Number
	dec := json.NewDecoder(bytes.NewReader(env.Code))
	dec.UseNumber()
	if err := dec.Decode(&asNumber); err == nil {
		return asNumber.String(), env.Message, true
	}
	return strings.Trim(string(env.Code), `"`), env.Message, true
}

// AuthCode reports whether a business code is an account-required failure.
func AuthCode(code, message string) bool {
	switch code {
	case "auth_required", "401", "403":
		return true
	}
	if n, err := strconv.Atoi(code); err == nil && (n == 401 || n == 403) {
		return true
	}
	lower := strings.ToLower(message)
	return strings.Contains(message, "登录") || strings.Contains(lower, "login required") || strings.Contains(lower, "authentication required")
}

// trimAll trims every string and drops the empty ones, keeping order.
func trimAll(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if t := strings.TrimSpace(s); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// ParseAlbum reads an album_detail response into the album and its seasons.
//
// The shipped client calls /novel/player/album_detail/v1/ for a collection
// whose detail response carries related_album_id. The response shape is
// observed on the wire; only the fields a client needs are read.
func ParseAlbum(raw []byte, albumID string) (*model.Album, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    struct {
			AlbumData json.RawMessage `json:"album_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		msg := strings.TrimSpace(env.Message)
		if msg == "" {
			msg = "album unavailable"
		}
		return nil, fmt.Errorf("album unavailable: %s (%s)", msg, env.Code.String())
	}
	body, err := playbackObject(env.Data.AlbumData)
	if err != nil {
		return nil, err
	}
	var album struct {
		ID       flexString      `json:"album_id_str"`
		Numeric  flexString      `json:"album_id"`
		Title    string          `json:"album_title"`
		Cover    string          `json:"album_cover"`
		Intro    string          `json:"album_intro"`
		SeasonNm flexInt         `json:"season_cnt"`
		List     json.RawMessage `json:"video_list"`
		Series   json.RawMessage `json:"series_list"`
	}
	if err := json.Unmarshal(body, &album); err != nil {
		return nil, fmt.Errorf("album model is not JSON: %w", err)
	}
	id := album.ID.String()
	if id == "" {
		id = album.Numeric.String()
	}
	if id == "" {
		id = albumID
	}
	out := &model.Album{
		ID: id, Title: album.Title, Description: album.Intro, CoverURL: album.Cover,
		CoverExpiresAt: URLLifetime(album.Cover), SeasonCount: int(album.SeasonNm),
	}
	entries := album.Series
	if len(bytes.TrimSpace(entries)) == 0 || string(bytes.TrimSpace(entries)) == "null" {
		entries = album.List
	}
	var rows []struct {
		ID     flexString `json:"series_id_str"`
		Num    flexString `json:"series_id"`
		Title  string     `json:"series_title"`
		Index  int        `json:"season_index"`
		Cover  string     `json:"series_cover"`
		Count  int        `json:"episode_cnt"`
		Status int        `json:"series_status"`
	}
	if len(bytes.TrimSpace(entries)) > 0 && string(bytes.TrimSpace(entries)) != "null" {
		if err := json.Unmarshal(entries, &rows); err != nil {
			return nil, fmt.Errorf("album season list is invalid: %w", err)
		}
	}
	seasons := make([]model.Season, 0, len(rows))
	for _, r := range rows {
		sid := r.ID.String()
		if sid == "" {
			sid = r.Num.String()
		}
		seasons = append(seasons, model.Season{
			SeriesID: sid, Title: r.Title, Index: effectiveSeasonIndex(r.Title, r.Index),
			CoverURL: r.Cover, EpisodeCount: r.Count, Status: model.SeriesStatus(r.Status),
		})
	}
	out.Seasons = seasons
	if out.SeasonCount == 0 {
		out.SeasonCount = len(seasons)
	}
	return out, nil
}

// ParseAlbumUGC 解析 UGC 合集的 album_detail 响应（与多季合集是同一个
// 接口、不同形态）：album_data 用 title/intro/cover，video_detail_list
// 里每项是一集单集 PUGC 剧（series_id 即该集 vid，content_type 1001）。
// 多季形态走 ParseAlbum；本函数只认 UGC 形态，认不出时返回错误。
func ParseAlbumUGC(raw []byte, albumID string) (*model.Album, []model.Episode, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    struct {
			AlbumData json.RawMessage `json:"album_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, nil, fmt.Errorf("album unavailable: %s (%s)", strings.TrimSpace(env.Message), env.Code.String())
	}
	body, err := playbackObject(env.Data.AlbumData)
	if err != nil {
		return nil, nil, err
	}
	var album struct {
		ID           flexString `json:"album_id_str"`
		NumericID    flexString `json:"album_id"`
		Title        string     `json:"title"`
		Intro        string     `json:"intro"`
		Cover        string     `json:"cover"`
		EpisodeCount int        `json:"episode_cnt"`
		List         []struct {
			ID          flexString `json:"series_id_str"`
			NumericID   flexString `json:"series_id"`
			Title       string     `json:"series_title"`
			Cover       string     `json:"series_cover"`
			Duration    flexInt64  `json:"duration"`
			ContentType int        `json:"content_type"`
			VideoList   []struct {
				Vid         flexString `json:"vid"`
				DisablePlay bool       `json:"disable_play"`
				Vertical    bool       `json:"vertical"`
			} `json:"video_list"`
		} `json:"video_detail_list"`
	}
	if err := json.Unmarshal(body, &album); err != nil {
		return nil, nil, fmt.Errorf("ugc album model is not JSON: %w", err)
	}
	id := album.ID.String()
	if id == "" {
		id = album.NumericID.String()
	}
	if id == "" {
		id = albumID
	}
	if album.Title == "" || len(album.List) == 0 {
		return nil, nil, fmt.Errorf("not a UGC album response")
	}
	out := &model.Album{
		ID: id, Title: album.Title, Description: album.Intro, CoverURL: album.Cover,
		CoverExpiresAt: URLLifetime(album.Cover),
	}
	episodes := make([]model.Episode, 0, len(album.List))
	for i, row := range album.List {
		vid := ""
		playable := true
		vertical := false
		if len(row.VideoList) > 0 {
			vid = row.VideoList[0].Vid.String()
			playable = !row.VideoList[0].DisablePlay
			vertical = row.VideoList[0].Vertical
		}
		if vid == "" {
			vid = row.ID.String()
		}
		if vid == "" {
			vid = row.NumericID.String()
		}
		if vid == "" {
			continue
		}
		ep := model.Episode{
			ID: vid, SeriesID: id, Number: i + 1, Title: row.Title,
			Duration:   time.Duration(row.Duration) * time.Second,
			DurationMs: int64(row.Duration) * 1000,
			Playable:   playable, Vertical: vertical,
			CoverURL: row.Cover, CoverExpiresAt: URLLifetime(row.Cover),
			ContentType: model.ContentType(row.ContentType),
		}
		episodes = append(episodes, ep)
	}
	return out, episodes, nil
}

// ParseRankRows reads the ranked rows of a bookmall ranking cell.
//
// The rank of a row is the page-local index the service returns in
// recommend_info.rank; it restarts at 1 on the next page, so callers show it
// as-is instead of computing a global position.
func ParseRankRows(raw []byte, offset int) (*model.Ranking, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			HasMore   bool   `json:"has_more"`
			NextOff   int    `json:"next_offset"`
			SessionID string `json:"session_id"`
			CellView  struct {
				BookData []struct {
					ID     flexString      `json:"book_id"`
					Title  string          `json:"book_name"`
					Author string          `json:"author"`
					Cover  string          `json:"thumb_url"`
					Score  flexString      `json:"rank_score"`
					Rec    json.RawMessage `json:"recommend_info"`
				} `json:"book_data"`
			} `json:"cell_view"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("rank cells code %s", env.Code.String())
	}
	out := &model.Ranking{HasMore: env.Data.HasMore, NextOffset: env.Data.NextOff, SessionID: env.Data.SessionID,
		Items: []model.RankItem{}}
	for _, b := range env.Data.CellView.BookData {
		id := b.ID.String()
		if id == "" || strings.TrimSpace(b.Title) == "" {
			continue
		}
		out.Items = append(out.Items, model.RankItem{
			Rank: recommendRank(b.Rec), Title: b.Title, Actor: b.Author,
			SeriesID: id, CoverURL: b.Cover, Score: b.Score.String(),
		})
	}
	return out, nil
}

// recommendRank reads the page-local rank out of recommend_info, which the
// service sends either as an object or as a JSON string holding one.
func recommendRank(raw json.RawMessage) int {
	b := bytes.TrimSpace(raw)
	if len(b) == 0 || string(b) == "null" {
		return 0
	}
	if b[0] == '"' {
		var inner string
		if err := json.Unmarshal(b, &inner); err != nil {
			return 0
		}
		b = bytes.TrimSpace([]byte(inner))
	}
	var rec struct {
		Rank flexInt `json:"rank"`
	}
	if err := json.Unmarshal(b, &rec); err != nil {
		return 0
	}
	return int(rec.Rank)
}

// ParseRanking reads an activity ranking response.
func ParseRanking(raw []byte) (*model.Ranking, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			ActivityBasic struct {
				AllRankListBasic []struct {
					ID     string `json:"id"`
					Name   string `json:"name"`
					Type   int    `json:"type"`
					Number int    `json:"shortlisted_number"`
				} `json:"all_rank_list_basic"`
				ActivityStage int `json:"activity_stage"`
			} `json:"activity_basic"`
			RankList struct {
				RankListShortInfo struct {
					ID   string `json:"id"`
					Name string `json:"name"`
					Type int    `json:"type"`
				} `json:"rank_list_short_info"`
				Items []struct {
					RankItemBasic struct {
						ID         string `json:"id"`
						RankListID string `json:"rank_list_id"`
						Index      int    `json:"index"`
						VoteCount  int64  `json:"vote_count"`
					} `json:"rank_item_basic"`
					Type      int `json:"type"`
					ActorInfo struct {
						Name   string `json:"name"`
						Avatar string `json:"avatar"`
					} `json:"actor_info"`
					PlayletInfo struct {
						ID    string `json:"id"`
						Title string `json:"title"`
						Cover string `json:"cover"`
					} `json:"playlet_info"`
				} `json:"items"`
				TurnPageInfo struct {
					HasMore    bool `json:"has_more"`
					NextOffset int  `json:"next_offset"`
				} `json:"turn_page_info"`
			} `json:"rank_list"`
			CanVote bool `json:"can_vote"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("ranking code %s", env.Code.String())
	}
	out := &model.Ranking{
		Items:         []model.RankItem{},
		ActivityStage: env.Data.ActivityBasic.ActivityStage,
		CanVote:       env.Data.CanVote,
		ListName:      env.Data.RankList.RankListShortInfo.Name,
		HasMore:       env.Data.RankList.TurnPageInfo.HasMore,
		NextOffset:    env.Data.RankList.TurnPageInfo.NextOffset,
	}
	for _, r := range env.Data.ActivityBasic.AllRankListBasic {
		out.Lists = append(out.Lists, model.RankList{ID: r.ID, Name: r.Name, Type: r.Type, Size: r.Number})
	}
	for _, it := range env.Data.RankList.Items {
		entry := model.RankItem{
			Rank: it.RankItemBasic.Index, Votes: it.RankItemBasic.VoteCount,
			Kind: it.Type, Actor: it.ActorInfo.Name,
		}
		if it.PlayletInfo.Title != "" {
			entry.SeriesID = it.PlayletInfo.ID
			entry.Title = it.PlayletInfo.Title
			entry.CoverURL = it.PlayletInfo.Cover
		}
		if entry.Title == "" {
			entry.Title = it.ActorInfo.Name
		}
		out.Items = append(out.Items, entry)
	}
	return out, nil
}

// ParsePlanCell reads a "plan" feed page and returns the cells. The related
// video surface is one cell whose show_type is 160 (ShowType.DetailRelatedVideo;
// 58 is only the Kotlin ordinal).
func ParsePlanCell(raw []byte) ([]PlanCell, error) {
	var env struct {
		Code      flexString `json:"code"`
		SessionID string     `json:"session_id"`
		Cells     []struct {
			ShowType  int             `json:"show_type"`
			CellID    flexString      `json:"cell_id"`
			CellName  string          `json:"cell_name"`
			SessionID flexString      `json:"session_id"`
			CellData  json.RawMessage `json:"cell_data"`
			VideoData json.RawMessage `json:"video_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("plan code %s", env.Code.String())
	}
	out := make([]PlanCell, 0, len(env.Cells))
	for _, c := range env.Cells {
		cell := PlanCell{
			ShowType: c.ShowType, CellID: c.CellID.String(), CellName: c.CellName,
			SessionID: firstNonEmpty(c.SessionID.String(), env.SessionID),
		}
		cell.Items = decodeSeriesList(c.VideoData)
		if len(cell.Items) == 0 {
			cell.Items = decodeSeriesList(c.CellData)
		}
		out = append(out, cell)
	}
	return out, nil
}

// ShowTypeSeriesSeasons is the plan cell type of the 系列剧 row (observed
// 2026-10-24).
const ShowTypeSeriesSeasons = 547

// ParseSeasons reads the 系列剧 cell of a plan response: every season of the
// series, the requested one included, with its season index. A season that is
// announced but not out yet has no episodes.
func ParseSeasons(raw []byte) ([]model.Season, error) {
	var env struct {
		Code  flexString `json:"code"`
		Cells []struct {
			ShowType int `json:"show_type"`
			Rows     []struct {
				ID    flexString `json:"series_id"`
				Title string     `json:"title"`
				Cover string     `json:"cover"`
				Count int        `json:"episode_cnt"`
				Index int        `json:"season_index"`
				// 未上线季的预告文案就挂在行自身的 sub_title_list 里
				// （"预计12月19日上线" / "12.2万人预约"），subscribe_item 里有一份同文案。
				SubTitleList []struct {
					Content string `json:"content"`
				} `json:"sub_title_list"`
				SubscribeItem *struct {
					SubTitleList []struct {
						Content string `json:"content"`
					} `json:"sub_title_list"`
				} `json:"subscribe_item"`
			} `json:"video_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("plan code %s", env.Code.String())
	}
	var out []model.Season
	for _, c := range env.Cells {
		if c.ShowType != ShowTypeSeriesSeasons {
			continue
		}
		for _, r := range c.Rows {
			if r.ID.String() == "" {
				continue
			}
			var onlineText, reserveText string
			subs := r.SubTitleList
			if len(subs) == 0 && r.SubscribeItem != nil {
				subs = r.SubscribeItem.SubTitleList
			}
			for _, st := range subs {
				switch {
				case strings.Contains(st.Content, "上线"):
					onlineText = st.Content
				case strings.Contains(st.Content, "预约"):
					reserveText = st.Content
				}
			}
			out = append(out, model.Season{
				SeriesID: r.ID.String(), Title: r.Title, Index: effectiveSeasonIndex(r.Title, r.Index),
				CoverURL: r.Cover, EpisodeCount: r.Count,
				OnlineText: onlineText, ReserveText: reserveText,
			})
		}
	}
	return out, nil
}

// ParseHotSearch reads the search page's plan response. The rows sit in a
// Lynx cell whose lynx_data is a JSON string of cells: a row cell (猜你想搜)
// with video_data, and a cell whose cell_data holds the hot lists.
func ParseHotSearch(raw []byte) (*model.HotSearch, error) {
	var env struct {
		Code  flexString `json:"code"`
		Cells []struct {
			LynxData json.RawMessage `json:"lynx_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("plan code %s", env.Code.String())
	}
	type hotRow struct {
		ID      flexString `json:"series_id"`
		Title   string     `json:"title"`
		Cover   string     `json:"cover"`
		Count   flexInt    `json:"episode_cnt"`
		Type    flexInt    `json:"content_type"`
		Tips    string     `json:"card_tips"`
		RecText string     `json:"rec_text"`
		Tag     struct {
			Text string `json:"text"`
		} `json:"tag_info"`
	}
	type hotCell struct {
		Name   string   `json:"cell_name"`
		Rows   []hotRow `json:"video_data"`
		Topics []struct {
			ID    flexString `json:"topic_id"`
			Title string     `json:"title"`
			URL   string     `json:"url"`
			Info  []struct {
				Content string `json:"content"`
			} `json:"secondary_info_list"`
		} `json:"video_topic"`
		Boards []json.RawMessage `json:"cell_data"`
	}
	items := func(rows []hotRow) []model.HotItem {
		var out []model.HotItem
		for _, r := range rows {
			if r.ID.String() == "" {
				continue
			}
			out = append(out, model.HotItem{
				Position: len(out) + 1, SeriesID: r.ID.String(), Title: r.Title,
				CoverURL: r.Cover, CoverExpiresAt: URLLifetime(r.Cover), EpisodeCount: int(r.Count),
				ContentType: model.ContentType(r.Type), SearchScore: r.Tips, Heat: r.RecText, Tag: r.Tag.Text,
			})
		}
		return out
	}
	out := &model.HotSearch{}
	for _, c := range env.Cells {
		data := bytes.TrimSpace(c.LynxData)
		if len(data) == 0 || string(data) == "null" {
			continue
		}
		// lynx_data is a string holding JSON; accept it inline as well.
		if data[0] == '"' {
			var s string
			if err := json.Unmarshal(data, &s); err != nil {
				return nil, err
			}
			data = []byte(s)
		}
		var cells []hotCell
		if err := json.Unmarshal(data, &cells); err != nil {
			return nil, fmt.Errorf("lynx_data: %w", err)
		}
		for _, cell := range cells {
			if len(cell.Rows) > 0 {
				out.Guesses = append(out.Guesses, items(cell.Rows)...)
			}
			for _, rawBoard := range cell.Boards {
				var b hotCell
				if err := json.Unmarshal(rawBoard, &b); err != nil {
					return nil, err
				}
				board := model.HotBoard{Name: b.Name, Items: items(b.Rows)}
				for _, t := range b.Topics {
					topic := model.HotTopic{ID: t.ID.String(), Title: t.Title, Query: topicQuery(t.URL)}
					if len(t.Info) > 0 {
						topic.Heat = t.Info[0].Content
					}
					board.Topics = append(board.Topics, topic)
				}
				if len(board.Items) > 0 || len(board.Topics) > 0 {
					out.Boards = append(out.Boards, board)
				}
			}
		}
	}
	return out, nil
}

// topicQuery reads the search a topic opens from its dragon8662://search
// link (directQueryWord).
func topicQuery(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return u.Query().Get("directQueryWord")
}

// NewReleaseResult is one page of the 上新 calendar with its paging state.
type NewReleaseResult struct {
	model.NewReleasePage
	NextOffset int
	SessionID  string
}

// ParseNewReleases reads a 上新 calendar page. A title that is out carries
// its row in subscribe_data; an announced one is the item itself, whose
// item_id is the series ID.
func ParseNewReleases(raw []byte) (*NewReleaseResult, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			Items []struct {
				Online     bool       `json:"is_online"`
				ItemID     flexString `json:"item_id"`
				Name       string     `json:"name"`
				Desc       string     `json:"item_desc"`
				Cover      string     `json:"cover"`
				Expected   string     `json:"expected_rec_text"`
				SubInfo    string     `json:"sub_info"`
				Schedule   flexInt64  `json:"schedule_publish_time"`
				Planned    flexInt64  `json:"expected_publish_time"`
				Categories []string   `json:"categories"`
				RecTags    []struct {
					Content string `json:"content"`
				} `json:"rec_tags"`
				Row *struct {
					ID          flexString `json:"series_id"`
					Title       string     `json:"title"`
					Desc        string     `json:"video_desc"`
					Cover       string     `json:"cover"`
					Count       flexInt    `json:"episode_cnt"`
					Platform    int        `json:"video_platform"`
					ContentType int        `json:"content_type"`
					BookExist   bool       `json:"book_exist"`
				} `json:"subscribe_data"`
			} `json:"subscribe_items"`
			NextOffset int        `json:"next_offset"`
			HasMore    bool       `json:"has_more"`
			SessionID  flexString `json:"session_id"`
			Calendar   struct {
				Dates   []string `json:"date_list"`
				Default string   `json:"default_date"`
			} `json:"calendar_schema"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("subscribe list code %s", env.Code.String())
	}
	d := env.Data
	out := &NewReleaseResult{NextOffset: d.NextOffset, SessionID: d.SessionID.String()}
	out.Date, out.Dates, out.HasMore, out.Items = d.Calendar.Default, d.Calendar.Dates, d.HasMore, []model.NewRelease{}
	for _, it := range d.Items {
		r := model.NewRelease{Online: it.Online, Categories: it.Categories, Note: it.SubInfo, Platform: -1}
		when := int64(it.Schedule)
		if when == 0 {
			when = int64(it.Planned)
		}
		if when > 0 {
			r.PublishAt = time.Unix(when, 0).UTC()
		}
		if it.Row != nil {
			r.SeriesID, r.Title, r.Description = it.Row.ID.String(), it.Row.Title, it.Row.Desc
			r.CoverURL, r.EpisodeCount = it.Row.Cover, int(it.Row.Count)
			r.Platform, r.ContentType, r.BookExist = it.Row.Platform, it.Row.ContentType, it.Row.BookExist
		} else {
			r.SeriesID, r.Title, r.Description, r.CoverURL = it.ItemID.String(), it.Name, it.Desc, it.Cover
		}
		if r.SeriesID == "" || r.SeriesID == "0" || strings.TrimSpace(r.Title) == "" {
			continue
		}
		r.CoverExpiresAt = URLLifetime(r.CoverURL)
		if it.Online && len(it.RecTags) > 0 {
			r.Heat = it.RecTags[0].Content
		} else if !it.Online {
			r.Heat = it.Expected
		}
		out.Items = append(out.Items, r)
	}
	return out, nil
}

// ParseProfile reads a person's page.
func ParseProfile(raw []byte) (*model.Person, error) {
	type label struct {
		Text string `json:"text"`
	}
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			User struct {
				ID   flexString `json:"user_id"`
				Base struct {
					Name   string `json:"user_name"`
					Desc   string `json:"description"`
					Avatar string `json:"user_avatar"`
				} `json:"base_info"`
				Tag struct {
					Titles []label `json:"sub_title_list"`
				} `json:"user_tag"`
				Relation struct {
					Fans  flexInt64 `json:"fans_num"`
					Likes flexInt64 `json:"recv_digged_count"`
				} `json:"user_relation"`
				Expand struct {
					Labels []label `json:"sub_title_list"`
				} `json:"user_expand"`
			} `json:"ugc_user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("profile code %s", env.Code.String())
	}
	u := env.Data.User
	p := &model.Person{
		UserID: u.ID.String(), Name: strings.TrimSpace(u.Base.Name), Description: u.Base.Desc,
		AvatarURL: u.Base.Avatar, Followers: int64(u.Relation.Fans), Likes: int64(u.Relation.Likes),
	}
	for _, t := range u.Tag.Titles {
		if t.Text != "" {
			p.Tags = append(p.Tags, t.Text)
		}
	}
	for _, t := range u.Expand.Labels {
		if t.Text != "" {
			p.Labels = append(p.Labels, t.Text)
		}
	}
	return p, nil
}

// WorksResult is one page of a person's works and the service's cursor
// string for the next.
type WorksResult struct {
	Items   []model.Work
	HasMore bool
	Cursor  string
}

// worksTabName is the tab, or sub tab, of a person's page that lists the
// series they act in.
const worksTabName = "剧作"

// ParseWorksTab reads which tab of a person's page lists their works from
// the answer to UserWorksTabsBody. A sub tab named 剧作 wins (作品 › 剧作);
// otherwise a tab named 剧作 is used with its 全部 sub tab, or its first.
// ok is false when the page has no such tab.
func ParseWorksTab(raw []byte) (tab WorksTab, ok bool, err error) {
	type entry struct {
		Name string  `json:"name"`
		Type flexInt `json:"tab_type"`
		Subs []struct {
			Name string  `json:"name"`
			Type flexInt `json:"tab_type"`
		} `json:"sub_tabs"`
	}
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			Tabs      []entry `json:"tabs"`
			Highlight *entry  `json:"hightlight"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return WorksTab{}, false, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return WorksTab{}, false, fmt.Errorf("works tabs code %s", env.Code.String())
	}
	tabs := env.Data.Tabs
	if len(tabs) == 0 && env.Data.Highlight != nil {
		tabs = []entry{*env.Data.Highlight}
	}
	for _, t := range tabs {
		for _, s := range t.Subs {
			if s.Name == worksTabName {
				return WorksTab{Tab: int(t.Type), Sub: int(s.Type)}, true, nil
			}
		}
	}
	for _, t := range tabs {
		if t.Name != worksTabName || len(t.Subs) == 0 {
			continue
		}
		sub := t.Subs[0]
		for _, s := range t.Subs {
			if s.Name == "全部" {
				sub = s
				break
			}
		}
		return WorksTab{Tab: int(t.Type), Sub: int(sub.Type)}, true, nil
	}
	return WorksTab{}, false, nil
}

// ParseUserWorks reads the 作品 tab of a person's page.
func ParseUserWorks(raw []byte) (*WorksResult, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			List []struct {
				Video *struct {
					ID     flexString `json:"video_id"`
					Common struct {
						Title string `json:"title"`
						Intro string `json:"intro"`
						Cover string `json:"cover"`
					} `json:"common"`
					Stat struct {
						Hot   flexInt64 `json:"hot"`
						Plays flexInt64 `json:"play_cnt"`
					} `json:"stat"`
					Expand struct {
						Count  flexInt `json:"episode_cnt"`
						Titles []struct {
							Text string `json:"text"`
						} `json:"sub_title_list"`
					} `json:"expand"`
				} `json:"video"`
			} `json:"data_list"`
			Info struct {
				Cursor  string `json:"cursor"`
				HasMore bool   `json:"has_more"`
			} `json:"common_list_info"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("works code %s", env.Code.String())
	}
	out := &WorksResult{Items: []model.Work{}, HasMore: env.Data.Info.HasMore, Cursor: env.Data.Info.Cursor}
	for _, row := range env.Data.List {
		v := row.Video
		if v == nil || v.ID.String() == "" || strings.TrimSpace(v.Common.Title) == "" {
			continue
		}
		w := model.Work{
			SeriesID: v.ID.String(), Title: v.Common.Title, Description: v.Common.Intro,
			CoverURL: v.Common.Cover, CoverExpiresAt: URLLifetime(v.Common.Cover),
			EpisodeCount: int(v.Expand.Count), Heat: int64(v.Stat.Hot), Plays: int64(v.Stat.Plays),
		}
		for _, t := range v.Expand.Titles {
			if t.Text != "" {
				w.Tags = append(w.Tags, t.Text)
			}
		}
		out.Items = append(out.Items, w)
	}
	return out, nil
}

// CommentListResult is one window of the comment/list stream plus the
// paging state for the next window.
type CommentListResult struct {
	Items         []model.CommentItem
	Cursor        string
	NextStartMs   int64
	HasMore       bool
	ReportedCount int
}

// ParseCommentList reads one window of the commentapi comment/list stream.
// startOffsetMs is the window start the request used; NextStartMs follows
// the service's next_query_danmaku_list_time and falls back to the next
// 30-second window, matching the observed paging behaviour.
func ParseCommentList(raw []byte, startOffsetMs int64) (*CommentListResult, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			List []struct {
				Comment struct {
					Common struct {
						Content  commentContentWire `json:"content"`
						UserInfo struct {
							UserID flexString `json:"user_id"`
						} `json:"user_info"`
					} `json:"common"`
					Expand struct {
						OffsetTime flexInt64 `json:"offset_time"`
					} `json:"expand"`
					Stat struct {
						DiggCount flexInt64 `json:"digg_count"`
					} `json:"stat"`
				} `json:"comment"`
			} `json:"data_list"`
			Info struct {
				Cursor  string `json:"cursor"`
				HasMore bool   `json:"has_more"`
			} `json:"common_list_info"`
			Extra struct {
				Next flexInt64 `json:"next_query_danmaku_list_time"`
			} `json:"extra"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("comment list code %s", env.Code.String())
	}
	out := &CommentListResult{
		Items:         []model.CommentItem{},
		Cursor:        env.Data.Info.Cursor,
		HasMore:       env.Data.Info.HasMore,
		ReportedCount: danmakuCount(env.Data.Info.Cursor),
	}
	for _, row := range env.Data.List {
		c := row.Comment
		if c.Common.Content.Text == "" {
			continue
		}
		out.Items = append(out.Items, model.CommentItem{
			Text:      c.Common.Content.Text,
			UserID:    c.Common.UserInfo.UserID.String(),
			DiggCount: int64(c.Stat.DiggCount),
			OffsetMs:  int64(c.Expand.OffsetTime),
		})
	}
	out.NextStartMs = int64(env.Data.Extra.Next)
	if out.NextStartMs <= startOffsetMs {
		out.NextStartMs = startOffsetMs + 30000
	}
	return out, nil
}

// PanelCommentListResult is one page of the official comment panel stream
// (see PanelCommentListBody). Unlike the danmaku stream its items carry the
// full user base_info (nickname/avatar), comment_id, create_timestamp and
// reply_count.
type PanelCommentListResult struct {
	Items   []model.CommentPanelItem
	Cursor  string
	HasMore bool
	Total   int
}

// SeriesReviewListResult wraps one parsed 剧评 page.
type SeriesReviewListResult struct {
	Page model.SeriesReviewPage
}

// commentContentWire 是 commentapi 条目 common.content 的线形：text 是
// 正文（表情码如 [送花] 就嵌在正文里），image_data_list.image_data[]
// 是附图/表情包贴纸（纯贴纸评论 text 为空、只有图，2026-12-25
// probe-comment604 样本实测 3 条；web_uri 是 300 宽缩略图、
// expand_web_url 与 web_url 是原图，都是签名 .heic）。同级的
// text_exts 不是表情：实测是正文里的超链接跨度
// （{s,e,text,tp,uri}，tp=4 是剧名搜索链接），不解析、不丢正文。
type commentContentWire struct {
	Text          string `json:"text"`
	ImageDataList struct {
		ImageData []struct {
			WebURI       string    `json:"web_uri"`
			WebURL       string    `json:"web_url"`
			ExpandWebURL string    `json:"expand_web_url"`
			Width        flexInt64 `json:"width"`
			Height       flexInt64 `json:"height"`
		} `json:"image_data"`
	} `json:"image_data_list"`
}

// images 把 image_data[] 转成模型附图：缩略图优先 web_uri、原图优先
// expand_web_url（其次 web_url），任一为空用另一个兜底；两链皆空的
// 条目丢弃。无图返回 nil。
func (c commentContentWire) images() []model.CommentImage {
	var out []model.CommentImage
	for _, im := range c.ImageDataList.ImageData {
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
	return out
}

// ParsePanelCommentList parses one page of the panel comment stream.
func ParsePanelCommentList(raw []byte) (*PanelCommentListResult, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			List []struct {
				Comment struct {
					ID     flexString `json:"comment_id"`
					Common struct {
						CreateTimestamp flexInt64          `json:"create_timestamp"`
						Content         commentContentWire `json:"content"`
						UserInfo        struct {
							UserID   flexString      `json:"user_id"`
							BaseInfo json.RawMessage `json:"base_info"`
						} `json:"user_info"`
					} `json:"common"`
					Expand struct {
						OffsetTime flexInt64 `json:"offset_time"`
					} `json:"expand"`
					Stat struct {
						DiggCount  flexInt64 `json:"digg_count"`
						ReplyCount flexInt64 `json:"reply_count"`
					} `json:"stat"`
				} `json:"comment"`
			} `json:"data_list"`
			Info  json.RawMessage `json:"common_list_info"`
			Extra json.RawMessage `json:"extra"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("panel comment list code %s", env.Code.String())
	}
	out := &PanelCommentListResult{Items: []model.CommentPanelItem{}}
	var info struct {
		Cursor  string `json:"cursor"`
		HasMore bool   `json:"has_more"`
	}
	if len(env.Data.Info) > 0 {
		_ = json.Unmarshal(env.Data.Info, &info)
	}
	out.Cursor = info.Cursor
	out.HasMore = info.HasMore
	out.Total = panelCommentTotal(env.Data.Info, env.Data.Extra, info.Cursor)
	for _, row := range env.Data.List {
		c := row.Comment
		images := c.Common.Content.images()
		if c.Common.Content.Text == "" && len(images) == 0 {
			continue
		}
		nick, avatar := panelBaseInfo(c.Common.UserInfo.BaseInfo)
		out.Items = append(out.Items, model.CommentPanelItem{
			ID:              c.ID.String(),
			Text:            c.Common.Content.Text,
			UserID:          c.Common.UserInfo.UserID.String(),
			Nickname:        nick,
			Avatar:          avatar,
			DiggCount:       int64(c.Stat.DiggCount),
			ReplyCount:      int64(c.Stat.ReplyCount),
			CreateTimestamp: int64(c.Common.CreateTimestamp),
			OffsetMs:        int64(c.Expand.OffsetTime),
			Images:          images,
		})
	}
	return out, nil
}

// ParseReplyList parses a reply/list response (the 二级评论 stream behind
// one comment, live-captured 2026-11-22). The envelope differs from the
// panel stream: items live at data.reply_list with the common block under
// a capital-C "Common" key and the item id at reply_id; paging info lives
// at data.comment_list_info with a plain offset cursor and an explicit
// total. Items reuse the panel item model. Anchoring the same route on a
// 二级 reply id returns its 三级 replies flat (互回靠 reply_to_reply_id
// 指认、reply_to_user_info 带被回者；2026-12-25 剧评实测：二级 37 条
// total=97=37+Σstat.reply_count，三级锚点 16/16 取全）。顺序
// 原样保留上游 reply_list（服务端二级最新/热度优先、小页甚至
// 热度混排且与后续页重叠，三级按其自身返回序），解析层不按
// 时间重排；跨页拼全量后调用方只按 id 去重、保留首次位置。
func ParseReplyList(raw []byte) (*PanelCommentListResult, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			List []struct {
				ReplyID          flexString      `json:"reply_id"`
				ReplyToCommentID flexString      `json:"reply_to_comment_id"`
				ReplyToReplyID   flexString      `json:"reply_to_reply_id"`
				ReplyToUserInfo  json.RawMessage `json:"reply_to_user_info"`
				Common           struct {
					CreateTimestamp flexInt64          `json:"create_timestamp"`
					Content         commentContentWire `json:"content"`
					UserInfo        struct {
						UserID   flexString      `json:"user_id"`
						BaseInfo json.RawMessage `json:"base_info"`
					} `json:"user_info"`
				} `json:"Common"`
				Stat struct {
					DiggCount  flexInt64 `json:"digg_count"`
					ReplyCount flexInt64 `json:"reply_count"`
				} `json:"stat"`
			} `json:"reply_list"`
			Info struct {
				Cursor  string    `json:"cursor"`
				HasMore bool      `json:"has_more"`
				Total   flexInt64 `json:"total"`
			} `json:"comment_list_info"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("reply list code %s", env.Code.String())
	}
	out := &PanelCommentListResult{Items: []model.CommentPanelItem{}}
	out.Cursor = env.Data.Info.Cursor
	out.HasMore = env.Data.Info.HasMore
	out.Total = int(env.Data.Info.Total)
	for _, row := range env.Data.List {
		images := row.Common.Content.images()
		if row.Common.Content.Text == "" && len(images) == 0 {
			continue
		}
		nick, avatar := panelBaseInfo(row.Common.UserInfo.BaseInfo)
		toUserID, toNick := replyToUser(row.ReplyToUserInfo)
		out.Items = append(out.Items, model.CommentPanelItem{
			ID:               row.ReplyID.String(),
			Text:             row.Common.Content.Text,
			UserID:           row.Common.UserInfo.UserID.String(),
			Nickname:         nick,
			Avatar:           avatar,
			DiggCount:        int64(row.Stat.DiggCount),
			ReplyCount:       int64(row.Stat.ReplyCount),
			CreateTimestamp:  int64(row.Common.CreateTimestamp),
			ReplyToCommentID: row.ReplyToCommentID.String(),
			ReplyToReplyID:   row.ReplyToReplyID.String(),
			ReplyToUserID:    toUserID,
			ReplyToNickname:  toNick,
			Images:           images,
		})
	}
	return out, nil
}

// replyToUser extracts the replied-to user from a reply item's
// reply_to_user_info (same user_info shape as the author block:
// user_id + base_info; empty object on 二级 items).
func replyToUser(raw json.RawMessage) (userID, nickname string) {
	if len(raw) == 0 {
		return "", ""
	}
	var u struct {
		UserID   flexString      `json:"user_id"`
		BaseInfo json.RawMessage `json:"base_info"`
	}
	if err := json.Unmarshal(raw, &u); err != nil {
		return "", ""
	}
	nickname, _ = panelBaseInfo(u.BaseInfo)
	return u.UserID.String(), nickname
}

// reviewUserTag extracts the identity badge （出品方 etc.) and VIP icon
// from a review item's common.user_info.user_tag object. The badge text
// and colors are server-issued (user_title_info[0]: zh_title + label
// colors); the background ships as a color plus a separate hex-alpha
// ("diaphaneity") string, composed here into #AARRGGBB form.
func reviewUserTag(raw json.RawMessage) (title, titleColor, titleBg, vipIcon string) {
	if len(raw) == 0 {
		return "", "", "", ""
	}
	var tag struct {
		VipIconURL    string `json:"vip_icon_url"`
		UserTitleInfo []struct {
			ZhTitle string `json:"zh_title"`
			// label 是被转义成字符串的 JSON（实测如此），先按字符串
			// 取出再解一层。
			Label string `json:"label"`
		} `json:"user_title_info"`
	}
	if err := json.Unmarshal(raw, &tag); err != nil {
		return "", "", "", ""
	}
	vipIcon = httpsURL(tag.VipIconURL)
	if len(tag.UserTitleInfo) == 0 {
		return "", "", "", vipIcon
	}
	t := tag.UserTitleInfo[0]
	title = t.ZhTitle
	var label struct {
		TitleText            string `json:"title_text"`
		TitleDefaultColor    string `json:"title_default_color"`
		BgDefaultColor       string `json:"bg_default_color"`
		BgDefaultDiaphaneity string `json:"bg_default_diaphaneity"`
	}
	if t.Label != "" {
		_ = json.Unmarshal([]byte(t.Label), &label)
	}
	if title == "" {
		title = label.TitleText
	}
	titleColor = label.TitleDefaultColor
	bg := label.BgDefaultColor
	if bg != "" && len(label.BgDefaultDiaphaneity) == 2 && strings.HasPrefix(bg, "#") && len(bg) == 7 {
		titleBg = "#" + label.BgDefaultDiaphaneity + bg[1:]
	} else {
		titleBg = bg
	}
	return title, titleColor, titleBg, vipIcon
}

// ParseSeriesReviewList parses a 剧评 list response (comment/list with
// the book-shaped body, live-verified 2026-12-05). The envelope matches
// the panel stream; per item it additionally reads expand.score /
// expand.score_suffix_text and the user_tag identity badge, and from
// data.extra the page-level blocks (ai_summary, filter_tag,
// credibility, collectors).
func ParseSeriesReviewList(raw []byte) (*SeriesReviewListResult, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			List []struct {
				Comment struct {
					ID     flexString `json:"comment_id"`
					Common struct {
						CreateTimestamp flexInt64          `json:"create_timestamp"`
						Content         commentContentWire `json:"content"`
						UserInfo        struct {
							UserID   flexString      `json:"user_id"`
							BaseInfo json.RawMessage `json:"base_info"`
							UserTag  json.RawMessage `json:"user_tag"`
						} `json:"user_info"`
					} `json:"common"`
					Expand struct {
						Score           flexScore `json:"score"`
						ScoreSuffixText string    `json:"score_suffix_text"`
					} `json:"expand"`
					Stat struct {
						DiggCount  flexInt64 `json:"digg_count"`
						ReplyCount flexInt64 `json:"reply_count"`
					} `json:"stat"`
				} `json:"comment"`
			} `json:"data_list"`
			Info  json.RawMessage `json:"common_list_info"`
			Extra json.RawMessage `json:"extra"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("series review list code %s", env.Code.String())
	}
	out := &SeriesReviewListResult{Page: model.SeriesReviewPage{Items: []model.SeriesReviewItem{}}}
	var info struct {
		Cursor  string `json:"cursor"`
		HasMore bool   `json:"has_more"`
	}
	if len(env.Data.Info) > 0 {
		_ = json.Unmarshal(env.Data.Info, &info)
	}
	out.Page.Cursor = info.Cursor
	out.Page.HasMore = info.HasMore
	out.Page.Total = panelCommentTotal(env.Data.Info, env.Data.Extra, info.Cursor)
	if len(env.Data.Extra) > 0 {
		var extra struct {
			AiSummary struct {
				OverallSummary string `json:"overall_summary"`
				Items          []struct {
					Dimension  string `json:"dimension"`
					SubComment string `json:"sub_comment"`
				} `json:"items"`
			} `json:"ai_summary"`
			FilterTag []struct {
				TagID   flexString `json:"tag_id"`
				TagName string     `json:"tag_name"`
				Count   flexInt64  `json:"count"`
			} `json:"filter_tag"`
			CredibilityScore flexScore `json:"credibility_score"`
			CredibilityCount flexInt64 `json:"credibility_score_count"`
			CollectorsCount  flexInt64 `json:"collectors_count"`
		}
		if err := json.Unmarshal(env.Data.Extra, &extra); err == nil {
			out.Page.AiSummary = extra.AiSummary.OverallSummary
			for _, it := range extra.AiSummary.Items {
				out.Page.AiItems = append(out.Page.AiItems, model.ReviewAiItem{Dimension: it.Dimension, Text: it.SubComment})
			}
			for _, t := range extra.FilterTag {
				out.Page.FilterTags = append(out.Page.FilterTags, model.ReviewFilterTag{ID: t.TagID.String(), Name: t.TagName, Count: int64(t.Count)})
			}
			out.Page.CredibilityScore = float64(extra.CredibilityScore)
			out.Page.CredibilityCount = int64(extra.CredibilityCount)
			out.Page.CollectorsCount = int64(extra.CollectorsCount)
		}
	}
	for _, row := range env.Data.List {
		c := row.Comment
		images := c.Common.Content.images()
		if c.Common.Content.Text == "" && len(images) == 0 {
			continue
		}
		nick, avatar := panelBaseInfo(c.Common.UserInfo.BaseInfo)
		title, titleColor, titleBg, vipIcon := reviewUserTag(c.Common.UserInfo.UserTag)
		out.Page.Items = append(out.Page.Items, model.SeriesReviewItem{
			CommentPanelItem: model.CommentPanelItem{
				ID:              c.ID.String(),
				Text:            c.Common.Content.Text,
				UserID:          c.Common.UserInfo.UserID.String(),
				Nickname:        nick,
				Avatar:          avatar,
				DiggCount:       int64(c.Stat.DiggCount),
				ReplyCount:      int64(c.Stat.ReplyCount),
				CreateTimestamp: int64(c.Common.CreateTimestamp),
				Images:          images,
			},
			Score:          float64(c.Expand.Score),
			ScoreSuffix:    c.Expand.ScoreSuffixText,
			UserTitle:      title,
			UserTitleColor: titleColor,
			UserTitleBg:    titleBg,
			VipIcon:        vipIcon,
		})
	}
	return out, nil
}

// ParseSeriesReviewSummary parses the legacy book-review endpoint
// behind the detail page's entry row (live-verified 2026-12-04/05):
// data carries the platform's own people-count context string, the
// score/comment counts and a flattened comment array whose score is a
// string ("10", "8.5").
func ParseSeriesReviewSummary(raw []byte) (*model.SeriesReviewSummary, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			Context    string    `json:"context"`
			ScoreCnt   flexInt64 `json:"score_cnt"`
			CommentCnt flexInt64 `json:"comment_cnt"`
			Comment    []struct {
				Text  string    `json:"text"`
				Score flexScore `json:"score"`
			} `json:"comment"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("series review summary code %s", env.Code.String())
	}
	out := &model.SeriesReviewSummary{
		Context:    env.Data.Context,
		ScoreCount: int64(env.Data.ScoreCnt),
		CommentCnt: int64(env.Data.CommentCnt),
	}
	for _, cm := range env.Data.Comment {
		if cm.Text == "" {
			continue
		}
		out.FirstText = cm.Text
		out.FirstScore = float64(cm.Score)
		out.HasFirst = true
		break
	}
	return out, nil
}

// panelBaseInfo extracts nickname and avatar URL from a comment item's
// user_info.base_info object. The danmaku stream ships this object empty;
// the panel stream populates it. Avatar may be a plain URL string or an
// image object with url_list/uri.
func panelBaseInfo(raw json.RawMessage) (string, string) {
	if len(raw) == 0 {
		return "", ""
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", ""
	}
	str := func(keys ...string) string {
		for _, k := range keys {
			if s, ok := m[k].(string); ok && s != "" {
				return s
			}
		}
		return ""
	}
	nick := str("user_name", "nickname", "nick_name", "name")
	avatar := str("user_avatar", "expand_user_avatar", "avatar_url", "avatar_thumb_url", "avatar_medium_url")
	// user_avatar 有时是 .heic 链接（如剧评出品方头像）；优先改取
	// expand_user_avatar 的 jpeg 版。expand 也是 .heic 时走
	// heicAvatarFallback（无签名换 .png 模板、签名原样透传给
	// 调用方解码），不丢弃成空串。
	if isHeicURL(avatar) {
		if alt := str("expand_user_avatar", "avatar_url", "avatar_thumb_url", "avatar_medium_url"); alt != "" && !isHeicURL(alt) {
			avatar = alt
		} else if alt != "" {
			avatar = heicAvatarFallback(alt)
		} else {
			avatar = heicAvatarFallback(avatar)
		}
	}
	avatar = httpsURL(avatar)
	if avatar == "" {
		for _, k := range []string{"avatar", "avatar_thumb", "avatar_medium", "avatar_large"} {
			switch v := m[k].(type) {
			case string:
				if v != "" {
					avatar = v
				}
			case map[string]any:
				if list, ok := v["url_list"].([]any); ok && len(list) > 0 {
					if s, ok := list[0].(string); ok {
						avatar = s
					}
				}
				if avatar == "" {
					if s, ok := v["uri"].(string); ok {
						avatar = s
					}
				}
			}
			if avatar != "" {
				break
			}
		}
		// 对象形头像同样过 https + .heic 兜底，不下发必失败的链接。
		avatar = httpsURL(heicAvatarFallback(avatar))
	}
	return nick, avatar
}

// panelCommentTotal finds the panel's total comment count (requested with
// need_count=true): a numeric total/comment_count in common_list_info or
// extra, or embedded in the cursor JSON.
func panelCommentTotal(info, extra json.RawMessage, cursor string) int {
	for _, rawMsg := range []json.RawMessage{info, extra} {
		if len(rawMsg) == 0 {
			continue
		}
		var v any
		if err := json.Unmarshal(rawMsg, &v); err != nil {
			continue
		}
		for _, key := range []string{"comment_count", "total_count", "total"} {
			if n, ok := findCount(v, key); ok {
				return n
			}
		}
	}
	for _, s := range []string{cursor, decodeBase64Loose(cursor)} {
		if s == "" {
			continue
		}
		var v any
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			continue
		}
		for _, key := range []string{"comment_count", "total_count"} {
			if n, ok := findCount(v, key); ok {
				return n
			}
		}
	}
	return 0
}

// danmakuCount reads the service-reported danmaku_count carried inside the
// comment/list cursor. The cursor is an opaque string; observed values are
// JSON (possibly base64-wrapped). It returns 0 when the count is absent.
func danmakuCount(cursor string) int {
	for _, s := range []string{cursor, decodeBase64Loose(cursor)} {
		if s == "" {
			continue
		}
		var v any
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			continue
		}
		if n, ok := findCount(v, "danmaku_count"); ok {
			return n
		}
	}
	return 0
}

func decodeBase64Loose(s string) string {
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.RawURLEncoding} {
		if b, err := enc.DecodeString(s); err == nil {
			return string(b)
		}
	}
	return ""
}

func findCount(v any, key string) (int, bool) {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if k == key {
				if f, ok := val.(float64); ok {
					return int(f), true
				}
				if s, ok := val.(string); ok {
					if n, err := strconv.Atoi(s); err == nil {
						return n, true
					}
				}
			}
			if n, ok := findCount(val, key); ok {
				return n, true
			}
		}
	case []any:
		for _, e := range t {
			if n, ok := findCount(e, key); ok {
				return n, true
			}
		}
	}
	return 0, false
}

// PlanCell is one cell of a plan feed.
type PlanCell struct {
	ShowType  int
	CellID    string
	CellName  string
	SessionID string
	Items     []model.SeriesSummary
}

// decodeSeriesList reads a list of series rows from a cell payload.
func decodeSeriesList(raw json.RawMessage) []model.SeriesSummary {
	b := bytes.TrimSpace(raw)
	if len(b) == 0 || string(b) == "null" || b[0] != '[' {
		return nil
	}
	var rows []struct {
		ID      flexString `json:"series_id_str"`
		Numeric flexString `json:"series_id"`
		Vid     flexString `json:"vid"`
		Title   string     `json:"series_title"`
		RawTtl  string     `json:"title"`
		Cover   string     `json:"series_cover"`
		RawCvr  string     `json:"cover"`
		Intro   string     `json:"series_intro"`
		Count   int        `json:"episode_cnt"`
		Status  int        `json:"series_status"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil
	}
	var rich []catalogVideo
	_ = json.Unmarshal(b, &rich)
	out := make([]model.SeriesSummary, 0, len(rows))
	for i, r := range rows {
		id := r.ID.String()
		if id == "" {
			id = r.Numeric.String()
		}
		if id == "" {
			id = r.Vid.String()
		}
		title := firstNonEmpty(r.Title, r.RawTtl)
		if id == "" || strings.TrimSpace(title) == "" {
			continue
		}
		cover := firstNonEmpty(r.Cover, r.RawCvr)
		sum := model.SeriesSummary{
			ID: id, Title: title, Description: oneLineText(r.Intro),
			CoverURL: cover, CoverExpiresAt: URLLifetime(cover), EpisodeCount: r.Count,
		}
		if i < len(rich) {
			enrichSummary(&sum, rich[i])
		}
		out = append(out, sum)
	}
	return out
}

// ShortFilterResult is one answer of the short-drama filter page: its
// selector rows (a panel request) or matching series rows (a content request).
type ShortFilterResult struct {
	Rows       []model.FilterRow
	Items      []model.SeriesSummary
	NextOffset int
	HasMore    bool
	SessionID  string
}

// ParseShortFilter reads /reading/distribution/category/landpage/.
func ParseShortFilter(raw []byte) (*ShortFilterResult, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			NextOffset int        `json:"next_offset"`
			HasMore    bool       `json:"has_more"`
			SessionID  flexString `json:"session_id"`
			Rows       []struct {
				Type  string `json:"type"`
				Name  string `json:"row_name"`
				Items []struct {
					Name string     `json:"show_name"`
					ID   flexString `json:"selector_item_id"`
				} `json:"items"`
			} `json:"selector_rows"`
			VideoData json.RawMessage `json:"video_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("short filter code %s", env.Code.String())
	}
	out := &ShortFilterResult{
		NextOffset: env.Data.NextOffset, HasMore: env.Data.HasMore, SessionID: env.Data.SessionID.String(),
		Items: decodeSeriesList(env.Data.VideoData),
	}
	if out.Items == nil {
		out.Items = []model.SeriesSummary{}
	}
	for _, r := range env.Data.Rows {
		row := model.FilterRow{Key: r.Type, Name: r.Name}
		for _, it := range r.Items {
			if id := it.ID.String(); id != "" {
				row.Options = append(row.Options, model.FilterOption{Name: it.Name, Value: id})
			}
		}
		if row.Key != "" {
			out.Rows = append(out.Rows, row)
		}
	}
	return out, nil
}

// ShortRankResult is one page of the short-drama ranking page.
type ShortRankResult struct {
	Contents   []model.RankContent
	Items      []model.RankItem
	NextOffset int
	HasMore    bool
	SessionID  string
	Version    string
}

// promotedText marks a row inserted into a short-drama ranking: the app shows
// it without a position, and its rank copies the next row's (observed).
const promotedText = "平台推荐"

// ParseShortRank reads cell/change on the short-drama ranking cell: the
// content/list catalog of the page selector, and the ranked rows of the
// selected list.
func ParseShortRank(raw []byte) (*ShortRankResult, error) {
	type option struct {
		Name     string     `json:"show_name"`
		ID       flexString `json:"selector_item_id"`
		Selected bool       `json:"is_selected"`
		Sub      struct {
			OuterRow struct {
				Items []struct {
					Name     string     `json:"show_name"`
					ID       flexString `json:"selector_item_id"`
					Selected bool       `json:"is_selected"`
				} `json:"items"`
			} `json:"outer_row"`
		} `json:"sub_cell_selector"`
	}
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			NextOffset int        `json:"next_offset"`
			HasMore    bool       `json:"has_more"`
			SessionID  flexString `json:"session_id"`
			Version    flexString `json:"rank_version"`
			CellView   struct {
				Selector struct {
					OuterRow struct {
						Items []option `json:"items"`
					} `json:"outer_row"`
				} `json:"cell_selector"`
				CellData []struct {
					VideoData []struct {
						SeriesID flexString      `json:"series_id"`
						Title    string          `json:"title"`
						Cover    string          `json:"cover"`
						Count    flexInt         `json:"episode_cnt"`
						Rec      json.RawMessage `json:"recommend_info"`
						RecText  struct {
							Text string `json:"RecommendText"`
						} `json:"rec_text_item"`
						Desc              string         `json:"video_desc"`
						Score             flexScore      `json:"score"`
						SubTitleList      []subTitleItem `json:"sub_title_list"`
						SecondaryInfoList []subTitleItem `json:"secondary_info_list"`
						TagInfo           struct {
							Text string `json:"text"`
						} `json:"tag_info"`
					} `json:"video_data"`
					Users []struct {
						Info struct {
							Base struct {
								Name    string     `json:"user_name"`
								Avatar  string     `json:"user_avatar"`
								ActorID flexString `json:"actor_id_str"`
								UserID  flexString `json:"user_id"`
							} `json:"base_info"`
						} `json:"user_info"`
						RecText struct {
							Text string `json:"RecommendText"`
						} `json:"rec_text_item"`
						Intro     string `json:"intro"`
						SubTitles []struct {
							Content string `json:"content"`
						} `json:"sub_title_list"`
						Change *struct {
							Kind  flexInt `json:"rank_change_type"`
							Moved flexInt `json:"ChangeNum"`
						} `json:"rank_change_data"`
					} `json:"ugc_user_data"`
				} `json:"cell_data"`
			} `json:"cell_view"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("short rank code %s", env.Code.String())
	}
	d := env.Data
	out := &ShortRankResult{
		NextOffset: d.NextOffset, HasMore: d.HasMore, SessionID: d.SessionID.String(),
		Version: d.Version.String(), Items: []model.RankItem{},
	}
	for _, c := range d.CellView.Selector.OuterRow.Items {
		content := model.RankContent{ID: c.ID.String(), Name: c.Name, Selected: c.Selected}
		for _, l := range c.Sub.OuterRow.Items {
			content.Boards = append(content.Boards, model.RankBoard{ID: l.ID.String(), Name: l.Name, Selected: l.Selected})
		}
		if content.ID != "" {
			out.Contents = append(out.Contents, content)
		}
	}
	for _, cell := range d.CellView.CellData {
		for _, v := range cell.VideoData {
			id, title := v.SeriesID.String(), strings.TrimSpace(v.Title)
			if id == "" || title == "" {
				continue
			}
			rankItem := model.RankItem{
				Position: len(out.Items) + 1, Rank: recommendRank(v.Rec), SeriesID: id, Title: title,
				CoverURL: v.Cover, Score: v.RecText.Text, EpisodeCount: int(v.Count),
				Promoted:    v.RecText.Text == promotedText,
				Description: strings.TrimSpace(v.Desc), TagText: strings.TrimSpace(v.TagInfo.Text),
			}
			if v.Score > 0 {
				rankItem.Rating = strconv.FormatFloat(float64(v.Score), 'f', -1, 64)
			}
			rankActors := make([]string, 0, 2)
			for _, it := range v.SubTitleList {
				switch it.DataType {
				case 3:
					if rankItem.Category == "" {
						rankItem.Category = it.Content
					}
				case 23:
					if it.Content != "" {
						rankActors = append(rankActors, it.Content)
					}
				}
			}
			rankItem.Actors = strings.Join(rankActors, " / ")
			for _, it := range v.SecondaryInfoList {
				if it.DataType == 1 && it.Content != "" {
					rankItem.HeatText = it.Content
					break
				}
			}
			out.Items = append(out.Items, rankItem)
		}
		// The actor ranking (ShortRankActors) lists people instead.
		for _, u := range cell.Users {
			b := u.Info.Base
			id := firstNonEmpty(b.ActorID.String(), b.UserID.String())
			name := strings.TrimSpace(b.Name)
			if id == "" || name == "" {
				continue
			}
			item := model.RankItem{
				Position: len(out.Items) + 1, ActorID: id, UserID: b.UserID.String(), Actor: name, AvatarURL: b.Avatar,
				Score: u.RecText.Text, Intro: u.Intro,
			}
			for _, s := range u.SubTitles {
				if s.Content != "" {
					item.Details = append(item.Details, s.Content)
				}
			}
			if u.Change != nil {
				item.Change = &model.RankChange{Kind: model.RankChangeKind(u.Change.Kind), Places: int(u.Change.Moved)}
			}
			out.Items = append(out.Items, item)
		}
	}
	return out, nil
}

// ParseCategoryLanding reads a category landing page: its filter options and
// the book rows for the current filter.
func ParseCategoryLanding(raw []byte) (*model.CategoryPage, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			Offset  int             `json:"offset"`
			HasMore bool            `json:"has_more"`
			Rule    json.RawMessage `json:"rule"`
			Books   []struct {
				ID         flexString `json:"book_id"`
				Title      string     `json:"book_name"`
				Author     string     `json:"author"`
				Abstract   string     `json:"abstract"`
				Cover      string     `json:"thumb_url"`
				Category   string     `json:"category"`
				Words      flexInt64  `json:"word_number"`
				Score      flexString `json:"score"`
				Chapters   flexInt64  `json:"chapter_number"`
				TotalPrice flexInt64  `json:"total_price"`
				// related_audio_bookids 是一个字符串，形如
				// "[6959807164047166471,7647444871128566846]"，不是 JSON 数组。
				AudioIDs string `json:"related_audio_bookids"`
			} `json:"book_info"`
			Category struct {
				ID    flexInt `json:"id"`
				Name  string  `json:"name"`
				Desc  string  `json:"description"`
				Books flexInt `json:"book_num"`
			} `json:"category"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("category code %s", env.Code.String())
	}
	out := &model.CategoryPage{
		CategoryID:   strconv.Itoa(int(env.Data.Category.ID)),
		CategoryName: env.Data.Category.Name,
		Description:  env.Data.Category.Desc,
		HasMore:      env.Data.HasMore,
		NextOffset:   env.Data.Offset,
	}
	if raw := nonEmptyJSON(env.Data.Rule); len(raw) > 0 && raw[0] == '{' {
		var rule map[string]json.RawMessage
		if err := json.Unmarshal(raw, &rule); err == nil {
			for _, key := range []string{"book_status", "sort_by", "sub_category", "word_type"} {
				body, ok := rule[key]
				if !ok {
					continue
				}
				var opts []struct {
					Name  string `json:"name"`
					Value string `json:"value"`
				}
				if err := json.Unmarshal(body, &opts); err != nil {
					continue
				}
				group := model.FilterGroup{Key: key}
				for _, o := range opts {
					group.Options = append(group.Options, model.FilterOption{Name: o.Name, Value: o.Value})
				}
				out.Filters = append(out.Filters, group)
			}
		}
	}
	items := make([]model.SeriesSummary, 0, len(env.Data.Books))
	for _, b := range env.Data.Books {
		id := b.ID.String()
		if id == "" || strings.TrimSpace(b.Title) == "" {
			continue
		}
		var audioIDs []string
		for _, a := range strings.Split(strings.Trim(b.AudioIDs, "[]"), ",") {
			if s := strings.TrimSpace(a); s != "" {
				audioIDs = append(audioIDs, s)
			}
		}
		items = append(items, model.SeriesSummary{
			ID: id, Title: b.Title, Description: oneLineText(b.Abstract),
			CoverURL: b.Cover, CoverExpiresAt: URLLifetime(b.Cover),
			Author: b.Author, Category: b.Category, Words: int64(b.Words),
			Rating:       strings.TrimSpace(b.Score.String()),
			EpisodeCount: int(b.Chapters), TotalPrice: int64(b.TotalPrice),
			AudioBookIDs: audioIDs,
		})
	}
	out.Items = items
	return out, nil
}

// ErrEmptyModel marks a response that carried no media model at all
// (the anonymous-empty shape); the sdk layer maps it to its own
// ErrAnonymousLimited so device rotation can kick in.
var ErrEmptyModel = errors.New("protocol: response has no media model")

// ErrDegradeNoCrypt marks registerkey code 500003
// (DEGRADE_NONEED_CRYPT): the service waives encryption for this
// identity and chapter content may arrive as plaintext HTML. The
// SDK transport normally surfaces 500003 as a CodeError before
// parsing; ParseRegisterKey returns this for direct callers too.
var ErrDegradeNoCrypt = errors.New("protocol: registerkey degrade, no crypt needed")

// ErrKMSKey marks a registerkey response carrying kmskey instead of
// the wrapped key: that is the native CryptManager path, which this
// SDK deliberately does not implement (no official .so). It must
// surface as its own error, never as an empty key.
var ErrKMSKey = errors.New("protocol: registerkey returned kmskey (native crypt path unsupported)")

// ParseRegisterKey reads a registerkey response and returns the wrapped
// content key (data.key). CryptERR codes (500000-500006) are named in
// the error; 500003 maps to ErrDegradeNoCrypt.
func ParseRegisterKey(raw []byte) (string, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    struct {
			Key    string `json:"key"`
			KMSKey string `json:"kmskey"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return "", err
	}
	if env.Code.String() == "500003" {
		return "", ErrDegradeNoCrypt
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return "", fmt.Errorf("registerkey code %s (%s): %s", env.Code.String(), cryptCodeName(env.Code.String()), env.Message)
	}
	if env.Data.Key == "" && env.Data.KMSKey != "" {
		return "", ErrKMSKey
	}
	if env.Data.Key == "" {
		return "", fmt.Errorf("%w: registerkey returned no key", ErrEmptyModel)
	}
	return env.Data.Key, nil
}

// cryptCodeName names the CryptERR table for error messages.
func cryptCodeName(code string) string {
	switch code {
	case "500000":
		return "KEY_TOO_OLD"
	case "500001":
		return "ESCAPE_KEY"
	case "500002":
		return "VERIFY_FAIL"
	case "500003":
		return "DEGRADE_NONEED_CRYPT"
	case "500004":
		return "CKEY_FAIL"
	case "500005":
		return "KMSKEY_FAIL"
	case "500006":
		return "UNSUPPORT_VERSION"
	}
	return "unknown"
}

// ParseAudioPlayInfo reads an audio/playinfo response into a media model.
// The response is not the standard playback envelope: data is an ARRAY of
// per-chapter entries whose video_model string is the same TTVideoEngine
// model ParsePlayback consumes, so the matching entry's model is wrapped
// in a synthetic envelope and handed to ParsePlayback.
func ParseAudioPlayInfo(raw []byte, itemID string) (*model.Playback, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    []struct {
			ItemID     flexString `json:"item_id"`
			VideoModel string     `json:"video_model"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("audio playinfo code %s", env.Code.String())
	}
	var modelStr string
	for _, e := range env.Data {
		if e.ItemID.String() == itemID && e.VideoModel != "" {
			modelStr = e.VideoModel
			break
		}
		if modelStr == "" && e.VideoModel != "" {
			modelStr = e.VideoModel
		}
	}
	if modelStr == "" {
		return nil, fmt.Errorf("%w for item %s", ErrEmptyModel, itemID)
	}
	wrapped, err := json.Marshal(map[string]any{
		"code":    0,
		"message": "SUCCESS",
		"data":    map[string]any{"video_model": modelStr},
	})
	if err != nil {
		return nil, err
	}
	return ParsePlayback(wrapped, itemID)
}

// ReaderFull is the parsed shape of one /reading/reader/full/v response
// before decryption. Content holds the wrapped ciphertext; when the
// identity has not registered a content key (or its binding lapsed)
// Content is the literal string "Invalid" with CryptStatus 2 — that
// is a key-binding state, not a paywall (anonymous full text verified
// 2026-12-20, paid anchors included).
type ReaderFull struct {
	Title          string
	Content        string
	CryptStatus    int
	CompressStatus int
	FreeParaNums   int
	ParagraphsNum  int
	KeyVersion     int
	AuthorSpeak    string
	// From novel_data (~140 fields; only navigation/progress mapped).
	PrevItemID       string
	NextItemID       string
	Order            int
	RealChapterOrder int
	ProgressRate     float64
}

// ParseReaderFull reads a reader/full response envelope.
func ParseReaderFull(raw []byte) (*ReaderFull, error) {
	var env struct {
		Code    flexString `json:"code"`
		Message string     `json:"message"`
		Data    struct {
			Title          string  `json:"title"`
			Content        string  `json:"content"`
			CryptStatus    flexInt `json:"crypt_status"`
			CompressStatus flexInt `json:"compress_status"`
			FreeParaNums   flexInt `json:"free_para_nums"`
			ParagraphsNum  flexInt `json:"paragraphs_num"`
			KeyVersion     flexInt `json:"key_version"`
			AuthorSpeak    string  `json:"author_speak"`
			NovelData      struct {
				PreItemID        flexString `json:"pre_item_id"`
				NextItemID       flexString `json:"next_item_id"`
				Order            flexInt    `json:"order"`
				RealChapterOrder flexInt    `json:"real_chapter_order"`
				ProgressRate     flexScore  `json:"progress_rate"`
			} `json:"novel_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("reader full code %s: %s", env.Code.String(), env.Message)
	}
	d := env.Data
	return &ReaderFull{
		Title:            d.Title,
		Content:          d.Content,
		CryptStatus:      int(d.CryptStatus),
		CompressStatus:   int(d.CompressStatus),
		FreeParaNums:     int(d.FreeParaNums),
		ParagraphsNum:    int(d.ParagraphsNum),
		KeyVersion:       int(d.KeyVersion),
		AuthorSpeak:      d.AuthorSpeak,
		PrevItemID:       d.NovelData.PreItemID.String(),
		NextItemID:       d.NovelData.NextItemID.String(),
		Order:            int(d.NovelData.Order),
		RealChapterOrder: int(d.NovelData.RealChapterOrder),
		ProgressRate:     float64(d.NovelData.ProgressRate),
	}, nil
}

// ParseToneInfo reads an audio/toneinfo response: whether the book has
// playable tones at all, and the related novel's book id when the book
// itself is an audiobook.
func ParseToneInfo(raw []byte) (*model.ToneInfo, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			RelateNovelID flexString      `json:"relate_novel_bookid"`
			Tones         json.RawMessage `json:"tones"`
			TTSTones      json.RawMessage `json:"tts_tones"`
			AudioTones    json.RawMessage `json:"audio_tones"`
			RecommendTone int             `json:"recommend_tone"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("tone info code %s", env.Code.String())
	}
	has := func(r json.RawMessage) bool {
		t := bytes.TrimSpace(r)
		return len(t) > 2 && string(t) != "null" && string(t) != "[]"
	}
	var ttsIDs []int
	var entries []model.ToneEntry
	if has(env.Data.AudioTones) {
		var tones []struct {
			ABookID flexString `json:"abook_id"`
			Title   string     `json:"title"`
		}
		if err := json.Unmarshal(env.Data.AudioTones, &tones); err == nil {
			for _, t := range tones {
				if t.ABookID.String() == "" {
					continue
				}
				entries = append(entries, model.ToneEntry{
					Title:   t.Title,
					Human:   true,
					ABookID: t.ABookID.String(),
				})
			}
		}
	}
	if has(env.Data.TTSTones) {
		var tones []struct {
			ID          int    `json:"id"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Badge       string `json:"badge"`
		}
		if err := json.Unmarshal(env.Data.TTSTones, &tones); err == nil {
			for _, t := range tones {
				if t.ID > 0 {
					ttsIDs = append(ttsIDs, t.ID)
					entries = append(entries, model.ToneEntry{
						ID:          t.ID,
						Title:       t.Title,
						Description: t.Description,
						Badge:       t.Badge,
					})
				}
			}
		}
	}
	relateNovelID := env.Data.RelateNovelID.String()
	if relateNovelID == "0" {
		// 服务端未填关联小说时 relate_novel_bookid 返回数字 0，不是合法 id；
		// 归一化为空串，避免下游把 "0" 误当成有声书关联 id
		//（《撩完藏族老板后》因此被误判有声书入口、听书只试 tone 0 报 NO_THIS_TONE）。
		relateNovelID = ""
	}
	return &model.ToneInfo{
		RelateNovelID: relateNovelID,
		HasTones:      has(env.Data.Tones) || has(env.Data.TTSTones),
		HasAudioTones: has(env.Data.AudioTones),
		RecommendTone: env.Data.RecommendTone,
		TTSToneIDs:    ttsIDs,
		Tones:         entries,
	}, nil
}

// oneLineText keeps the first sentence of a long abstract.
func oneLineText(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\n"); i >= 0 {
		s = s[:i]
	}
	if len(s) > 120 {
		s = s[:120]
	}
	return strings.Join(strings.Fields(s), " ")
}

// ParseSuggest reads search suggestions.
//
// The live response carries data.query_result (plain strings) and
// data.query_result_v2 (rich rows with name, keyword, word_type and a
// highlighted snippet). The rich rows win because they keep the keyword the
// search page actually submits.
func ParseSuggest(raw []byte) ([]model.Suggestion, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			QueryKey string          `json:"query_key"`
			Plain    []string        `json:"query_result"`
			Rich     json.RawMessage `json:"query_result_v2"`
			Suggest  json.RawMessage `json:"suggest_result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("suggest code %s", env.Code.String())
	}
	for _, list := range []json.RawMessage{env.Data.Rich, env.Data.Suggest} {
		if len(bytes.TrimSpace(list)) == 0 || string(bytes.TrimSpace(list)) == "null" {
			continue
		}
		var rows []struct {
			Name    string `json:"name"`
			Keyword string `json:"keyword"`
			Type    int    `json:"word_type"`
		}
		if err := json.Unmarshal(list, &rows); err != nil {
			continue
		}
		out := make([]model.Suggestion, 0, len(rows))
		for _, r := range rows {
			text := strings.TrimSpace(r.Name)
			if text == "" {
				continue
			}
			keyword := strings.TrimSpace(r.Keyword)
			if keyword == "" || len(keyword) > 40 || !isDigits(keyword) {
				// A word_type row may carry the query text in keyword; a long
				// numeric keyword is a content ID and is kept as the target.
				keyword = text
			}
			out = append(out, model.Suggestion{Text: text, Keyword: keyword, Kind: r.Type})
		}
		if len(out) > 0 {
			return out, nil
		}
	}
	out := make([]model.Suggestion, 0, len(env.Data.Plain))
	for _, w := range env.Data.Plain {
		if text := strings.TrimSpace(w); text != "" {
			out = append(out, model.Suggestion{Text: text, Keyword: text})
		}
	}
	return out, nil
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// ParseCategoryFront reads the category shell: its tab list. The item lists
// come from ParseCategoryLanding per tab.
func ParseCategoryFront(raw []byte) (*model.CategoryPage, error) {
	var env struct {
		Code flexString `json:"code"`
		Data struct {
			Config struct {
				DefaultTab flexInt   `json:"default_tab"`
				Names      []string  `json:"tab_name_list"`
				Tabs       []flexInt `json:"tab_type_list"`
			} `json:"category_tab_config"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("category code %s", env.Code.String())
	}
	out := &model.CategoryPage{DefaultTab: int(env.Data.Config.DefaultTab), Items: []model.SeriesSummary{}}
	names := env.Data.Config.Names
	for i, tab := range env.Data.Config.Tabs {
		name := ""
		if i < len(names) {
			name = names[i]
		}
		out.Tabs = append(out.Tabs, model.FilterOption{Name: name, Value: strconv.Itoa(int(tab))})
	}
	return out, nil
}

// ParseRankGroups reads the ranking channels a bookmall tab advertises.
//
// The 经典 tab carries a ranking cell whose rank_with_category_data.rank_algo_list
// names each ranking (rank_algo + rank_name). The walk is structural because the
// cell sits inside a nested cell tree.
func ParseRankGroups(raw []byte) []model.RankList {
	var root any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []model.RankList
	var walk func(v any)
	walk = func(v any) {
		switch node := v.(type) {
		case map[string]any:
			if data, ok := node["rank_with_category_data"].(map[string]any); ok {
				if list, ok := data["rank_algo_list"].([]any); ok {
					for _, entry := range list {
						item, ok := entry.(map[string]any)
						if !ok {
							continue
						}
						algo := jsonNumber(item["rank_algo"])
						name, _ := item["rank_name"].(string)
						if algo == "" || name == "" || seen[algo] {
							continue
						}
						seen[algo] = true
						out = append(out, model.RankList{ID: algo, Name: name})
					}
				}
			}
			for _, child := range node {
				walk(child)
			}
		case []any:
			for _, child := range node {
				walk(child)
			}
		}
	}
	walk(root)
	return out
}

// jsonNumber renders a JSON number or numeric string as a plain string.
func jsonNumber(v any) string {
	switch n := v.(type) {
	case float64:
		return strconv.FormatInt(int64(n), 10)
	case string:
		return strings.TrimSpace(n)
	}
	return ""
}

// ParseCue reads the search box's rotating hints.
//
// The live response carries data_v1[] with {text, is_default} rows (for
// example 书名 / 主角 / 作者 / 书籍类型) plus a single data.text; cue_type
// variants may return a plain word list instead, which is accepted too.
func ParseCue(raw []byte) ([]string, error) {
	var env struct {
		Code   flexString `json:"code"`
		DataV1 []struct {
			Text string `json:"text"`
		} `json:"data_v1"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code.String() != "" && env.Code.String() != "0" {
		return nil, fmt.Errorf("cue code %s", env.Code.String())
	}
	out := make([]string, 0, len(env.DataV1))
	for _, row := range env.DataV1 {
		if t := strings.TrimSpace(row.Text); t != "" {
			out = append(out, t)
		}
	}
	return dedupeStrings(out), nil
}

// dedupeStrings keeps the first occurrence of each value.
func dedupeStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// ParseRelatedVideo 解析 related_video 响应：data.related_video_
// version_list 是改编短剧版本列表（cover/title/video_version_id/
// sub_title_list）。列表为空（该小说暂无改编或参数未命中）时返
// 回空切片而非错误——调用方据此决定是否展示「相关短剧」区。
func ParseRelatedVideo(raw []byte) ([]model.RelatedVideo, error) {
	var env struct {
		Code int `json:"code"`
		Data struct {
			VersionList []struct {
				Cover          string         `json:"cover"`
				Title          string         `json:"title"`
				VideoVersionID string         `json:"video_version_id"`
				SubTitleList   []subTitleItem `json:"sub_title_list"`
			} `json:"related_video_version_list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code != 0 {
		return nil, fmt.Errorf("related video: code %d", env.Code)
	}
	out := make([]model.RelatedVideo, 0, len(env.Data.VersionList))
	for _, v := range env.Data.VersionList {
		if v.VideoVersionID == "" {
			continue
		}
		sub := ""
		for _, st := range v.SubTitleList {
			if st.Content != "" {
				if sub != "" {
					sub += " · "
				}
				sub += st.Content
			}
		}
		out = append(out, model.RelatedVideo{
			VideoVersionID: v.VideoVersionID,
			Title:          v.Title,
			Cover:          v.Cover,
			SubTitle:       sub,
		})
	}
	return out, nil
}

// ParsePlanRelated 解析 plan 接口（detail_page_more_related）
// 的响应：递归找 show_type=547 的那格，取其 video_data 数组
// 原样返回（家族季与跨改编都在内，排除由调用方 RelatedWorks
// 按角标做）。格子找不到时返回空列表而非错误——调用方据此
// 整区不显示。2026-12-07 实测结构：废土 7 条、万妖 28 条，
// 每条带 series_id/title/cover/episode_cnt/score/season_index/
// tag_info.text/vertical。
func ParsePlanRelated(raw []byte) ([]model.RelatedWork, error) {
	var env struct {
		Code int    `json:"code"`
		Data any    `json:"data"`
		Msg  string `json:"message"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code != 0 {
		return nil, fmt.Errorf("plan related: code %d", env.Code)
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
		return []model.RelatedWork{}, nil
	}
	items, _ := slot["video_data"].([]any)
	out := make([]model.RelatedWork, 0, len(items))
	for _, it := range items {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		str := func(k string) string {
			s, _ := m[k].(string)
			return s
		}
		num := func(k string) int {
			f, _ := m[k].(float64)
			return int(f)
		}
		tag := ""
		if ti, ok := m["tag_info"].(map[string]any); ok {
			tag, _ = ti["text"].(string)
		}
		w := model.RelatedWork{
			SeriesID:     str("series_id"),
			Title:        str("title"),
			Cover:        str("cover"),
			EpisodeCount: num("episode_cnt"),
			Score:        str("score"),
			SeasonIndex:  num("season_index"),
			TagText:      tag,
			Vertical:     m["vertical"] == true,
		}
		if w.SeriesID == "" {
			continue
		}
		w.Upcoming = w.EpisodeCount == 0
		out = append(out, w)
	}
	return out, nil
}

// GuessPlan 是 ParsePlanGuess 的结果：507 短剧直出，外加第一个
// 557 图文贴的展开坐标（506 全是 557、没有 507 时才用）。
type GuessPlan struct {
	Dramas []model.GuessDrama
	// ExpandCellID / ExpandPlanID 是第一个 557 子 cell 的 cell_url
	// 里解出的 cell_id / plan_id；没有 557 时为空。
	ExpandCellID string
	ExpandPlanID string
}

// ParsePlanGuess 解析 plan 接口（detail_page_more_related）响应里的
// show_type=506「猜你喜欢」格：507 子 cell 的 video_data 是短剧直出
// （剧名、热度文案、评分、集数、标签、.heic 封面）；557 子 cell 只有
// Lynx 链接，取第一个的 plan_id/cell_id 供调用方展开 cell/change——
// 9 个 557 格指向同一张剧单页（2026-12-07 废土实测，全相同），只展
// 一次。504 子 cell 在 plan 里不带帖子内容，不处理。506 格找不到时
// 返回空结果而非错误。
func ParsePlanGuess(raw []byte) (GuessPlan, error) {
	var env struct {
		Code int    `json:"code"`
		Data any    `json:"data"`
		Msg  string `json:"message"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return GuessPlan{}, err
	}
	if env.Code != 0 {
		return GuessPlan{}, fmt.Errorf("plan guess: code %d", env.Code)
	}
	var slot map[string]any
	var find func(v any) bool
	find = func(v any) bool {
		switch t := v.(type) {
		case map[string]any:
			if st, ok := t["show_type"].(float64); ok && st == 506 {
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
		return GuessPlan{}, nil
	}
	out := GuessPlan{}
	seen := map[string]bool{}
	subs, _ := slot["cell_data"].([]any)
	for _, s := range subs {
		sm, ok := s.(map[string]any)
		if !ok {
			continue
		}
		st, _ := sm["show_type"].(float64)
		switch int(st) {
		case 507:
			items, _ := sm["video_data"].([]any)
			for _, it := range items {
				m, ok := it.(map[string]any)
				if !ok {
					continue
				}
				w := guessDramaFromMap(m)
				if w.SeriesID == "" || seen[w.SeriesID] {
					continue
				}
				seen[w.SeriesID] = true
				out.Dramas = append(out.Dramas, w)
			}
		case 557:
			if out.ExpandCellID != "" {
				continue
			}
			u, _ := sm["cell_url"].(string)
			out.ExpandCellID, out.ExpandPlanID = decodeCellChangeIDs(u)
		}
	}
	return out, nil
}

// findShowTypeCell 在 plan/cell 响应里递归找第一个 show_type == st 的 cell。
func findShowTypeCell(v any, st float64) map[string]any {
	switch t := v.(type) {
	case map[string]any:
		if s, ok := t["show_type"].(float64); ok && s == st {
			return t
		}
		for _, child := range t {
			if found := findShowTypeCell(child, st); found != nil {
				return found
			}
		}
	case []any:
		for _, child := range t {
			if found := findShowTypeCell(child, st); found != nil {
				return found
			}
		}
	}
	return nil
}

// ParsePlanGuessCellID 从 plan 响应里取 show_type=506 格的 cell_id。
// cell_id 是 64 位整数：JSON 里可能是数字（float64 会丢精度，
// 6975711477277655048 这类值必须用 cell_id_str）或字符串；优先
// cell_id_str，缺失时按 %.0f 格式化数字。找不到 506 格或 cell_id
// 为空时返回 ""，不报错（调用方按失败处理）。
func ParsePlanGuessCellID(raw []byte) (string, error) {
	var env struct {
		Code int    `json:"code"`
		Data any    `json:"data"`
		Msg  string `json:"message"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return "", err
	}
	if env.Code != 0 {
		return "", fmt.Errorf("plan guess cell: code %d", env.Code)
	}
	slot := findShowTypeCell(env.Data, 506)
	if slot == nil {
		return "", nil
	}
	if s, ok := slot["cell_id_str"].(string); ok && s != "" {
		return s, nil
	}
	if f, ok := slot["cell_id"].(float64); ok && f != 0 {
		return strconv.FormatFloat(f, 'f', 0, 64), nil
	}
	if s, ok := slot["cell_id"].(string); ok {
		return s, nil
	}
	return "", nil
}

// asFloat 把 JSON 里的数字（UseNumber 解出的 json.Number、普通
// float64、数字字符串）统一成 float64；非数字返回 ok=false。
func asFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	case float64:
		return t, true
	case string:
		f, err := strconv.ParseFloat(t, 64)
		return f, err == nil
	}
	return 0, false
}

// anyID 把 JSON 里的 id（字符串、json.Number、float64）统一成字符串；
// 64 位 id 必须走字符串/json.Number，float64 会丢精度（19 位 post_id
// 如 7716695187505840664 用 float64 转出来是错的）。
func anyID(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case json.Number:
		return t.String()
	case float64:
		return strconv.FormatFloat(t, 'f', 0, 64)
	}
	return ""
}

// GuessMixed 是 plan 506 格按 cell_data 原序的混排结果：507 短剧与
// 557 图文帖按服务端下发顺序交错（探针 probe-guess-posts.txt：废土
// 首屏 6 部剧 + 3 篇帖子，[帖，剧，剧，剧，帖，剧，剧，剧，帖]）。
type GuessMixed struct {
	// CellID 是 506 格的 cell_id（优先 cell_id_str，64 位防丢精度）。
	CellID string
	// SessionID 是 plan 顶层 session_id；官方续拉首轮就带上它
	// （zr3.f0.K 取 GetBookMallHomePageResponse.sessionId）。
	SessionID string
	// NextOffset 是 plan 顶层 next_offset（实测恒为 0，不作续拉
	// 起点：offset=0 只会回 plan 同批，某些锚点还会 has_more=false
	// 误判池尽）。
	NextOffset int64
	// CellNextOffset 是 506 格自身的 next_offset，首轮 cell/change
	// 的 offset 取它（官方 zr3.f0.K 的 t()=true 分支取最后一格
	// nextOffset）。2026-12-10 探针：《战神归来：猎王的养家路》
	// plan 格 has_more=false、next_offset=6，offset=6 续拉
	// has_more=true 且一路到 118 部；废土/灵葫同法 126/263 部。
	CellNextOffset int64
	// HasMore 是 506 格自身的 has_more。注意它只表示同题材池，
	// with_other_genre 扩池后格内 has_more=false 仍可能有续拉
	// 内容（见 CellNextOffset），不能单独作停拉门控。
	HasMore bool
	// Dramas 是 plan 里的 507，按原序。
	Dramas []model.GuessDrama
	// Posts 是 plan 里的 557 图文帖，按原序；只拉一次（首屏）。
	Posts []model.GuessPost
	// Order 是首轮混排顺序："d:<series_id>" 短剧、"p:<post_id>" 图文帖。
	Order []string
}

// ParsePlanGuessMixed 解析 plan 接口（from=detail_page_more_related）
// 响应里的 show_type=506「猜你喜欢」格：按 cell_data 原序返回 507
// 短剧与 557 图文帖的混排。557 的 post_data 与 504 帖子同形
// （content 是 materials + skeleton 的 JSON 字符串），复用
// parseCellChangePost；成员剧仍是 series_card_id，调用方批量换详情。
// 506 格找不到时返回空结果而非错误。
func ParsePlanGuessMixed(raw []byte) (GuessMixed, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var env struct {
		Code       int    `json:"code"`
		Data       any    `json:"data"`
		Msg        string `json:"message"`
		SessionID  string `json:"session_id"`
		NextOffset int64  `json:"next_offset"`
	}
	if err := dec.Decode(&env); err != nil {
		return GuessMixed{}, err
	}
	if env.Code != 0 {
		return GuessMixed{}, fmt.Errorf("plan guess mixed: code %d", env.Code)
	}
	var find func(v any) map[string]any
	find = func(v any) map[string]any {
		switch t := v.(type) {
		case map[string]any:
			if f, ok := asFloat(t["show_type"]); ok && f == 506 {
				return t
			}
			for _, child := range t {
				if found := find(child); found != nil {
					return found
				}
			}
		case []any:
			for _, child := range t {
				if found := find(child); found != nil {
					return found
				}
			}
		}
		return nil
	}
	slot := find(env.Data)
	if slot == nil {
		return GuessMixed{SessionID: env.SessionID, NextOffset: env.NextOffset}, nil
	}
	out := GuessMixed{SessionID: env.SessionID, NextOffset: env.NextOffset, HasMore: slot["has_more"] == true}
	if f, ok := asFloat(slot["next_offset"]); ok {
		out.CellNextOffset = int64(f)
	}
	if s, ok := slot["cell_id_str"].(string); ok && s != "" {
		out.CellID = s
	} else {
		out.CellID = anyID(slot["cell_id"])
	}
	subs, _ := slot["cell_data"].([]any)
	seenDrama := map[string]bool{}
	seenPost := map[string]bool{}
	for _, s := range subs {
		sm, ok := s.(map[string]any)
		if !ok {
			continue
		}
		st, ok := asFloat(sm["show_type"])
		if !ok {
			continue
		}
		switch int(st) {
		case 507:
			items, _ := sm["video_data"].([]any)
			for _, it := range items {
				m, ok := it.(map[string]any)
				if !ok {
					continue
				}
				w := guessDramaFromMap(m)
				if w.SeriesID == "" || seenDrama[w.SeriesID] {
					continue
				}
				seenDrama[w.SeriesID] = true
				out.Dramas = append(out.Dramas, w)
				out.Order = append(out.Order, "d:"+w.SeriesID)
			}
		case 557:
			posts, _ := sm["post_data"].([]any)
			for _, pp := range posts {
				pm, ok := pp.(map[string]any)
				if !ok {
					continue
				}
				post, ok := parsePlanPost(pm)
				if !ok || post.PostID == "" || seenPost[post.PostID] {
					continue
				}
				seenPost[post.PostID] = true
				out.Posts = append(out.Posts, post)
				out.Order = append(out.Order, "p:"+post.PostID)
			}
		}
	}
	return out, nil
}

// parsePlanPost 把 plan 506 格里一个 557 子 cell 的 post_data 条目
// 映射成 GuessPost：只收 post_type=22 图文帖。content 与 504 帖子
// 同形（materials + skeleton HTML），复用 parseCellChangePost（标题、
// 正文段落、配图、series_card_id 成员剧）；标题与封面以 post_data
// 的直出字段为准（title、cover_url）。content 坏掉时也不丢卡：
// 标题+封面照常出，正文与成员为空（详情页只剩标题）。
func parsePlanPost(pm map[string]any) (model.GuessPost, bool) {
	if f, ok := asFloat(pm["post_type"]); !ok || int(f) != 22 {
		return model.GuessPost{}, false
	}
	postID := anyID(pm["post_id"])
	content, _ := pm["content"].(string)
	post, _ := parseCellChangePost(postID, content)
	if post.PostID == "" {
		post.PostID = postID
	}
	if t, _ := pm["title"].(string); t != "" {
		post.Title = t
	}
	if u, _ := pm["cover_url"].(string); u != "" {
		post.Cover = u
	}
	if post.Title == "" {
		return model.GuessPost{}, false
	}
	return post, true
}

// ParseCellChangeDramas 解析 cell/change（v74532，猜你喜欢）的
// 响应：data.cell_view.cell_data[] 里 show_type=507 的 video_data，
// 逐条按 guessDramaFromMap 映射（与 plan 里的 507 同形），按
// series_id 去重（留第一条）、跳过空 id。557 图文帖只在 plan
// 首屏取一次，续拉回的帖子在这里忽略。
func ParseCellChangeDramas(raw []byte) ([]model.GuessDrama, error) {
	page, err := ParseCellChangeGuessPage(raw)
	return page.Dramas, err
}

// ParseCellChangeGuess 同 ParseCellChangeDramas，另返回响应
// data.session_id。
func ParseCellChangeGuess(raw []byte) ([]model.GuessDrama, string, error) {
	page, err := ParseCellChangeGuessPage(raw)
	return page.Dramas, page.SessionID, err
}

// CellChangeGuessPage 是猜你喜欢一轮 cell/change 的结果：507 短剧
// 加官方分页线程（zr3.f0.E/F：hasMore/nextOffset/sessionId 每轮
// 写回，下一轮 offset/session_id 照带；has_more=false 即停，不
// 换新 session、不重走 plan）。
type CellChangeGuessPage struct {
	Dramas     []model.GuessDrama
	SessionID  string
	NextOffset int64
	HasMore    bool
}

// ParseCellChangeGuessPage 解析一轮 cell/change 并带出分页线程。
// 旧流（offset=0+filter_ids）下 has_more/next_offset 不可信；官方
// 线程（extra_params show_double_col+with_other_genre、offset/
// session 线程、无 filter_ids）下实测可靠：废土 next_offset
// 0→6→…→60 后 has_more=false，灵葫 20 轮 offset 到 120 仍
// has_more=true（probe-guess-official.txt）。
func ParseCellChangeGuessPage(raw []byte) (CellChangeGuessPage, error) {
	var env struct {
		Code int `json:"code"`
		Data struct {
			SessionID  string `json:"session_id"`
			NextOffset int64  `json:"next_offset"`
			HasMore    bool   `json:"has_more"`
			View       struct {
				CellData []struct {
					ShowType  int              `json:"show_type"`
					VideoData []map[string]any `json:"video_data"`
				} `json:"cell_data"`
			} `json:"cell_view"`
		} `json:"data"`
		Msg string `json:"message"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return CellChangeGuessPage{}, err
	}
	if env.Code != 0 {
		return CellChangeGuessPage{}, fmt.Errorf("cell change dramas: code %d", env.Code)
	}
	seen := map[string]bool{}
	page := CellChangeGuessPage{
		SessionID:  env.Data.SessionID,
		NextOffset: env.Data.NextOffset,
		HasMore:    env.Data.HasMore,
	}
	for _, cd := range env.Data.View.CellData {
		if cd.ShowType != 507 {
			continue
		}
		for _, m := range cd.VideoData {
			w := guessDramaFromMap(m)
			if w.SeriesID == "" || seen[w.SeriesID] {
				continue
			}
			seen[w.SeriesID] = true
			page.Dramas = append(page.Dramas, w)
		}
	}
	return page, nil
}

// guessDramaFromMap 把一个 507 video_data 条目映射成 GuessDrama。
// score 可能是字符串也可能是数字；category_schema 是 JSON 字符串，
// 里面是标签数组（字段名不定：tags/category/labels 任一），
// 解析失败时按「/」切分原串。
func guessDramaFromMap(m map[string]any) model.GuessDrama {
	str := func(k string) string {
		s, _ := m[k].(string)
		return s
	}
	num := func(k string) int {
		f, _ := m[k].(float64)
		return int(f)
	}
	score := ""
	switch v := m["score"].(type) {
	case string:
		score = v
	case float64:
		score = strconv.FormatFloat(v, 'f', 1, 64)
	}
	w := model.GuessDrama{
		SeriesID:     str("series_id"),
		Title:        str("title"),
		Cover:        str("cover"),
		RecText:      str("rec_text"),
		Score:        score,
		EpisodeCount: num("episode_cnt"),
		ContentType:  num("content_type"),
		Vertical:     m["vertical"] == true,
	}
	w.Tags = parseCategorySchema(str("category_schema"))
	w.Upcoming = w.EpisodeCount == 0 || w.ContentType == 1007
	return w
}

// parseCategorySchema 拆 category_schema：先当 JSON 解（对象里的
// 任一字符串数组，或顶层数组），解不出就按「/」切分原串。
func parseCategorySchema(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var v any
	if err := json.Unmarshal([]byte(s), &v); err == nil {
		switch t := v.(type) {
		case []any:
			return stringsOf(t)
		case map[string]any:
			for _, key := range []string{"tags", "category", "labels", "category_schema"} {
				if arr, ok := t[key].([]any); ok {
					return stringsOf(arr)
				}
			}
		}
	}
	parts := strings.Split(s, "/")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func stringsOf(arr []any) []string {
	out := make([]string, 0, len(arr))
	for _, v := range arr {
		switch t := v.(type) {
		case string:
			if t != "" {
				out = append(out, t)
			}
		case map[string]any:
			// category_schema 的条目是对象：{"category_id":5967,"name":"玄幻",...}，取 name。
			for _, key := range []string{"name", "category", "label"} {
				if s, ok := t[key].(string); ok && s != "" {
					out = append(out, s)
					break
				}
			}
		}
	}
	return out
}

// decodeCellChangeIDs 从 557 的 cell_url 里解出 cell/change 所需的
// cell_id 与 plan_id：链接是三层 URL 编码的 Lynx 地址（dragon8662://
// lynxview?...&url=sslocal://lynxview?...&surl=https://...template.js?
// ...&plan_id=...&cell_id=...），先反复解码再按参数名取。
func decodeCellChangeIDs(cellURL string) (cellID, planID string) {
	dec := cellURL
	for i := 0; i < 5; i++ {
		u, err := url.QueryUnescape(dec)
		if err != nil || u == dec {
			break
		}
		dec = u
	}
	if m := cellChangeIDRe.FindStringSubmatch(dec); m != nil {
		cellID = m[1]
	}
	if m := cellChangePlanRe.FindStringSubmatch(dec); m != nil {
		planID = m[1]
	}
	return cellID, planID
}

var cellChangeIDRe = regexp.MustCompile(`cell_id=(\d+)`)
var cellChangePlanRe = regexp.MustCompile(`plan_id=(\d+)`)

// skeletonTokenRe 按顺序切 skeleton 的 HTML 片段：h1 标题、p 正文、
// 自闭合的素材占位符（<cc_material_N ... />，如 img-list）、
// 成对的素材占位符（<cc_material_N ...>...</cc_material_N>，如
// tag_topic_mention）。自闭合分支必须在成对分支之前：否则
// <cc_material_0 ... /> 会一路贪到后面第一个成对素材的闭合标签，
// 把中间的 h1/p 全吞掉。
var skeletonTokenRe = regexp.MustCompile(`(?s)<h1>(.*?)</h1>|<p>(.*?)</p>|<cc_material_(\d+)[^>]*?data-type="([^"]+)"[^>]*/>|<cc_material_(\d+)[^>]*?data-type="([^"]+)"[^>]*>(.*?)</cc_material_\d+>`)

// skeletonTopicRe 切 p 正文里的 #话题 素材（成对占位符，内文即话题）。
var skeletonTopicRe = regexp.MustCompile(`(?s)<cc_material_\d+[^>]*?data-type="tag_topic_mention"[^>]*>(.*?)</cc_material_\d+>`)

// htmlTagRe 剥正文里的其余 HTML 标签（<br/> 之类）。
var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

// ParseCellChangePosts 解析 cell/change（v74532，557 展开）的响应：
// data.cell_view.cell_data[] 里 type=504 且带 post_data 的是帖子
// （PUGC视频格没有 post_data，直接跳过）；每篇 post 的 content 是
// 二次 JSON，只含 materials 与 skeleton 两个键。skeleton 是骨架
// HTML：h1 是标题，p 是正文（#话题 是其中的成对素材占位符），
// cc_material_N 是素材占位符（img-list 配图、series_card_id 成员剧、
// tag_topic_mention 话题）。返回按 cell_data 原序的帖子；成员剧此时
// 只有 series_card_id，标题/集数/封面由调用方批量换详情补。
func ParseCellChangePosts(raw []byte) ([]model.GuessPost, error) {
	var env struct {
		Code int `json:"code"`
		Data struct {
			View struct {
				CellData []struct {
					ShowType int `json:"show_type"`
					PostData []struct {
						PostID  string `json:"post_id"`
						Content string `json:"content"`
					} `json:"post_data"`
				} `json:"cell_data"`
			} `json:"cell_view"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Code != 0 {
		return nil, fmt.Errorf("cell change posts: code %d", env.Code)
	}
	var out []model.GuessPost
	// 同一篇帖子可能出现在同一页的两个 cell 里：按 post_id 去重（只留
	// 第一次出现的；空 post_id 的不参与去重判定，免得误杀）。
	seenPost := map[string]bool{}
	for _, cd := range env.Data.View.CellData {
		if cd.ShowType != 504 || len(cd.PostData) == 0 {
			continue
		}
		for _, pd := range cd.PostData {
			post, err := parseCellChangePost(pd.PostID, pd.Content)
			if err != nil || post.Title == "" {
				continue
			}
			if post.PostID != "" {
				if seenPost[post.PostID] {
					continue
				}
				seenPost[post.PostID] = true
			}
			out = append(out, post)
		}
	}
	return out, nil
}

// parseCellChangePost 解析一篇 504 帖子的 content 二次 JSON。
func parseCellChangePost(postID, content string) (model.GuessPost, error) {
	var c struct {
		Materials []struct {
			Type string         `json:"type"`
			Data map[string]any `json:"data"`
		} `json:"materials"`
		Skeleton struct {
			Data string `json:"data"`
		} `json:"skeleton"`
	}
	if err := json.Unmarshal([]byte(content), &c); err != nil {
		return model.GuessPost{}, err
	}
	post := model.GuessPost{PostID: postID}
	mats := c.Materials
	// imgList 展开 img-list 素材的全部配图：一篇帖子恰好一个
	// img-list，图片列表在 data.datas[]（实测 1–12 张），每项的
	// web_url 是签名的 .heic、web_uri 是未签名 TOS 对象键（兜底）、
	// width/height 是原图尺寸。素材顶层 web_url/width/height 恒空/0，
	// 只在 datas 缺失时兜底成单图。旧实现只取 datas[0] 且读顶层
	// 尺寸，第 2–N 张图与全部尺寸都被丢掉（2026-12-08 探针
	// probe-post-images.txt：用户截图帖实际 12 张）。
	imgList := func(idx int) []model.GuessImage {
		if idx < 0 || idx >= len(mats) {
			return nil
		}
		d := mats[idx].Data
		var out []model.GuessImage
		if datas, ok := d["datas"].([]any); ok {
			for _, item := range datas {
				dm, ok := item.(map[string]any)
				if !ok {
					continue
				}
				u, _ := dm["web_url"].(string)
				if u == "" {
					continue
				}
				fb, _ := dm["web_uri"].(string)
				if fb == u {
					fb = ""
				}
				w, _ := dm["width"].(float64)
				h, _ := dm["height"].(float64)
				out = append(out, model.GuessImage{URL: u, FallbackURL: fb, Width: int(w), Height: int(h)})
			}
		}
		if len(out) == 0 {
			if u, _ := d["web_url"].(string); u != "" {
				w, _ := d["width"].(float64)
				h, _ := d["height"].(float64)
				out = append(out, model.GuessImage{URL: u, Width: int(w), Height: int(h)})
			}
		}
		return out
	}
	for _, m := range skeletonTokenRe.FindAllStringSubmatch(c.Skeleton.Data, -1) {
		switch {
		case m[1] != "":
			// h1：帖子标题。
			if post.Title == "" {
				post.Title = strings.TrimSpace(html.UnescapeString(stripTags(m[1])))
			}
		case m[2] != "":
			// p：正文段，话题素材切成橙色片段。
			if seg := textSegment(m[2]); len(seg.Parts) > 0 {
				post.Segments = append(post.Segments, seg)
			}
		case m[3] != "":
			// 自闭合素材占位符。
			idx, _ := strconv.Atoi(m[3])
			switch m[4] {
			case "img-list":
				for _, img := range imgList(idx) {
					post.Images = append(post.Images, img)
					post.Segments = append(post.Segments, model.GuessSegment{
						Kind: "image", URL: img.URL, FallbackURL: img.FallbackURL,
						Width: img.Width, Height: img.Height,
					})
				}
			case "series_card_id":
				if idx >= 0 && idx < len(mats) {
					if id, _ := mats[idx].Data["series_card_id"].(string); id != "" {
						post.Members = append(post.Members, model.GuessMember{SeriesID: id})
					}
				}
			}
		case m[5] != "":
			// 成对素材占位符。
			idx, _ := strconv.Atoi(m[5])
			switch m[6] {
			case "tag_topic_mention":
				// 正文外的独立话题：当一段纯话题文字。
				if t := strings.TrimSpace(html.UnescapeString(stripTags(m[7]))); t != "" {
					post.Segments = append(post.Segments, model.GuessSegment{
						Kind:  "text",
						Parts: []model.GuessTextPart{{Text: t, Topic: true}},
					})
				}
			case "series_card_id":
				if idx >= 0 && idx < len(mats) {
					if id, _ := mats[idx].Data["series_card_id"].(string); id != "" {
						post.Members = append(post.Members, model.GuessMember{SeriesID: id})
					}
				}
			}
		}
	}
	// 成员去重（同一部剧在帖子里只列一次），保持原序。
	seen := map[string]bool{}
	kept := post.Members[:0]
	for _, m := range post.Members {
		if m.SeriesID == "" || seen[m.SeriesID] {
			continue
		}
		seen[m.SeriesID] = true
		kept = append(kept, m)
	}
	post.Members = kept
	// 卡片封面是帖子的第一张配图（img-list datas[0]）。
	if len(post.Images) > 0 {
		post.Cover = post.Images[0].URL
		post.FallbackCover = post.Images[0].FallbackURL
	}
	return post, nil
}

// textSegment 把一段 p 正文切成文字片段：#话题 素材（成对占位符）
// 单独成段、标 Topic，其余文字去标签后成普通段。空白片段丢弃。
func textSegment(p string) model.GuessSegment {
	seg := model.GuessSegment{Kind: "text"}
	pos := 0
	for _, m := range skeletonTopicRe.FindAllStringSubmatchIndex(p, -1) {
		if head := strings.TrimSpace(html.UnescapeString(stripTags(p[pos:m[0]]))); head != "" {
			seg.Parts = append(seg.Parts, model.GuessTextPart{Text: head})
		}
		if t := strings.TrimSpace(html.UnescapeString(stripTags(p[m[2]:m[3]]))); t != "" {
			seg.Parts = append(seg.Parts, model.GuessTextPart{Text: t, Topic: true})
		}
		pos = m[1]
	}
	if tail := strings.TrimSpace(html.UnescapeString(stripTags(p[pos:]))); tail != "" {
		seg.Parts = append(seg.Parts, model.GuessTextPart{Text: tail})
	}
	return seg
}

func stripTags(s string) string {
	return htmlTagRe.ReplaceAllString(s, "")
}
