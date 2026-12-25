package protocol

import "testing"

// 纯贴纸评论：text 为空、只有 common.content.image_data_list.image_data[]
// （2026-12-25 probe-comment604 样本形状）。解析不能按空正文丢弃整条，
// 缩略图取 web_uri、原图取 expand_web_url、尺寸保留。
func TestParsePanelCommentListKeepsStickerOnlyItem(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"data_list":[` +
		`{"comment":{"comment_id":"1","common":{"create_timestamp":1791314484,` +
		`"content":{"text":"","image_data_list":{"image_data":[` +
		`{"id":"9","image_type":1,"format":"","width":472,"height":616,` +
		`"web_uri":"https://p3.example/x~tplv-jpeg-v1:300:0.heic?sig=t",` +
		`"web_url":"https://p3.example/x~tplv-jpeg.heic?sig=f",` +
		`"expand_web_url":"https://p3.example/x~tplv-jpeg.heic?sig=f"}]}},` +
		`"user_info":{"user_id":"7","base_info":{"user_name":"甲"}}},` +
		`"stat":{"digg_count":3,"reply_count":0}}},` +
		`{"comment":{"comment_id":"2","common":{"content":{"text":"[送花]好",` +
		`"image_data_list":{},"text_exts":[{"s":4,"e":6,"text":"好剧","tp":4,` +
		`"uri":"dragon8662://search?directQueryWord=x"}]},` +
		`"user_info":{"user_id":"8"}},"stat":{}}}` +
		`],"common_list_info":{"cursor":"","has_more":false}}}`)
	out, err := ParsePanelCommentList(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Items) != 2 {
		t.Fatalf("items = %+v, want sticker-only item kept", out.Items)
	}
	sticker := out.Items[0]
	if sticker.Text != "" || len(sticker.Images) != 1 {
		t.Fatalf("sticker item = %+v", sticker)
	}
	img := sticker.Images[0]
	if img.URL != "https://p3.example/x~tplv-jpeg-v1:300:0.heic?sig=t" ||
		img.FullURL != "https://p3.example/x~tplv-jpeg.heic?sig=f" ||
		img.Width != 472 || img.Height != 616 {
		t.Fatalf("image = %+v", img)
	}
	// text_exts 是超链接跨度不是表情：正文原样、无附图。
	if out.Items[1].Text != "[送花]好" || len(out.Items[1].Images) != 0 {
		t.Fatalf("text_exts item = %+v", out.Items[1])
	}
}

// 回复流（二级/三级）与剧评流同走 common.content，纯贴纸条目同样保留。
func TestParseReplyAndReviewKeepStickerOnlyItems(t *testing.T) {
	content := `"content":{"text":"","image_data_list":{"image_data":[` +
		`{"web_uri":"https://p3.example/t.heic","expand_web_url":"https://p3.example/f.heic",` +
		`"width":350,"height":263}]}}`
	replyRaw := []byte(`{"code":0,"data":{"reply_list":[` +
		`{"reply_id":"21","Common":{` + content + `,"user_info":{"user_id":"7"}},` +
		`"stat":{"digg_count":1}}],"comment_list_info":{"total":1}}}`)
	replies, err := ParseReplyList(replyRaw)
	if err != nil {
		t.Fatal(err)
	}
	if len(replies.Items) != 1 || len(replies.Items[0].Images) != 1 ||
		replies.Items[0].Images[0].FullURL != "https://p3.example/f.heic" {
		t.Fatalf("replies = %+v", replies.Items)
	}

	reviewRaw := []byte(`{"code":0,"data":{"data_list":[` +
		`{"comment":{"comment_id":"31","common":{` + content + `,` +
		`"user_info":{"user_id":"7"}},"expand":{"score":10},"stat":{}}}` +
		`],"common_list_info":{},"extra":{}}}`)
	reviews, err := ParseSeriesReviewList(reviewRaw)
	if err != nil {
		t.Fatal(err)
	}
	if len(reviews.Page.Items) != 1 || len(reviews.Page.Items[0].Images) != 1 ||
		reviews.Page.Items[0].Score != 10 {
		t.Fatalf("reviews = %+v", reviews.Page.Items)
	}
}

// 小说书评：附图在条目顶层 image_data[]（web_uri 缩略图 +
// expand_web_url 原图，尺寸实测 0），另有平行 image_url/
// expand_image_url 数组；回复条目同形。纯贴纸条目保留。
func TestParseNovelCommentImages(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"comment_cnt":2,"has_more":false,"next_offset":2,"comment":[` +
		`{"comment_id":"1","text":"带图","score":8,"user_info":{"user_name":"甲"},` +
		`"image_url":["https://p3.example/t.heic"],` +
		`"expand_image_url":["https://p3.example/f.heic"],` +
		`"image_data":[{"web_uri":"https://p3.example/t.heic","width":0,"height":0,` +
		`"format":"","expand_web_url":"https://p3.example/f.heic"}],` +
		`"detail_reply_list":[{"reply_id":"11","text":"",` +
		`"image_url":["https://p3.example/rt.heic"],` +
		`"expand_image_url":["https://p3.example/rf.heic"],` +
		`"user_info":{"user_name":"乙"}}]},` +
		`{"comment_id":"2","text":"","user_info":{"user_name":"丙"},` +
		`"image_data":[{"web_uri":"https://p3.example/only.heic"}]}` +
		`]}}`)
	page, err := ParseNovelCommentPage(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 {
		t.Fatalf("items = %+v, want image-only kept", page.Items)
	}
	first := page.Items[0]
	if len(first.Images) != 1 || first.Images[0].URL != "https://p3.example/t.heic" ||
		first.Images[0].FullURL != "https://p3.example/f.heic" {
		t.Fatalf("first images = %+v", first.Images)
	}
	if len(first.Replies) != 1 || len(first.Replies[0].Images) != 1 ||
		first.Replies[0].Images[0].URL != "https://p3.example/rt.heic" ||
		first.Replies[0].Images[0].FullURL != "https://p3.example/rf.heic" {
		t.Fatalf("reply images = %+v", first.Replies)
	}
	only := page.Items[1]
	if len(only.Images) != 1 || only.Images[0].FullURL != "https://p3.example/only.heic" {
		t.Fatalf("image-only = %+v", only)
	}
}
