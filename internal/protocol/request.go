package protocol

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// CommonQuery is the anonymous device query shared by catalog reads.
func CommonQuery(deviceID, installID string, ticketMillis int64) url.Values {
	return url.Values{
		"device_id":       {deviceID},
		"iid":             {installID},
		"aid":             {AID},
		"app_name":        {AppName},
		"version_code":    {VersionCode},
		"version_name":    {VersionName},
		"channel":         {model.DefaultDevice.Channel},
		"device_platform": {DevicePlatform},
		"_rticket":        {strconv.FormatInt(ticketMillis, 10)},
	}
}

// DiscoverQuery is the bookmall tab request.
// Fields follow the anonymous discovery call: bottom tab 7 (short drama) and tab_type -1.
func DiscoverQuery(deviceID, installID string, ticketMillis int64) url.Values {
	q := CommonQuery(deviceID, installID, ticketMillis)
	// bottom_tab_type 7 is BottomTabBarItemType.VideoSeriesFeedTab, which
	// StaggeredFeedTab.fi returns for the series mall. client_req_type 3 is
	// ClientReqType.Open. offset 0 is the first page copied from request args.
	q.Set("bottom_tab_type_list", "7,0,1,2,3,4")
	q.Set("tab_type", "-1")
	q.Set("bottom_tab_type", "7")
	q.Set("offset", "0")
	q.Set("client_req_type", "3")
	return q
}

// SearchQuery is the anonymous first-page short-play search.
// user_is_login=0. Account headers are not part of this query.
func SearchQuery(keyword, deviceID, installID string, ticketMillis int64, count int) url.Values {
	if count <= 0 {
		count = 20
	}
	q := CommonQuery(deviceID, installID, ticketMillis)
	q.Set("query", keyword)
	q.Set("offset", "0")
	q.Set("count", strconv.Itoa(count))
	q.Set("tab_type", SearchTabShortPlay)
	q.Set("search_source", SearchSourceHome)
	q.Set("tab_name", SearchTabName)
	q.Set("bookstore_tab", "16")
	q.Set("bookshelf_search_plan", "4")
	q.Set("user_is_login", "0")
	return q
}

// SearchHeaders are the anonymous headers that do not depend on the signature.
// The signed search request adds the portable signature headers separately.
func SearchHeaders(ticketMillis int64, randomInt int32) map[string]string {
	return map[string]string{
		"Accept":                    "application/json; charset=utf-8",
		"x-reading-request":         ReadingRequestID(ticketMillis, randomInt),
		"X-Xs-From-Web":             "0",
		"x-vc-bdturing-sdk-version": "4.0.3.cn",
	}
}

// ReadingRequestID reproduces the client pattern millis + "-" + abs(randomInt).
func ReadingRequestID(unixMillis int64, randomInt int32) string {
	n := int64(randomInt)
	if randomInt < 0 {
		n = -n
	}
	return strconv.FormatInt(unixMillis, 10) + "-" + strconv.FormatInt(n, 10)
}

// SignedDiscoverPairs is the ordered bookmall query for the 推荐 open.
// Business fields match DiscoverQuery. ts and _rticket are appended by the signer.
func SignedDiscoverPairs(id SearchIdentity) [][2]string {
	return SignedDiscoverPairsFor(id, "-1")
}

// SignedDiscoverPairsFor is SignedDiscoverPairs with the bookmall tab_type.
// An empty tab type keeps the 推荐 open, BookstoreTabType.unknown_tab_type (-1).
// bottom_tab_type stays VideoSeriesFeedTab (7).
func SignedDiscoverPairsFor(id SearchIdentity, tabType string) [][2]string {
	return SignedDiscoverPairsIn(id, tabType, "7")
}

// SignedDiscoverPairsIn is SignedDiscoverPairsFor with an explicit bottom_tab_type.
// An empty bottom stays on the short-drama mall (7). The field is already on
// BookstoreTabRequest; only its value changes between mall and home channels.
func SignedDiscoverPairsIn(id SearchIdentity, tabType, bottom string) [][2]string {
	if tabType == "" {
		tabType = "-1"
	}
	if bottom == "" {
		bottom = "7"
	}
	return append(DeviceQueryPairs(id),
		[2]string{"tab_type", tabType},
		[2]string{"offset", "0"},
		[2]string{"client_req_type", "3"},
		[2]string{"bottom_tab_type", bottom},
		[2]string{"bottom_tab_type_list", "7,0,1,2,3,4"},
	)
}

// FeedContinuation is the unlimited 猜你喜欢 page carried by a bookmall tab response.
// SessionID is a feed cursor from that response. It is not an account credential.
type FeedContinuation struct {
	CellID         string
	SessionID      string
	ClientTemplate string
	ShowType       string
	TabType        string
	// Offset is the cell/change offset. The first unlimited page uses 0.
	// A later page uses next_offset from the previous cell/change response.
	Offset string
}

