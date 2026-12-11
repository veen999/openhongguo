package protocol

import (
	"os"
	"strings"
	"testing"
)

// TestParseCellChangePosts 用 2026-12-07 废土 557 展开的真实响应
// （testdata/cellchange-504.json）验证 504 帖子解析：标题、正文
// 段落顺序、#话题 片段、配图（含兜底链接）、成员 series_card_id。
func TestParseCellChangePosts(t *testing.T) {
	raw, err := os.ReadFile("testdata/cellchange-504.json")
	if err != nil {
		t.Fatal(err)
	}
	posts, err := ParseCellChangePosts(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) < 1 {
		t.Fatalf("got 0 posts, want >= 1")
	}
	first := posts[0]
	if first.Title == "" {
		t.Fatalf("first post has empty title")
	}
	if first.PostID == "" {
		t.Fatalf("first post has empty post id")
	}
	// 至少一段文字、至少一张配图（卡片封面就用它）。
	var hasText, hasImage bool
	var topicFound bool
	for _, s := range first.Segments {
		switch s.Kind {
		case "text":
			hasText = true
			for _, part := range s.Parts {
				if part.Topic {
					if !strings.HasPrefix(part.Text, "#") {
						t.Errorf("topic part %q does not start with #", part.Text)
					}
					topicFound = true
				}
			}
		case "image":
			hasImage = true
			if s.URL == "" {
				t.Errorf("image segment has empty url")
			}
			if !strings.Contains(s.URL, ".heic") {
				t.Errorf("image url %q is not the expected .heic cover", s.URL)
			}
		default:
			t.Errorf("unknown segment kind %q", s.Kind)
		}
	}
	if !hasText {
		t.Errorf("first post has no text segment")
	}
	if !hasImage {
		t.Errorf("first post has no image segment")
	}
	if !topicFound {
		t.Errorf("first post has no #topic part, want at least one")
	}
	if first.Cover == "" {
		t.Errorf("first post has empty Cover, want first image url")
	}
	if first.FallbackCover == "" {
		t.Errorf("first post has empty FallbackCover, want datas[0].web_uri")
	}
	if len(first.Members) == 0 {
		t.Errorf("first post has no members, want series_card_id list")
	}
	for _, m := range first.Members {
		if m.SeriesID == "" {
			t.Errorf("member with empty series id")
		}
		if m.Title != "" {
			t.Errorf("member title should be empty before batch resolution, got %q", m.Title)
		}
	}
}

