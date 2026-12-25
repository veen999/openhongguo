package protocol

import (
	"encoding/json"
	"fmt"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// ParseShareInfo 解析 GET /reading/user/share/info/v1/ 响应。
// 上游 code 非 0 或 data 缺失返回错误，调用方降级本地文案分享，
// 不要把空载荷当成功发出。
func ParseShareInfo(raw []byte) (*model.ShareInfo, error) {
	var doc struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    *struct {
			Text                 string `json:"text"`
			SubText              string `json:"sub_text"`
			ShareURL             string `json:"share_url"`
			ShortURL             string `json:"short_url"`
			DetailOptShareURL    string `json:"detail_opt_share_url"`
			Schema               string `json:"schema"`
			ClipboardText        string `json:"clipboard_text"`
			CopyLinkText         string `json:"copy_link_text"`
			CoverURL             string `json:"cover_url"`
			PosterCoverURL       string `json:"poster_cover_url"`
			VideoCoverURL        string `json:"video_cover_url"`
			ScreenshotURL        string `json:"screenshot_url"`
			PosterWithQRCodeText string `json:"poster_with_qrcode_text"`
			PosterNoQRCodeText   string `json:"poster_no_qrcode_text"`
			WeiboShareText       string `json:"weibo_share_text"`
			UniqueShareID        string `json:"unique_share_id"`
			HasLandingPage       bool   `json:"hongguo_has_landing_page"`
			Status               int    `json:"status"`
			BookInfo             *struct {
				BookID       string `json:"book_id"`
				BookName     string `json:"book_name"`
				BookTitleFmt string `json:"book_title_fmt"`
				Abstract     string `json:"abstract"`
				ThumbURL     string `json:"thumb_url"`
				Author       string `json:"author"`
				Category     string `json:"category"`
				Tags         string `json:"tags"`
				SerialCount  int    `json:"serial_count"`
			} `json:"book_info"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if doc.Code != 0 || doc.Data == nil {
		return nil, fmt.Errorf("share info code=%d message=%s", doc.Code, doc.Message)
	}
	d := doc.Data
	out := &model.ShareInfo{
		Text:                 d.Text,
		SubText:              d.SubText,
		ShareURL:             d.ShareURL,
		ShortURL:             d.ShortURL,
		DetailOptShareURL:    d.DetailOptShareURL,
		Schema:               d.Schema,
		ClipboardText:        d.ClipboardText,
		CopyLinkText:         d.CopyLinkText,
		CoverURL:             d.CoverURL,
		PosterCoverURL:       d.PosterCoverURL,
		VideoCoverURL:        d.VideoCoverURL,
		ScreenshotURL:        d.ScreenshotURL,
		PosterWithQRCodeText: d.PosterWithQRCodeText,
		PosterNoQRCodeText:   d.PosterNoQRCodeText,
		WeiboShareText:       d.WeiboShareText,
		UniqueShareID:        d.UniqueShareID,
		HasLandingPage:       d.HasLandingPage,
		Status:               d.Status,
	}
	if b := d.BookInfo; b != nil {
		out.BookID = b.BookID
		out.BookName = b.BookName
		out.BookTitleFmt = b.BookTitleFmt
		out.BookAbstract = b.Abstract
		out.ThumbURL = b.ThumbURL
		out.Author = b.Author
		out.Category = b.Category
		out.Tags = b.Tags
		out.SerialCount = b.SerialCount
	}
	if out.ShareURL == "" && out.ShortURL == "" && out.ClipboardText == "" {
		return nil, fmt.Errorf("share info empty payload text=%v book=%v status=%d", out.Text != "", out.BookName != "", out.Status)
	}
	return out, nil
}