// SignedCellChangePairs is the ordered GET for /reading/bookapi/bookmall/cell/change/v.
// The business field order is the one a live unlimited page accepted.
// ts and _rticket are appended by the signer.
func SignedCellChangePairs(id SearchIdentity, next FeedContinuation) [][2]string {
	offset := next.Offset
	if offset == "" {
		offset = "0"
	}
	pairs := append(DeviceQueryPairs(id),
		[2]string{"cell_id", next.CellID},
		[2]string{"offset", offset},
		[2]string{"limit", "20"},
		[2]string{"change_type", "0"},
		[2]string{"tab_type", next.TabType},
		[2]string{"show_type", next.ShowType},
		[2]string{"client_req_type", "2"},
		[2]string{"session_id", next.SessionID},
	)
	if next.ClientTemplate != "" {
		pairs = append(pairs, [2]string{"client_template", next.ClientTemplate})
	}
	return pairs
}

// SearchIdentity is the local anonymous installation used to build a signed search query.
type SearchIdentity struct {
	DeviceID  string
	InstallID string
	CDID      string
	OpenUDID  string
	// KlinkEgdi is the registration-issued klink_egdi carried in
	// the common params query; empty omits the pair (identities
	// registered before it was captured).
	KlinkEgdi string
	// Device is the phone the profile registered as; zero fields fall back
	// to model.DefaultDevice.
	Device model.Device
}

// DeviceQueryPairs is the ordered anonymous device query. Order is part of the signature.
func DeviceQueryPairs(id SearchIdentity) [][2]string {
	return deviceQueryPairs(id, VersionCode, VersionName)
}

// NovelCommentQueryPairs is DeviceQueryPairs presenting the
// TomatoNovel aid (NovelAID) instead of the Hongguo aid: the
// novel-community comment reads mask every reviewer's name/avatar
// under aid=8662 and return the real profile under aid=1967
// (same items, see NovelAID). Pair order is unchanged; only the
// aid value differs, and the signature covers it as usual.
func NovelCommentQueryPairs(id SearchIdentity) [][2]string {
	pairs := DeviceQueryPairs(id)
	for i := range pairs {
		if pairs[i][0] == "aid" {
			pairs[i][1] = NovelAID
		}
	}
	return pairs
}

// deviceQueryPairs is DeviceQueryPairs with an explicit version profile.
// A few channels present the client generation that introduced them
// rather than the app's current version (see app.go).
func deviceQueryPairs(id SearchIdentity, versionCode, versionName string) [][2]string {
	d := id.Device.OrDefault()
	kind, pad := "phone", "0"
	if d.Pad {
		kind, pad = "pad", "1"
	}
	pairs := [][2]string{
		{"iid", id.InstallID},
		{"device_id", id.DeviceID},
		{"ac", "wifi"},
		{"channel", d.Channel},
		{"aid", AID},
		{"app_name", AppName},
		{"cdid", id.CDID},
	}
	if id.KlinkEgdi != "" {
		pairs = append(pairs, [2]string{"klink_egdi", id.KlinkEgdi})
	}
	return append(pairs, [][2]string{
		{"version_code", versionCode},
		{"version_name", versionName},
		{"device_platform", DevicePlatform},
		{"os", "android"},
		{"ssmix", "a"},
		{"device_type", d.Model},
		{"device_brand", d.Brand},
		{"language", "zh"},
		{"os_api", strconv.Itoa(d.OSAPI)},
		{"os_version", d.OSVersion},
		{"manifest_version_code", versionCode},
		{"resolution", d.Resolution},
		{"dpi", strconv.Itoa(d.DPI)},
		{"update_version_code", versionCode},
		{"host_abi", "arm64-v8a"},
		{"dragon_device_type", kind},
		{"pv_player", versionCode},
		{"compliance_status", "0"},
		{"need_personal_recommend", "1"},
		{"player_so_load", "1"},
		{"is_android_pad_screen", pad},
		{"openudid", id.OpenUDID},
	}...)
}

// SignedVideoTabPairs is the ordered video_tab model query: the common
// device pairs plus the episode id and the all-definitions flag. Without
// need_all_video_definition the tab channel returns only a single 720p
// stream (observed 2026-11-06); with it, every tier comes back.
func SignedVideoTabPairs(id SearchIdentity, videoID string) [][2]string {
	pairs := DeviceQueryPairs(id)
	pairs = append(pairs,
		[2]string{"video_id", videoID},
		[2]string{"device_level", "1"},
		[2]string{"need_all_video_definition", "true"},
	)
	return pairs
}

