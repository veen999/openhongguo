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
