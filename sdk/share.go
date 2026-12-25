package sdk

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// ShareType 是官方 ShareType 枚举值（share/info 的 share_type）。
const (
	ShareTypeBook  = 0 // 小说
	ShareTypeAudio = 1 // 有声书
	ShareTypeVideo = 7 // 短剧
)

// ShareInfoOptions 是 ShareInfo 的请求参数，口径对齐官方
// Java 层构造（参考实现，未复制代码）：
//   - 小说/有声：ShareType + GroupID=book_id 即可，官方不带
//     entrance；有声另可带 ToneID。
//   - 短剧：ShareTypeVideo + GroupID=series_id，另带 AlbumID、
//     CurrentChapterID=当前集 episode_id、FirstChapterID=首集
//     episode_id、Entrance（如 video_detail_share_button /
//     video_player_share_button）、ShareTimestamp。
type ShareInfoOptions struct {
	ShareType        int    `json:"share_type"`
	GroupID          string `json:"group_id"`
	AlbumID          string `json:"album_id,omitempty"`
	CurrentChapterID string `json:"current_chapter_id,omitempty"`
	FirstChapterID   string `json:"first_chapter_id,omitempty"`
	Entrance         string `json:"entrance,omitempty"`
	ToneID           int64  `json:"tone_id,omitempty"`
	ShareTimestamp   int64  `json:"share_timestamp,omitempty"`
	ShareChannel     string `json:"share_channel,omitempty"`
	OnlyShareStatus  *bool  `json:"only_share_status,omitempty"`
	ItemID           string `json:"item_id,omitempty"`
	// VideoType 对齐官方 VideoDetailVideoType：0 Default、1 PUGC。
	// 官方短剧分享恒带（非 PUGC 为 0），故用指针区分未传与 0。
	VideoType *int `json:"video_type,omitempty"`
}

// ShareInfo 取官方分享载荷：GET /reading/user/share/info/v1/
// （share_type + group_id 为核）。服务端现生成 share_url /
// short_url（zlink 短链形态）/ clipboard_text / cover /
// book_info，详情接口本身不下发这些。匿名身份走与小说详情
// 相同的签名 GET；失败不应累计主身份异常（noncritical guard），
// 调用方降级本地文案+封面分享。
func (c *Client) ShareInfo(ctx context.Context, opts ShareInfoOptions) (*model.ShareInfo, error) {
	return withNoncriticalIdentityGuard(ctx, c, func(ctx context.Context) (*model.ShareInfo, error) {
		if !validID(opts.GroupID) {
			return nil, fmt.Errorf("invalid group ID")
		}
		start := c.clock()
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		pairs := [][2]string{
			{"share_type", strconv.Itoa(opts.ShareType)},
			{"group_id", opts.GroupID},
		}
		if opts.AlbumID != "" {
			pairs = append(pairs, [2]string{"album_id", opts.AlbumID})
		}
		if opts.CurrentChapterID != "" {
			pairs = append(pairs, [2]string{"current_chapter_id", opts.CurrentChapterID})
		}
		if opts.FirstChapterID != "" {
			pairs = append(pairs, [2]string{"first_chapter_id", opts.FirstChapterID})
		}
		if opts.Entrance != "" {
			pairs = append(pairs, [2]string{"entrance", opts.Entrance})
		}
		if opts.ToneID != 0 {
			pairs = append(pairs, [2]string{"tone_id", strconv.FormatInt(opts.ToneID, 10)})
		}
		ts := opts.ShareTimestamp
		if ts == 0 && opts.ShareType == ShareTypeVideo {
			ts = time.Now().UnixMilli()
		}
		if ts != 0 {
			pairs = append(pairs, [2]string{"share_timestamp", strconv.FormatInt(ts, 10)})
		}
		if opts.ShareChannel != "" {
			pairs = append(pairs, [2]string{"share_channel", opts.ShareChannel})
		}
		if opts.OnlyShareStatus != nil {
			pairs = append(pairs, [2]string{"only_share_status", strconv.FormatBool(*opts.OnlyShareStatus)})
		}
		if opts.ItemID != "" {
			pairs = append(pairs, [2]string{"item_id", opts.ItemID})
		}
		if opts.VideoType != nil {
			pairs = append(pairs, [2]string{"video_type", strconv.Itoa(*opts.VideoType)})
		}
		raw, err := c.novelGET(ctx, p, protocol.PathShareInfo, pairs)
		if err != nil {
			c.novelLogf("share_info type=%d group=%s err=%v cost_ms=%d",
				opts.ShareType, opts.GroupID, err, c.clock().Sub(start).Milliseconds())
			return nil, err
		}
		info, err := protocol.ParseShareInfo(raw)
		if err != nil {
			c.novelLogf("share_info type=%d group=%s parse_err=%v cost_ms=%d",
				opts.ShareType, opts.GroupID, err, c.clock().Sub(start).Milliseconds())
			return nil, err
		}
		// 只记命中形态，不记 URL/文案原文。
		c.novelLogf("share_info type=%d group=%s share_url=%v short_url=%v clipboard=%v thumb=%v cost_ms=%d",
			opts.ShareType, opts.GroupID, info.ShareURL != "", info.ShortURL != "",
			info.ClipboardText != "", info.ThumbURL != "", c.clock().Sub(start).Milliseconds())
		return info, nil
	})
}