// SignedVideoTabMultiPairs is the ordered video_tab multi model query.
// The business fields are the shipped client's GetVideoModelRequest
// (shared by the singular and multi tab reads): video_id_type 0 is the
// episode id type, device_level 1, video_platform 1024. The channel
// presents the TabVersion profile.
// playbackDevicePairs is the device pair set the current client
// generation puts on playback requests: the device fields in device
// order, then device_id / iid / cdid, and no openudid.
func playbackDevicePairs(id SearchIdentity, versionCode, versionName string) [][2]string {
	d := id.Device.OrDefault()
	kind, pad := "phone", "0"
	if d.Pad {
		kind, pad = "pad", "1"
	}
	pairs := [][2]string{
		{"ac", "wifi"},
		{"channel", d.Channel},
		{"aid", AID},
		{"app_name", AppName},
		{"version_code", versionCode},
		{"version_name", versionName},
		{"device_platform", DevicePlatform},
		{"os", "android"},
		{"ssmix", "a"},
		{"device_type", d.Model},
		{"device_brand", d.Brand},
		{"language", "zh"},
		{"os_api", strconv.Itoa(d.OSAPI)},
		{"os_version", d.OSVersion},
		{"manifest_version_code", versionCode},
		{"resolution", d.Resolution},
		{"dpi", strconv.Itoa(d.DPI)},
		{"update_version_code", versionCode},
		{"host_abi", "arm64-v8a"},
		{"dragon_device_type", kind},
		{"pv_player", versionCode},
		{"compliance_status", "0"},
		{"need_personal_recommend", "1"},
		{"player_so_load", "1"},
		{"is_android_pad_screen", pad},
		{"device_id", id.DeviceID},
		{"iid", id.InstallID},
		{"cdid", id.CDID},
	}
	if id.KlinkEgdi != "" {
		pairs = append(pairs, [2]string{"klink_egdi", id.KlinkEgdi})
	}
	return pairs
}

func SignedVideoTabMultiPairs(id SearchIdentity, videoID string) [][2]string {
	pairs := playbackDevicePairs(id, TabVersionCode, TabVersionName)
	pairs = append(pairs,
		[2]string{"video_id", videoID},
		[2]string{"video_id_type", "0"},
		[2]string{"device_level", "1"},
		[2]string{"need_all_video_definition", "1"},
		[2]string{"need_mp4_align", "0"},
		[2]string{"use_os_player", "0"},
		[2]string{"video_platform", "1024"},
		[2]string{"source", "0"},
		[2]string{"from_video_id", ""},
	)
	return pairs
}

// PlaybackMultiPairs is the ordered player multi model query, under the
// PlaybackVersion profile.
func PlaybackMultiPairs(id SearchIdentity) [][2]string {
	return playbackDevicePairs(id, PlaybackVersionCode, PlaybackVersionName)
}

// SignedAudioPlayInfoPairs is the ordered audiobook playinfo query.
// item_ids carries ONE chapter id: multi-chapter calls come back with
// mislabeled item ids (observed 2026-11-06), so callers go per chapter.
func SignedAudioPlayInfoPairs(id SearchIdentity, bookID, itemID string, toneID int) [][2]string {
	pairs := DeviceQueryPairs(id)
	pairs = append(pairs,
		[2]string{"book_id", bookID},
		[2]string{"item_ids", itemID},
		[2]string{"tone_id", strconv.Itoa(toneID)},
		[2]string{"req_type", "0"},
	)
	return pairs
}

// SignedReaderFullPairs is the ordered novel chapter content query.
func SignedReaderFullPairs(id SearchIdentity, bookID, itemID string) [][2]string {
	pairs := DeviceQueryPairs(id)
	pairs = append(pairs,
		[2]string{"book_id", bookID},
		[2]string{"item_id", itemID},
		[2]string{"req_type", "0"},
	)
	return pairs
}

// SignedToneInfoPairs is the ordered audiobook tone-info query.
func SignedToneInfoPairs(id SearchIdentity, bookID string) [][2]string {
	pairs := DeviceQueryPairs(id)
	pairs = append(pairs, [2]string{"book_id", bookID})
	return pairs
}

// SignedSearchPairs is the ordered search query. Order is part of the signature.
// Business fields match SearchQuery. The extra device fields are the portable
// fingerprint a live anonymous search accepts. ts and _rticket are appended later.
func SignedSearchPairs(id SearchIdentity, keyword string, count int) [][2]string {
	return SignedSearchPairsFor(id, keyword, count, 0, SearchTabShortPlay)
}

// SignedSearchPairsFor is the ordered search query for one tab and offset.
// tab is a SearchTabType value. An empty tab keeps ShortPlay (11).
func SignedSearchPairsFor(id SearchIdentity, keyword string, count, offset int, tab string) [][2]string {
	if count <= 0 {
		count = 20
	}
	if offset < 0 {
		offset = 0
	}
	if tab == "" {
		tab = SearchTabShortPlay
	}
	return append(DeviceQueryPairs(id),
		[2]string{"query", keyword},
		[2]string{"tab_type", tab},
		[2]string{"count", strconv.Itoa(count)},
		[2]string{"offset", strconv.Itoa(offset)},
		[2]string{"use_correct", "true"},
		[2]string{"bookshelf_search_plan", "4"},
		[2]string{"search_source", SearchSourceHome},
		[2]string{"tab_name", SearchTabName},
		[2]string{"bookstore_tab", "16"},
		[2]string{"user_is_login", "0"},
	)
}