// TestParseCellChangePostsDedupes 同一篇帖子出现在同一页两个 504 cell
// 里时只留第一次出现的（2026-12-07 用户录屏：同一张 504 卡在网格里
// 反复出现；服务端一页里重复下发同一 post_id 时 App 侧去重兜不住
// 首批，必须在解析层拦住）。
func TestParseCellChangePostsDedupes(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"cell_view":{"cell_data":[
		{"show_type":504,"post_data":[{"post_id":"111","content":"{\"materials\":[],\"skeleton\":{\"data\":\"<h1>标题A</h1>\"}}"}]},
		{"show_type":504,"post_data":[{"post_id":"111","content":"{\"materials\":[],\"skeleton\":{\"data\":\"<h1>标题A</h1>\"}}"},{"post_id":"222","content":"{\"materials\":[],\"skeleton\":{\"data\":\"<h1>标题B</h1>\"}}"}]}
	]}}}`)
	posts, err := ParseCellChangePosts(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 {
		t.Fatalf("got %d posts, want 2 (dup post 111 dropped)", len(posts))
	}
	if posts[0].PostID != "111" || posts[0].Title != "标题A" {
		t.Errorf("posts[0] = %+v, want id 111 / 标题A", posts[0])
	}
	if posts[1].PostID != "222" || posts[1].Title != "标题B" {
		t.Errorf("posts[1] = %+v, want id 222 / 标题B", posts[1])
	}
}

// TestDecodeCellChangeIDs 用废土 557 的真实 cell_url 验证三层解码。
func TestDecodeCellChangeIDs(t *testing.T) {
	cellURL := "dragon8662://lynxview?loadingButHideByFront=1&hideStatusBar=1&hideLoading=0&hideNavigationBar=1&customBrightnessScheme=1&url=sslocal%3A%2F%2Flynxview%3Fthread_strategy%3D2%26surl%3Dhttps%253A%252F%252Freading.snssdk.com%252Freading_offline%252Fnrlynx%252Fhot-short-series-list%252Ftemplate.js%253Fcategory_id%253D0%2526cell_gender%253D1%2526cell_name%253D%2525E5%252589%252587%2525E5%25258D%252595%2525E5%2525B9%2525BF%2525E5%25259C%2525BA%2526plan_id%253D7231099321918160954%2526tab_type%253D8%2526cell_id%253D7356449829414780990%2526stick_ids%253D7715800223003738649%252C7"
	cellID, planID := decodeCellChangeIDs(cellURL)
	if cellID != "7356449829414780990" {
		t.Errorf("cell_id = %q, want 7356449829414780990", cellID)
	}
	if planID != "7231099321918160954" {
		t.Errorf("plan_id = %q, want 7231099321918160954", planID)
	}
}

// TestParsePlanGuess 用合成的 506 响应验证 507 直出与 557 展开坐标。
func TestParsePlanGuess(t *testing.T) {
	raw := []byte(`{"code":0,"data":[{"show_type":506,"cell_name":"猜你喜欢","cell_data":[
		{"show_type":507,"video_data":[{"series_id":"111","title":"剧A","cover":"https://x/1.heic","rec_text":"100万热度","score":"8.1","episode_cnt":50,"category_schema":"[{\"name\":\"玄幻\"},{\"name\":\"系统\"}]","content_type":1004,"vertical":true}]},
		{"show_type":507,"video_data":[{"series_id":"111","title":"剧A","cover":"https://x/1.heic","rec_text":"100万热度","score":8.1,"episode_cnt":50,"category_schema":"玄幻/系统","content_type":1004,"vertical":true}]},
		{"show_type":557,"cell_url":"https://example.invalid/?plan_id=999&cell_id=888"}
	]}]}`)
	plan, err := ParsePlanGuess(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Dramas) != 1 {
		t.Fatalf("got %d dramas, want 1 (dedupe by series_id)", len(plan.Dramas))
	}
	d := plan.Dramas[0]
	if d.Title != "剧A" || d.RecText != "100万热度" || d.Score != "8.1" || d.EpisodeCount != 50 || !d.Vertical {
		t.Errorf("drama = %+v, want title 剧A rec 100万热度 score 8.1 ep 50 vertical", d)
	}
	if len(d.Tags) != 2 || d.Tags[0] != "玄幻" || d.Tags[1] != "系统" {
		t.Errorf("tags = %v, want [玄幻 系统]", d.Tags)
	}
	if plan.ExpandCellID != "888" || plan.ExpandPlanID != "999" {
		t.Errorf("expand = %s/%s, want 888/999", plan.ExpandCellID, plan.ExpandPlanID)
	}
}

// TestParsePlanGuessCellID：506 格的 cell_id 是 64 位整数，JSON 里
// 数字会丢精度，必须优先用 cell_id_str（探针：废土 506 cell_id_str
// = 6975711477277655048）。
func TestParsePlanGuessCellID(t *testing.T) {
	raw := []byte(`{"code":0,"data":[{"show_type":506,"cell_id":6975711477277655048,"cell_id_str":"6975711477277655048","cell_data":[]}]}`)
	id, err := ParsePlanGuessCellID(raw)
	if err != nil {
		t.Fatal(err)
	}
	if id != "6975711477277655048" {
		t.Errorf("cell id = %q, want 6975711477277655048", id)
	}
	// 无 506 格：空串、不报错。
	id, err = ParsePlanGuessCellID([]byte(`{"code":0,"data":[{"show_type":547,"cell_data":[]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if id != "" {
		t.Errorf("cell id = %q, want empty when no 506 cell", id)
	}
}

// TestParseCellChangeDramas：cell/change 官方线程的 507 解析——
// data.cell_view.cell_data[] 里 show_type=507 的 video_data；去重、
// 跳过空 id；非 507 子格忽略；分页线程 has_more/next_offset/
// session_id 一并带出。
func TestParseCellChangeDramas(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"cell_view":{"cell_data":[
		{"show_type":507,"video_data":[
			{"series_id":"111","title":"剧A","cover":"https://x/1.heic","rec_text":"100万热度","score":"8.1","episode_cnt":50,"category_schema":"[{\"name\":\"玄幻\"}]","content_type":1,"vertical":true},
			{"series_id":"111","title":"剧A","cover":"https://x/1.heic","rec_text":"100万热度","score":"8.1","episode_cnt":50,"category_schema":"玄幻","content_type":1,"vertical":true},
			{"series_id":"","title":"无id","cover":"","rec_text":"","score":"","episode_cnt":0,"category_schema":"","content_type":1,"vertical":false}
		]},
		{"show_type":507,"video_data":[
			{"series_id":"222","title":"剧B","cover":"https://x/2.heic","rec_text":"50万热度","score":7.5,"episode_cnt":0,"category_schema":"","content_type":1007,"vertical":false}
		]},
		{"show_type":504,"video_data":[]}
	]},"has_more":true,"next_offset":9,"session_id":"s1"}}`)
	page, err := ParseCellChangeGuessPage(raw)
	dramas := page.Dramas
	if err != nil {
		t.Fatal(err)
	}
	if len(dramas) != 2 {
		t.Fatalf("got %d dramas, want 2 (dedupe + skip empty id)", len(dramas))
	}
	if dramas[0].Title != "剧A" || dramas[0].Score != "8.1" || len(dramas[0].Tags) != 1 || dramas[0].Tags[0] != "玄幻" {
		t.Errorf("drama[0] = %+v, want 剧A score 8.1 tags [玄幻]", dramas[0])
	}
	if dramas[1].Title != "剧B" || dramas[1].Score != "7.5" || !dramas[1].Upcoming {
		t.Errorf("drama[1] = %+v, want 剧B score 7.5 upcoming", dramas[1])
	}
	if !page.HasMore || page.NextOffset != 9 || page.SessionID != "s1" {
		t.Errorf("page thread = hasMore %v nextOffset %d session %q, want true/9/s1", page.HasMore, page.NextOffset, page.SessionID)
	}
}

// TestParsePlanGuessMixed：plan 506 格按 cell_data 原序混排——
// 507 短剧与 557 图文帖交错，Order 保留原序；post_id 在 JSON 里是
// 数字（19 位），必须用 json.Number 读，不能走 float64（会丢精度）；
// post_type 非 22 的跳过；同 id 去重（留第一次）；标题与封面以
// post_data 直出字段为准（不是 skeleton 里的 h1）。
func TestParsePlanGuessMixed(t *testing.T) {
	raw := []byte(`{"code":0,"session_id":"plan-session","next_offset":0,"data":[{"show_type":506,"cell_id_str":"6975711477277655048","has_more":true,"next_offset":6,"cell_data":[
		{"show_type":557,"post_data":[
			{"post_id":7716695187505840664,"post_type":22,"title":"废土第三季｜资源博弈","cover_url":"https://x/cover.heic","content":"{\"materials\":[{\"type\":\"img-list\",\"data\":{\"web_url\":\"https://x/img.heic\",\"datas\":[{\"web_uri\":\"tos-cn-x/img\",\"web_url\":\"https://x/img.heic\",\"width\":1344,\"height\":1792},{\"web_uri\":\"tos-cn-x/img2\",\"web_url\":\"https://x/img2.heic\",\"width\":270,\"height\":360},{\"web_uri\":\"tos-cn-x/img3\",\"web_url\":\"https://x/img3.heic\",\"width\":200,\"height\":286}]}},{\"type\":\"series_card_id\",\"data\":{\"series_card_id\":\"7714349585551854654\"}}],\"skeleton\":{\"data\":\"<cc_material_0 data-type=\\\"img-list\\\" /><h1>另一个标题</h1><p>正文一段</p><cc_material_1 data-type=\\\"series_card_id\\\" />\"}}"}
		]},
		{"show_type":507,"video_data":[
			{"series_id":"7712483604969835545","title":"皇帝城第二季","cover":"https://x/1.heic","rec_text":"5534万热度","score":"8.2","episode_cnt":254,"category_schema":"[{\"name\":\"奇幻\"}]","content_type":1004,"vertical":false}
		]},
		{"show_type":557,"post_data":[
			{"post_id":7716695187505840665,"post_type":99,"title":"非图文帖","cover_url":"https://x/cover2.heic","content":"{}"}
		]},
		{"show_type":557,"post_data":[
			{"post_id":7716695187505840664,"post_type":22,"title":"重复帖","cover_url":"https://x/cover.heic","content":"{}"}
		]},
		{"show_type":507,"video_data":[
			{"series_id":"7712483604969835545","title":"皇帝城第二季","cover":"https://x/1.heic","rec_text":"5534万热度","score":"8.2","episode_cnt":254,"category_schema":"","content_type":1004,"vertical":false}
		]}
	]}]}`)
	mixed, err := ParsePlanGuessMixed(raw)
	if err != nil {
		t.Fatal(err)
	}
	if mixed.CellID != "6975711477277655048" {
		t.Errorf("cell id = %q, want 6975711477277655048", mixed.CellID)
	}
	if mixed.SessionID != "plan-session" || mixed.NextOffset != 0 || mixed.CellNextOffset != 6 || !mixed.HasMore {
		t.Errorf("mixed thread = session %q nextOffset %d cellNextOffset %d hasMore %v, want plan-session/0/6/true (top next_offset, cell next_offset/has_more)", mixed.SessionID, mixed.NextOffset, mixed.CellNextOffset, mixed.HasMore)
	}
	if len(mixed.Dramas) != 1 {
		t.Fatalf("got %d dramas, want 1 (dedupe)", len(mixed.Dramas))
	}
	if len(mixed.Posts) != 1 {
		t.Fatalf("got %d posts, want 1 (post_type filter + dedupe)", len(mixed.Posts))
	}
	wantOrder := []string{"p:7716695187505840664", "d:7712483604969835545"}
	if len(mixed.Order) != len(wantOrder) {
		t.Fatalf("order = %v, want %v", mixed.Order, wantOrder)
	}
	for i, k := range wantOrder {
		if mixed.Order[i] != k {
			t.Errorf("order[%d] = %q, want %q (19-digit post_id must not lose precision)", i, mixed.Order[i], k)
		}
	}
	post := mixed.Posts[0]
	if post.PostID != "7716695187505840664" {
		t.Errorf("post id = %q, want 7716695187505840664", post.PostID)
	}
	if post.Title != "废土第三季｜资源博弈" {
		t.Errorf("post title = %q, want直出 title field (not skeleton h1)", post.Title)
	}
	if post.Cover != "https://x/cover.heic" {
		t.Errorf("post cover = %q, want cover_url", post.Cover)
	}
	if post.FallbackCover != "tos-cn-x/img" {
		t.Errorf("post fallback cover = %q, want datas[0].web_uri", post.FallbackCover)
	}
	if len(post.Members) != 1 || post.Members[0].SeriesID != "7714349585551854654" {
		t.Errorf("post members = %+v, want [7714349585551854654]", post.Members)
	}
	var hasText bool
	imageSegs := 0
	for _, s := range post.Segments {
		if s.Kind == "text" {
			hasText = true
		}
		if s.Kind == "image" {
			imageSegs++
		}
	}
	if !hasText || imageSegs != 3 {
		t.Errorf("post segments = %+v, want text + 3 image segments (datas[] fully expanded)", post.Segments)
	}
	// Images 是 datas[] 全量展开（旧实现只取 datas[0] 且读顶层
	// 0x0 尺寸）：张数、原序、每张尺寸都要对。
	if len(post.Images) != 3 {
		t.Fatalf("post images = %+v, want 3", post.Images)
	}
	wantImages := []struct {
		url string
		w   int
		h   int
	}{
		{"https://x/img.heic", 1344, 1792},
		{"https://x/img2.heic", 270, 360},
		{"https://x/img3.heic", 200, 286},
	}
	for i, want := range wantImages {
		img := post.Images[i]
		if img.URL != want.url || img.Width != want.w || img.Height != want.h {
			t.Errorf("post.Images[%d] = %+v, want %s %dx%d", i, img, want.url, want.w, want.h)
		}
	}
	if post.Images[1].FallbackURL != "tos-cn-x/img2" {
		t.Errorf("post.Images[1].FallbackURL = %q, want tos-cn-x/img2", post.Images[1].FallbackURL)
	}
	// 无 506 格：空结果、不报错。
	empty, err := ParsePlanGuessMixed([]byte(`{"code":0,"data":[{"show_type":547,"cell_data":[]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if empty.CellID != "" || len(empty.Dramas) != 0 || len(empty.Posts) != 0 || len(empty.Order) != 0 {
		t.Errorf("no-506 result = %+v, want empty", empty)
	}
}
