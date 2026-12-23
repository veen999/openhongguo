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