// SignedCuePairs is the ordered search-cue query (hot words).
func SignedCuePairs(id SearchIdentity, cueType, limit int) [][2]string {
	return append(DeviceQueryPairs(id),
		[2]string{"cue_type", strconv.Itoa(cueType)},
		[2]string{"limit", strconv.Itoa(limit)},
		[2]string{"search_source", SearchSourceHome},
		[2]string{"tab_name", SearchTabName},
		[2]string{"user_is_login", "0"},
	)
}

// SignedSuggestPairs is the ordered search-suggest query.
func SignedSuggestPairs(id SearchIdentity, keyword string) [][2]string {
	return append(DeviceQueryPairs(id),
		// The 7.4.3.32 client names the prefix q (captured 2026-11-18); the
		// service still reads query as well and answers both the same.
		[2]string{"q", keyword},
		[2]string{"count", "10"},
		[2]string{"search_source", SearchSourceHome},
		[2]string{"user_is_login", "0"},
	)
}

// SignedRankCellPairs is the ordered ranking-cell query.
func SignedRankCellPairs(id SearchIdentity, cellID string, offset, limit int) [][2]string {
	pairs := append(DeviceQueryPairs(id),
		[2]string{"cell_id", cellID},
		[2]string{"show_type", "169"},
		[2]string{"offset", strconv.Itoa(offset)},
		[2]string{"limit", strconv.Itoa(limit)},
		[2]string{"change_type", "1"},
		[2]string{"tab_type", "11"},
		[2]string{"client_req_type", "3"},
		[2]string{"user_is_login", "0"},
	)
	return pairs
}

// SignedShortRankPairs is the ordered query of one short-drama ranking page:
// cell/change on ShortRankCell with the content (selected_items) and list
// (sub_selected_items) of the ranking page. Later pages carry the offset, the
// IDs already shown (the service skips them), and the session; the shipped
// page marks them with unlimited_selector_change_type 2.
// ShortRankActors is the ranking content that lists actors.
const ShortRankActors = "ranklist_celebrity"

func SignedShortRankPairs(id SearchIdentity, content, list string, cur ShortCursor) [][2]string {
	change := "1"
	if cur.Offset > 0 {
		change = "2"
	}
	pairs := append(DeviceQueryPairs(id),
		[2]string{"cell_id", ShortRankCell},
		[2]string{"tab_type", "26"},
		[2]string{"selected_items", content},
	)
	if list != "" {
		pairs = append(pairs, [2]string{"sub_selected_items", list})
	}
	pairs = append(pairs,
		[2]string{"offset", strconv.Itoa(cur.Offset)},
		[2]string{"limit", "0"},
		[2]string{"client_req_type", "2"},
		[2]string{"client_template", "2"},
		[2]string{"unlimited_selector_change_type", change},
	)
	// Seen holds actor ids on the actor ranking, which the captured client
	// pages without filter_ids.
	if len(cur.Seen) > 0 && content != ShortRankActors {
		pairs = append(pairs, [2]string{"filter_ids", strings.Join(cur.Seen, ",")})
	}
	if cur.Session != "" {
		pairs = append(pairs, [2]string{"session_id", cur.Session})
	}
	return append(pairs, [2]string{"user_is_login", "0"})
}

// ShortFilterKeys are the selector rows of the short-drama filter page, in
// the order the shipped client sends them in select_items.
var ShortFilterKeys = []string{"category_dim_epoch", "online_time", "gender", "category_dim_role", "genre", "creation_status", "sort", "category_dim_theme"}

// ShortFilterBody is the JSON body of the short-drama filter page. panel asks
// for the selector rows only (req_type only_panel); otherwise it asks for
// series rows matching selections, keyed by ShortFilterKeys.
func ShortFilterBody(scene string, selections map[string][]string, panel bool, cur ShortCursor) ([]byte, error) {
	if panel {
		return jsonMarshal(map[string]any{"req_scene": scene, "need_selector_panel": false, "req_type": "only_panel"})
	}
	items := make(map[string][]string, len(ShortFilterKeys))
	for _, k := range ShortFilterKeys {
		items[k] = append([]string{}, selections[k]...)
	}
	return jsonMarshal(map[string]any{
		"filter_ids":          strings.Join(cur.Seen, ","),
		"req_scene":           scene,
		"offset":              cur.Offset,
		"limit":               18,
		"need_selector_panel": false,
		"select_items":        items,
		"session_id":          cur.Session,
		"req_type":            "only_content",
	})
}

// RankActivityBody is the activity ranking request.
func RankActivityBody(activityID, rankListID string, offset, count int) ([]byte, error) {
	return jsonMarshal(map[string]any{
		"activity_id":  activityID,
		"rank_list_id": rankListID,
		"offset":       offset,
		"count":        count,
	})
}

// SignedPlanPairs is the ordered "plan" query. The detail page's related-video
// surface reuses this generic feed with from=select_panel_recommend and
// scene=10 (observed in the shipped client).
func SignedPlanPairs(id SearchIdentity, bookID, sessionUUID string) [][2]string {
	return SignedPlanPairsFrom(id, "select_panel_recommend", bookID, sessionUUID)
}

