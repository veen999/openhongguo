package protocol

import (
	"errors"
	"testing"
)

func TestParseBookDetailEmptyAndFields(t *testing.T) {
	if _, err := ParseBookDetail([]byte(`{"code":0,"data":{}}`)); !errors.Is(err, ErrEmptyModel) {
		t.Fatalf("empty detail err = %v, want ErrEmptyModel", err)
	}
	d, err := ParseBookDetail([]byte(`{"code":0,"data":{"book_id":6497813467410467854,"book_name":"风月不相关",` +
		`"is_pub_pay":true,"publisher":"某出版社","isbn":"978-7-000-00000-0","related_audio_book_id":"0",` +
		`"author_info":{"user_name":"作者甲","user_avatar":"https://example.invalid/a.heic","expand_user_avatar":"https://example.invalid/a.jpg"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if d.ID != "6497813467410467854" || !d.IsPubPay || d.RelatedAudioBookID != "" ||
		d.Author != "作者甲" || d.AuthorAvatar != "https://example.invalid/a.jpg" {
		t.Fatalf("detail = %+v", d)
	}
}

func TestParseBookDirectoryVolumesAndNeedUnlock(t *testing.T) {
	dir, err := ParseBookDirectory([]byte(`{"code":0,"data":{"book_info":{"book_id":"1234567890","book_name":"出版书"},` +
		`"item_data_list":[{"item_id":"1111","title":"第一章","need_unlock":true,"chapter_word_number":"2000"}],` +
		`"catalog_data":[{"catalog_id":"9001","catalog_title":"上卷","item_id":"1111,1112"}],` +
		`"field_cache_status":{"book_info":{"hit":false,"md5":"b"},"catalog_data":{"hit":false,"md5":"c"},"item_data_list":{"hit":false,"md5":"i"}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(dir.Chapters) != 1 || !dir.Chapters[0].NeedUnlock || dir.Chapters[0].WordNumber != 2000 {
		t.Fatalf("chapters = %+v", dir.Chapters)
	}
	if len(dir.Volumes) != 1 || len(dir.Volumes[0].ItemIDs) != 2 || dir.Volumes[0].Title != "上卷" {
		t.Fatalf("volumes = %+v", dir.Volumes)
	}
}

func TestParseReaderFullExtraFields(t *testing.T) {
	full, err := ParseReaderFull([]byte(`{"code":0,"data":{"title":"第1章","content":"Invalid","crypt_status":2,` +
		`"free_para_nums":0,"paragraphs_num":40,"author_speak":"","novel_data":{"next_item_id":1234567890}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if full.CryptStatus != 2 || full.ParagraphsNum != 40 || full.NextItemID != "1234567890" {
		t.Fatalf("full = %+v", full)
	}
}

func TestParseRegisterKeyKMSAndDegrade(t *testing.T) {
	if _, err := ParseRegisterKey([]byte(`{"code":500003,"message":"x","data":{}}`)); !errors.Is(err, ErrDegradeNoCrypt) {
		t.Fatalf("500003 err = %v, want ErrDegradeNoCrypt", err)
	}
	if _, err := ParseRegisterKey([]byte(`{"code":0,"data":{"kmskey":"abc"}}`)); !errors.Is(err, ErrKMSKey) {
		t.Fatalf("kmskey err = %v, want ErrKMSKey", err)
	}
	if _, err := ParseRegisterKey([]byte(`{"code":500002,"message":"verify fail","data":{}}`)); err == nil {
		t.Fatal("500002 must error")
	}
}

func TestParseBookAdaptations(t *testing.T) {
	empty, err := ParseBookAdaptations([]byte(`{"code":0,"data":{"show":false}}`))
	if err != nil || len(empty) != 0 {
		t.Fatalf("show=false: %v %v", empty, err)
	}
	raw := []byte(`{"code":0,"data":{"has_more":false,"more_genre_panel_title":"","cell_data":[` +
		`{"show_type":376,"cell_name":"关联作品","video_data":[` +
		`{"series_id":"7704196570912132120","title":"序列：吃神者3D版","cover":"https://x/c.heic","content_type":1004,"episode_cnt":114,"score":"8.3","play_cnt":310912,"vertical":false},` +
		`{"series_id":"7704196570912132120","title":"dup","content_type":1004},` +
		`{"series_id":"111","title":"虚拍","content_type":1002,"episode_cnt":10},` +
		`{"series_id":"222","title":"真人版","content_type":1,"episode_cnt":80,"score":8.1,"video_detail":{"series_cover":"https://x/d.heic"}}` +
		`],"book_data":[{"book_id":"333","book_name":"有声版"}]},` +
		`{"show_type":506,"video_data":[{"series_id":"999","title":"猜你喜欢"}]}]}}`)
	out, err := ParseBookAdaptations(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Fatalf("want 2 adaptations, got %+v", out)
	}
	if out[0].SeriesID != "7704196570912132120" || out[0].ContentType != 1004 ||
		out[0].EpisodeCount != 114 || out[0].Score != "8.3" || out[0].PlayCount != 310912 {
		t.Fatalf("first: %+v", out[0])
	}
	if out[1].Cover != "https://x/d.heic" || out[1].Score != "8.1" {
		t.Fatalf("second cover/score fallback: %+v", out[1])
	}
}

func TestParsePlanAdaptations(t *testing.T) {
	raw := []byte(`{"code":0,"data":[{"show_type":506,"cell_data":[` +
		`{"show_type":547,"cell_name":"相关作品","video_data":[` +
		`{"series_id":"7707350464529959961","title":"序列：吃神者年番第一季","cover":"https://x/a.heic","content_type":1004,"episode_cnt":1000,"score":"8.2","play_cnt":14886048,"tag_info":{"text":"同IP"}},` +
		`{"series_id":"7713815453721693246","title":"预告壳","content_type":1007,"episode_cnt":0},` +
		`{"series_id":"7707350464529959961","title":"dup","content_type":1004,"episode_cnt":1000}` +
		`]}]}]}`)
	out, err := ParsePlanAdaptations(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].ContentType != 1004 || out[0].EpisodeCount != 1000 || out[0].PlayCount != 14886048 {
		t.Fatalf("plan adaptations: %+v", out)
	}
	empty, err := ParsePlanAdaptations([]byte(`{"code":0,"data":[]}`))
	if err != nil || len(empty) != 0 {
		t.Fatalf("no slot: %v %v", empty, err)
	}
}

// 二级全量（book_detail）：服务端热度序分页，顺序原样保留上游
// 不重排；reply_cnt/sub_reply/reply_to_* 全字段保留，时间戳 Unix 秒。
func TestParseNovelCommentRepliesPreservesUpstreamOrderAndFields(t *testing.T) {
	raw := []byte(`{"code":0,"message":"SUCCESS","data":{"reply_count":110,"has_more":true,"next_offset":50,` +
		`"comment":{"comment_id":"100","reply_list":[` +
		`{"reply_id":"202","text":"热","digg_count":280,"reply_cnt":117,"create_timestamp":1791314484,"level":2,"service_id":2,` +
		`"reply_to_comment_id":"100","reply_to_reply_id":"0","user_info":{"user_id":"7","user_name":"甲"},` +
		`"sub_reply":[{"reply_id":"302","text":"三级新","create_timestamp":1791400000,"level":2,"reply_to_comment_id":"202","reply_to_reply_id":"301","user_info":{"user_name":"丙"}},` +
		`{"reply_id":"301","text":"三级旧","create_timestamp":1791334600,"level":2,"reply_to_comment_id":"202","reply_to_reply_id":"0","user_info":{"user_name":"乙"}}]},` +
		`{"reply_id":"201","text":"早","digg_count":3,"reply_cnt":0,"create_timestamp":1790901206,"level":2,"service_id":2,` +
		`"reply_to_comment_id":"100","reply_to_reply_id":"0","user_info":{"user_id":"8","user_name":"丁"}}]}}}`)
	page, err := ParseNovelCommentReplies(raw)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 110 || !page.HasMore || page.NextOffset != 50 || len(page.Items) != 2 {
		t.Fatalf("page = %+v", page)
	}
	// 上游热度序原样：热条在前，不按时间倒置
	if page.Items[0].ID != "202" || page.Items[1].ID != "201" {
		t.Fatalf("order = %s,%s want upstream 202,201", page.Items[0].ID, page.Items[1].ID)
	}
	hot := page.Items[0]
	if hot.ReplyCount != 117 || hot.CreateTimestamp != 1791314484 || hot.Level != 2 ||
		hot.ServiceID != 2 || hot.ReplyToCommentID != "100" || hot.ReplyToReplyID != "0" {
		t.Fatalf("hot = %+v", hot)
	}
	if len(hot.SubReplies) != 2 || hot.SubReplies[0].ID != "302" || hot.SubReplies[1].ID != "301" ||
		hot.SubReplies[0].ReplyToReplyID != "301" || hot.SubReplies[1].CreateTimestamp != 1791334600 {
		t.Fatalf("sub = %+v", hot.SubReplies)
	}
}

// 三级全量（reply/book_detail）：data.count 为总数，平铺互回靠
// reply_to_reply_id 指认；空列表是正常态。
func TestParseNovelReplyReplies(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"count":117,"has_more":false,"next_offset":117,"reply_list":[` +
		`{"reply_id":"302","text":"回三级","create_timestamp":1791400000,"level":2,"service_id":2,` +
		`"reply_to_comment_id":"202","reply_to_reply_id":"301","user_info":{"user_name":"丙"}},` +
		`{"reply_id":"301","text":"回二级","create_timestamp":1791334600,"level":2,"service_id":2,` +
		`"reply_to_comment_id":"202","reply_to_reply_id":"0","user_info":{"user_name":"乙"}}]}}`)
	page, err := ParseNovelReplyReplies(raw)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 117 || page.HasMore || page.NextOffset != 117 || len(page.Items) != 2 ||
		page.Items[0].ID != "302" || page.Items[0].ReplyToReplyID != "301" ||
		page.Items[0].ReplyCount != 0 {
		t.Fatalf("page = %+v", page)
	}
	empty, err := ParseNovelReplyReplies([]byte(`{"code":0,"data":{"count":0,"reply_list":[]}}`))
	if err != nil || len(empty.Items) != 0 || empty.Total != 0 {
		t.Fatalf("empty: %v %+v", err, empty)
	}
	if _, err := ParseNovelCommentReplies([]byte(`{"code":101003,"message":"操作失败","data":{}}`)); err == nil {
		t.Fatal("code 101003 should error")
	}
}

// 小说 ugc 头像实测形态（2026-12-25 probe-reviews2）：user_avatar
// 与 expand_user_avatar 同为无签名 byteimg .heic（默认头像），必须
// 换 .png 模板下发，不能丢弃成空串；expand 有 jpeg/png 版时优先
// 用它；签名 .heic 改路径会破签名（2026-12-26 书评真头像实测
// 换扩展名/去签名全 403、原链 200 image/heic），只剩它时原样
// 透传给调用方解码，不能丢弃成空串。
func TestNovelCommentAvatarHeicFallback(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"comment_cnt":3,"comment":[` +
		`{"comment_id":"1","text":"甲","user_info":{"user_id":"7","user_name":"用户7",` +
		`"user_avatar":"https://p3-novel.byteimg.com/img/novel-static/51cdc818263941cb8985f97b486ddd11~tplv-obj.heic",` +
		`"expand_user_avatar":"https://p3-novel.byteimg.com/img/novel-static/51cdc818263941cb8985f97b486ddd11~tplv-obj.heic"},` +
		`"detail_reply_list":[{"reply_id":"11","text":"回复","user_info":{"user_name":"用户8",` +
		`"user_avatar":"https://p3-novel.byteimg.com/img/novel-static/51cdc818263941cb8985f97b486ddd11~tplv-obj.heic",` +
		`"expand_user_avatar":"https://p3-novel.byteimg.com/img/novel-static/51cdc818263941cb8985f97b486ddd11~tplv-obj.heic"}}]},` +
		`{"comment_id":"2","text":"乙","user_info":{"user_name":"乙",` +
		`"user_avatar":"http://p3-reading-sign.fqnovelpic.com/tos-cn-i-x/abc~tplv-s85hriknmn-jpeg-v1:144:0.heic?lk3s=k&x-signature=s",` +
		`"expand_user_avatar":"http://p3-reading-sign.fqnovelpic.com/tos-cn-i-x/abc~tplv-s85hriknmn-jpeg.jpeg?lk3s=k&x-signature=t"}},` +
		`{"comment_id":"3","text":"丙","user_info":{"user_name":"丙",` +
		`"user_avatar":"https://p3-reading-sign.fqnovelpic.com/tos-cn-i-x/def~tplv-s85hriknmn-jpeg-v1:144:0.heic?lk3s=k&x-signature=s",` +
		`"expand_user_avatar":"https://p3-reading-sign.fqnovelpic.com/tos-cn-i-x/def~tplv-s85hriknmn-jpeg-v1:144:0.heic?lk3s=k&x-signature=s"}}]}}`)
	page, err := ParseNovelCommentPage(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 3 {
		t.Fatalf("items = %+v", page.Items)
	}
	wantPNG := "https://p3-novel.byteimg.com/img/novel-static/51cdc818263941cb8985f97b486ddd11~tplv-obj.png"
	if page.Items[0].UserAvatar != wantPNG {
		t.Fatalf("default avatar = %q, want %q", page.Items[0].UserAvatar, wantPNG)
	}
	if len(page.Items[0].Replies) != 1 || page.Items[0].Replies[0].UserAvatar != wantPNG {
		t.Fatalf("reply avatar = %+v, want %q", page.Items[0].Replies, wantPNG)
	}
	wantJPEG := "https://p3-reading-sign.fqnovelpic.com/tos-cn-i-x/abc~tplv-s85hriknmn-jpeg.jpeg?lk3s=k&x-signature=t"
	if page.Items[1].UserAvatar != wantJPEG {
		t.Fatalf("expand jpeg avatar = %q, want %q", page.Items[1].UserAvatar, wantJPEG)
	}
	wantSignedHeic := "https://p3-reading-sign.fqnovelpic.com/tos-cn-i-x/def~tplv-s85hriknmn-jpeg-v1:144:0.heic?lk3s=k&x-signature=s"
	if page.Items[2].UserAvatar != wantSignedHeic {
		t.Fatalf("signed heic-only avatar = %q, want %q", page.Items[2].UserAvatar, wantSignedHeic)
	}
}

func TestParseBookDetailKeepPublishFields(t *testing.T) {
	// 2026-12-26 匿名实测形状：连载书 keep_publish_days/last_publish_time
	// 为数字串，creation_status=1；完结书 keep_publish_days="0"。
	d, err := ParseBookDetail([]byte(`{"code":0,"data":{"book_id":"7346057588347259929",` +
		`"creation_status":"1","serial_count":"2137","keep_publish_days":"1018",` +
		`"last_publish_time":"1798214550","abstract":"简介","sub_abstract":"短简介"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if d.KeepPublishDays != 1018 || d.LastPublishTime != 1798214550 || d.CreationStatus != 1 || d.SerialCount != 2137 {
		t.Fatalf("detail = %+v", d)
	}
}

func TestParseBookDirectoryDropsPerChapterCatalog(t *testing.T) {
	// 《序列：吃神者》实测：catalog_data 是逐章条目而非分卷。
	dir, err := ParseBookDirectory([]byte(`{"code":0,"data":{"book_info":{"book_id":"1234567890"},` +
		`"item_data_list":[{"item_id":"1111","title":"第1章","volume_name":"第一卷：默认","chapter_word_number":3031,"first_pass_time":1710387544}],` +
		`"catalog_data":[{"catalog_id":"1111","catalog_title":"第1章","item_id":"1111"},` +
		`{"catalog_id":"9001","catalog_title":"上卷","item_id":"1111,1112"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(dir.Volumes) != 1 || dir.Volumes[0].Title != "上卷" {
		t.Fatalf("volumes = %+v", dir.Volumes)
	}
	if dir.Chapters[0].VolumeName != "第一卷：默认" || dir.Chapters[0].WordNumber != 3031 || dir.Chapters[0].FirstPassTime != 1710387544 {
		t.Fatalf("chapter = %+v", dir.Chapters[0])
	}
}

func TestParseChapterSummaries(t *testing.T) {
	items, err := ParseChapterSummaries([]byte(`{"code":0,"message":"SUCCESS","data":{"summary_item_data":[` +
		`{"item_id":"2222","summary":"乙摘要","is_review":true},` +
		`{"item_id":"1111","summary":"甲摘要","is_review":false},{"item_id":"","summary":"丢"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ItemID != "2222" || !items[0].IsReview || items[1].Summary != "甲摘要" {
		t.Fatalf("items = %+v", items)
	}
	if _, err := ParseChapterSummaries([]byte(`{"code":101003,"message":"bad"}`)); err == nil {
		t.Fatal("non-zero code must error")
	}
}
