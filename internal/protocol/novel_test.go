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