// SignedPlanPairsFrom is SignedPlanPairs with an explicit scene discriminator.
// The shipped client uses "select_panel_recommend" for the related-video tab and
// "series_filter_detail" for the 短剧 filter landing.
func SignedPlanPairsFrom(id SearchIdentity, from, bookID, sessionUUID string) [][2]string {
	pairs := append(DeviceQueryPairs(id),
		[2]string{"book_id", bookID},
		[2]string{"from", from},
		[2]string{"scene", "10"},
		[2]string{"session_uuid", sessionUUID},
		[2]string{"user_is_login", "0"},
	)
	return pairs
}

// PlanFromSeriesSeasons is the plan scene of the detail page's 系列剧 row.
const PlanFromSeriesSeasons = "single_col_same_ip_series"

// SignedSeasonPairs is the plan query of the 系列剧 row. The captured client
// (2026-10-24) also sends the series as filter_ids; the service still lists it.
func SignedSeasonPairs(id SearchIdentity, seriesID, sessionUUID string) [][2]string {
	return append(SignedPlanPairsFrom(id, PlanFromSeriesSeasons, seriesID, sessionUUID),
		[2]string{"filter_ids", seriesID})
}

// SignedHotSearchPairs is the plan query of the search page before a query
// (from=search_input_page, middle page version 4, as captured 2026-10-24).
// The client's history, last-read, and A/B fields are left out.
func SignedHotSearchPairs(id SearchIdentity) [][2]string {
	return append(DeviceQueryPairs(id),
		[2]string{"user_is_login", "0"},
		[2]string{"bookstore_tab", "16"},
		[2]string{"bookstore_tab_type", "16"},
		[2]string{"scene", "10"},
		[2]string{"limit", "0"},
		[2]string{"tab_name", SearchTabName},
		[2]string{"from", "search_input_page"},
		[2]string{"query_history_removed", "false"},
		[2]string{"offset", "0"},
		[2]string{"search_middle_page_version", "4"},
		[2]string{"search_source", SearchSourceHome},
		[2]string{"new_search_middle_page", "true"},
		[2]string{"hot_word_exchange", "false"},
	)
}

// SignedNewReleasePairs is the 上新 calendar query for one day (YYYYMMDD;
// empty is today), as the captured client sends it. Later pages carry the
// offset and session of the previous page.
func SignedNewReleasePairs(id SearchIdentity, date string, cur ShortCursor) [][2]string {
	pairs := append(DeviceQueryPairs(id),
		[2]string{"order_experiment", "descend"},
		[2]string{"offset", strconv.Itoa(cur.Offset)},
	)
	if date != "" {
		pairs = append(pairs, [2]string{"target_date", date})
	}
	return append(pairs,
		[2]string{"active_panel", "5"},
		[2]string{"session_id", cur.Session},
		[2]string{"version", "0"},
		[2]string{"gender_type", "2"},
		[2]string{"tab_type", "5"},
		[2]string{"filter_type", "gender"},
		[2]string{"subscribe_list_opt", "0"},
		[2]string{"tab_style", "2"},
		[2]string{"need_calendar_schema", "true"},
		[2]string{"user_is_login", "0"},
	)
}

// SignedUpcomingPairs is the 预告榜 query: the same subscribe/list endpoint
// as the calendar but tab_type/active_panel 2, which returns the long-range
// announced list (weeks to months out, reserve counts, most with exact
// publish timestamps). It takes no target_date. Verified live 2026-11-24:
// 160+ items over 16 pages, still has_more.
func SignedUpcomingPairs(id SearchIdentity, cur ShortCursor) [][2]string {
	pairs := append(DeviceQueryPairs(id),
		[2]string{"order_experiment", "descend"},
		[2]string{"offset", strconv.Itoa(cur.Offset)},
	)
	return append(pairs,
		[2]string{"active_panel", "2"},
		[2]string{"session_id", cur.Session},
		[2]string{"version", "0"},
		[2]string{"gender_type", "2"},
		[2]string{"tab_type", "2"},
		[2]string{"filter_type", "gender"},
		[2]string{"subscribe_list_opt", "0"},
		[2]string{"tab_style", "2"},
		[2]string{"need_calendar_schema", "true"},
		[2]string{"user_is_login", "0"},
	)
}

// SignedProfilePairs is the person-page query.
func SignedProfilePairs(id SearchIdentity, userID string) [][2]string {
	return append(DeviceQueryPairs(id),
		[2]string{"user_id", userID},
		[2]string{"user_is_login", "0"},
	)
}

// WorksTab is the tab and sub tab of a person's page that list their works.
type WorksTab struct {
	Tab int `json:"t"`
	Sub int `json:"s"`
}

