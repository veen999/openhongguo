package protocol

import "testing"

func TestParseShareInfoDrama(t *testing.T) {
	raw := []byte(`{"code":0,"message":"success","data":{"text":"免费短剧 | 示例剧","sub_text":"简介","share_url":"https://novelquickapp.com/hongguo/ug/pages/video-detail-share?video_series_id=1","short_url":"https://novelquickapp.com/s/abc/","detail_opt_share_url":"https://novelquickapp.com/s/opt/","schema":"dragon8662://videoDetail?video_series_id=1","clipboard_text":"短剧《示例剧》免费看全集：%s","screenshot_url":"https://example.com/shot.jpg","poster_with_qrcode_text":"扫码看《示例剧》","poster_no_qrcode_text":"免费看《示例剧》","weibo_share_text":"微博分享《示例剧》","hongguo_has_landing_page":true,"book_info":{"book_id":"1","book_name":"示例剧","book_title_fmt":"免费短剧 | %s","abstract":"简介全文","thumb_url":"https://example.com/thumb.jpg","serial_count":76}}}`)
	info, err := ParseShareInfo(raw)
	if err != nil {
		t.Fatal(err)
	}
	if info.ShortURL != "https://novelquickapp.com/s/abc/" || info.BookName != "示例剧" ||
		info.ThumbURL == "" || info.SerialCount != 76 || !info.HasLandingPage {
		t.Fatalf("unexpected %+v", info)
	}
	if info.DetailOptShareURL != "https://novelquickapp.com/s/opt/" ||
		info.ScreenshotURL != "https://example.com/shot.jpg" ||
		info.PosterWithQRCodeText != "扫码看《示例剧》" ||
		info.PosterNoQRCodeText != "免费看《示例剧》" ||
		info.WeiboShareText != "微博分享《示例剧》" {
		t.Fatalf("share fields not parsed: %+v", info)
	}
}

// 小说/有声匿名实测（2026-12-26）：code=0 但 share_url 为空、
// 无 book_info，只回 unique_share_id——必须报错让调用方降级，
// 不能把空载荷当成功。
func TestParseShareInfoNovelAnonymousEmpty(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"share_url":"","unique_share_id":"x","schema":"","dislike_content_type":"novel"},"message":"success"}`)
	if _, err := ParseShareInfo(raw); err == nil {
		t.Fatal("expected error for empty novel payload")
	}
}