// UserWorksTabsBody asks for a person's page tabs. The page sends it first,
// without a tab_type, and reads which tab holds the works from the answer:
// the layout differs between devices (2026-11: some get 作品 23 › 剧作 22,
// fresh anonymous devices get 剧作 8 › 全部 100, and each answers an empty
// list for the other's numbers).
func UserWorksTabsBody(userID string) ([]byte, error) {
	return jsonMarshal(map[string]any{
		"aid":             8662,
		"comment_source":  1506,
		"extra_param":     map[string]string{"enter_source": "12"},
		"locate_album_id": "",
		"sort":            "time_desc",
		"target_user_id":  userID,
	})
}

// UserWorksBody is one page of a person's works under tab. cursor is the
// service's own cursor string; empty is the first page.
func UserWorksBody(userID, cursor string, tab WorksTab) ([]byte, error) {
	return jsonMarshal(map[string]any{
		"comment_source":    1506,
		"count":             18,
		"cursor":            cursor,
		"extra_param":       map[string]string{"is_video_tab_comment": "1"},
		"locate_post_id":    "",
		"profile_user_type": 0,
		"sort":              "time_desc",
		"sub_tab_type":      tab.Sub,
		"tab_type":          tab.Tab,
		"target_user_id":    userID,
	})
}

// CommentListBody is the commentapi comment/list body: one window of the
// comment_type 20 stream that serves both an episode's danmaku (ordered by
// offset_time) and its comments (the same items re-sorted by digg count).
// book_id must be the episode's real series id; the service rejects "0"
// with code 103001. startOffsetMs is the window's start on the episode
// timeline and durationMs the episode's total duration (the service does
// not strictly validate it; paging stops on an empty window / has_more).
func CommentListBody(episodeID, seriesID string, startOffsetMs, durationMs int64, cursor string) ([]byte, error) {
	aid, err := strconv.Atoi(AID)
	if err != nil {
		return nil, err
	}
	return jsonMarshal(map[string]any{
		"comment_source": 601,
		"server_channel": 1000,
		"group_id":       episodeID,
		"group_type":     30,
		"comment_type":   20,
		"sort":           1,
		"business_param": map[string]any{
			"book_id":                 seriesID,
			"start_offset_time":       startOffsetMs,
			"playlet_item_duration":   durationMs,
			"need_danmaku_guide_type": []int{1, 3, 4, 2},
		},
		"count":             90,
		"cursor":            cursor,
		"aid":               aid,
		"compliance_status": 0,
	})
}

// PanelCommentListBody is the comment/list body the official app's video
// comment panel sends (decompiled from the official 7.4.5.16 APK 2026-11-22:
// presenter builds BizGetCommentListRequest with source NovelItemComment=4,
// channel NovelItemList=18, group_type SeriesVideo=30, comment_type
// NewItem=4, sort SmartHot=1, count=10, business_param need_count=true,
// book_id=series_id, req_type=0 (int: the presenter's isPreload flag),
// client_ab_params="video_innerflow"). This is a DIFFERENT stream
// from the danmaku body above (source 601 / channel 1000 / type 20): the
// danmaku stream is server-side sampled and its items carry an empty
// user base_info, while the panel stream is the full comment list with
// nickname/avatar/create_time. Enum values read from the dex <clinit> of
// com.dragon.read.rpc.kmp.community.model.* in classes9.dex.
func PanelCommentListBody(episodeID, seriesID string, cursor string, count int) ([]byte, error) {
	aid, err := strconv.Atoi(AID)
	if err != nil {
		return nil, err
	}
	if count <= 0 {
		count = 10
	}
	return jsonMarshal(map[string]any{
		"comment_source": 4,
		"server_channel": 18,
		"group_id":       episodeID,
		"group_type":     30,
		"comment_type":   4,
		"sort":           1,
		"business_param": map[string]any{
			"book_id":          seriesID,
			"need_count":       true,
			"req_type":         0,
			"client_ab_params": "video_innerflow",
		},
		"count":             count,
		"cursor":            cursor,
		"aid":               aid,
		"compliance_status": 0,
	})
}

// ReplyListBody is the getReplyList body (decompiled from the official
// 7.4.5.16 APK 2026-11-22: tt2.c BizGetReplyListRequest — commentSource,
// serverChannel, commentID, commentType, groupID, groupType, businessParam,
// count, cursor, appID, complianceStatus; the video-comment ViewModel's
// expand_reply flow fills it via ku2.v.i + source NovelItemReply=504, then
// overrides commentID with the parent comment's id and cursor with the
// per-comment reply cursor). For a series episode: channel NovelItemList=18,
// comment_type NewItem=4, group_id=episode vid, group_type SeriesVideo=30,
// business_param carries only book_id=series_id (yy6.e4 with need_count
// false). The request rides the dedicated reply/list route with the
// COMMENT id as the path parameter.
func ReplyListBody(commentID, episodeID, seriesID string, cursor string, count int) ([]byte, error) {
	aid, err := strconv.Atoi(AID)
	if err != nil {
		return nil, err
	}
	if count <= 0 {
		count = 10
	}
	return jsonMarshal(map[string]any{
		"comment_source": 504,
		"server_channel": 18,
		"comment_id":     commentID,
		"comment_type":   4,
		"group_id":       episodeID,
		"group_type":     30,
		"business_param": map[string]any{
			"book_id": seriesID,
		},
		"count":             count,
		"cursor":            cursor,
		"aid":               aid,
		"compliance_status": 0,
	})
}

// SeriesReviewListBody is the comment/list body behind the 剧评 page
// (whole-series scored reviews). Shape and enum values live-verified
// anonymously 2026-12-05 against 《废土黑作坊》S1: group_type Book=1,
// comment_source NovelBookComment=1, server_channel
// NovelPlayletCommentInnerList=34, comment_type Book=2 (any other value
// is a 103001 param error), sort SmartHot=1 (2 is likewise rejected),
// business_param book_id=series id + need_count=true; a tag filter adds
// business_param.tag_id (verified: narrows the list). It rides the same
// PathCommentList route with the SERIES id as the path parameter, and
// the response envelope matches the panel stream plus an extra block
// (ai_summary / filter_tag / credibility) and per-item expand.score.
func SeriesReviewListBody(seriesID, cursor string, count int, tagID string) ([]byte, error) {
	aid, err := strconv.Atoi(AID)
	if err != nil {
		return nil, err
	}
	if count <= 0 {
		count = 10
	}
	bp := map[string]any{
		"book_id":    seriesID,
		"need_count": true,
	}
	if tagID != "" {
		bp["tag_id"] = tagID
	}
	return jsonMarshal(map[string]any{
		"comment_source": 1,
		"server_channel": 34,
		"group_id":       seriesID,
		"group_type":     1,
		"comment_type":   2,
		"sort":           1,
		"business_param": bp,
		"count":          count,
		"cursor":         cursor,
		"aid":            aid,
	})
}

// SeriesReviewReplyBody is the reply/list body behind one review's
// 二级回复 (live-verified anonymously 2026-12-05): same route as the
// episode reply stream but comment_source NovelBookReply=501, channel
// 34, comment_type Book=2, group_id=series id, group_type Book=1, and
// business_param carries book_id + ref_comment_id (the parent review).
func SeriesReviewReplyBody(commentID, seriesID, cursor string, count int) ([]byte, error) {
	aid, err := strconv.Atoi(AID)
	if err != nil {
		return nil, err
	}
	if count <= 0 {
		count = 10
	}
	return jsonMarshal(map[string]any{
		"comment_source": 501,
		"server_channel": 34,
		"comment_id":     commentID,
		"comment_type":   2,
		"group_id":       seriesID,
		"group_type":     1,
		"business_param": map[string]any{
			"book_id":        seriesID,
			"ref_comment_id": commentID,
		},
		"count":  count,
		"cursor": cursor,
		"aid":    aid,
	})
}

// SignedCategoryPairs is the ordered category-page query.
func SignedCategoryPairs(id SearchIdentity, categoryID string, offset, count int) [][2]string {
	return append(DeviceQueryPairs(id),
		[2]string{"category_id", categoryID},
		[2]string{"count", strconv.Itoa(count)},
		[2]string{"offset", strconv.Itoa(offset)},
		[2]string{"user_is_login", "0"},
	)
}

// LandingFilterParams maps each filter group of the landing page's rule to
// the query parameter GetNewCategoryLandingPageRequest sends it under, in
// sending order. Observed 2026-10-24: each changes the rows, and sending the
// rule key itself (word_type) is ignored.
var LandingFilterParams = [][2]string{
	{"book_status", "book_status"},
	{"sort_by", "sort_by"},
	{"sub_category", "sub_category_id"},
	{"word_type", "word_number"},
}

// SignedCategoryLandingPairs is the ordered category-landing query. gender is
// query_gender (1 男生, 0 女生) and is omitted for 全部. filters is keyed by
// rule key; groups without a value are omitted.
func SignedCategoryLandingPairs(id SearchIdentity, categoryID, gender string, filters map[string]string, offset, count int) [][2]string {
	pairs := append(DeviceQueryPairs(id), [2]string{"category_id", categoryID})
	if gender != "" {
		pairs = append(pairs, [2]string{"query_gender", gender})
	}
	for _, kv := range LandingFilterParams {
		if v := filters[kv[0]]; v != "" {
			pairs = append(pairs, [2]string{kv[1], v})
		}
	}
	return append(pairs,
		[2]string{"count", strconv.Itoa(count)},
		[2]string{"offset", strconv.Itoa(offset)},
		[2]string{"user_is_login", "0"},
	)
}

// SignedRankPairs is the ordered ranking query.
func SignedRankPairs(id SearchIdentity, rankID string, offset, count int) [][2]string {
	return append(DeviceQueryPairs(id),
		[2]string{"rank_id", rankID},
		[2]string{"count", strconv.Itoa(count)},
		[2]string{"offset", strconv.Itoa(offset)},
		[2]string{"user_is_login", "0"},
	)
}

// SeriesBody is the JSON body for video_detail. series_id is the public series id.
func SeriesBody(seriesID string) ([]byte, error) {
	return jsonMarshal(map[string]any{
		"series_id": seriesID,
		"biz_param": map[string]any{
			"caller_scene":              "single_col",
			"detail_page_version":       0,
			"from_video_id":             "",
			"need_all_video_definition": false,
			"need_mp4_align":            false,
			"source":                    4,
			"video_id_type":             1,
		},
	})
}

// SeriesBatchBody asks multi_video_detail for several series, comma-joined
// as the player sends them.
func SeriesBatchBody(seriesIDs []string) ([]byte, error) {
	// 与 SeriesDetailV1Body 同一版式（逗号拼接多 id）：旧版式
	// （dr_scene=player + detail_page_version/source=7 的 biz_param）
	// 2026-12-05 实测被服务端空回（HTTP 200 空 body），本版式
	// 批量四条全部正常返回。
	return jsonMarshal(map[string]any{
		"biz_param": map[string]any{
			"video_platform":            1024,
			"use_os_player":             false,
			"need_all_video_definition": true,
		},
		"series_id":    strings.Join(seriesIDs, ","),
		"content_type": 1,
	})
}

// SeriesDetailV1Body 是 multi_video_detail/v1 的请求体（单剧）：
// biz_param 只带取全量详情必需的三键，content_type=1（2026-11-25
// 探针实证出全量详情 1MB+，含 video_detail 与 video_relate_book）。
func SeriesDetailV1Body(seriesID string) ([]byte, error) {
	return jsonMarshal(map[string]any{
		"biz_param": map[string]any{
			"video_platform":            1024,
			"use_os_player":             false,
			"need_all_video_definition": true,
		},
		"series_id":    seriesID,
		"content_type": 1,
	})
}

// PlaybackBody is the JSON body for video_model. The response is classified, not decrypted.
// AlbumBody is the anonymous album (multi-season) request.
// The shipped request class is GetVideoAlbumDetailRequest with albumId,
// seriesIds, needVideoDetailInfo and the shared bizParam block.
func AlbumBody(albumID string) ([]byte, error) {
	return jsonMarshal(map[string]any{
		"album_id":               albumID,
		"biz_param":              map[string]any{"video_platform": 3},
		"need_video_detail_info": true,
		"series_ids":             []int64{},
	})
}

func PlaybackBody(episodeID string) ([]byte, error) {
	return PlaybackBodyLevel(episodeID, 1)
}

// PlaybackBodyLevel 同 PlaybackBody，但 device_level 可指定。
// device_level 是服务端编码梯队的旋钮：常规取址固定 1 防
// ByteVC2；身份+集落入 bvc2 桶时同身份改 4（电视档）一发
// 可翻成 bytevc1 五档（2026-12-23 盒主身份 ep44/45 实测
// 0.31–0.58s，dl=0/2/3 无效）。只作全 bvc2 触发式重取，
// 不全链改档（广谱影响未验）。
func PlaybackBodyLevel(episodeID string, level int) ([]byte, error) {
	return jsonMarshal(map[string]any{
		"video_id": episodeID,
		"biz_param": map[string]any{
			"video_id_type":             0,
			"device_level":              level,
			"need_all_video_definition": true,
			"video_platform":            3,
		},
	})
}

// MultiPlaybackBody is the seriessdk GetVideoModelRequest for the player
// multi channel: one episode under content type 1004, with the full
// biz_param block the shipped client sends (device_level 1,
// video_platform 1024).
func MultiPlaybackBody(episodeID string, _ ...int) ([]byte, error) {
	level := 1 // 固定低档防 ByteVC2，参数仅兼容旧调用方
	return jsonMarshal(map[string]any{
		"biz_param": map[string]any{
			"detail_page_version":       0,
			"device_level":              level,
			"disable_digg_stat":         false,
			"need_all_video_definition": true,
			"need_mp4_align":            false,
			"use_os_player":             false,
			"use_server_dns":            false,
			"video_platform":            1024,
		},
		"mixed_video_id_map": map[string]any{
			"1004": []string{episodeID},
		},
	})
}

// MultiPlaybackBodyV2 is the MGetVideoModelV2Request body: the V1 multi
// body plus the dr_scene the RPC path also carries.
func MultiPlaybackBodyV2(episodeID, scene string, _ ...int) ([]byte, error) {
	level := 1 // 固定低档防 ByteVC2，参数仅兼容旧调用方
	return jsonMarshal(map[string]any{
		"biz_param": map[string]any{
			"detail_page_version":       0,
			"device_level":              level,
			"disable_digg_stat":         false,
			"need_all_video_definition": true,
			"need_mp4_align":            false,
			"use_os_player":             false,
			"use_server_dns":            false,
			"video_platform":            1024,
		},
		"dr_scene": scene,
		"mixed_video_id_map": map[string]any{
			"1004": []string{episodeID},
		},
	})
}
