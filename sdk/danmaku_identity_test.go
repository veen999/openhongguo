package sdk_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk"
)

// 主身份落低产采样桶（报量 62 只下发 1 条）时，CommentList 首窗
// 自动优选弹幕专用身份，后续窗/集复用它，不再重复注册。
func TestCommentListSelectsDanmakuIdentity(t *testing.T) {
	registers := 0
	client, _ := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == protocol.PathRegister:
			registers++
			fmt.Fprintf(w, `{"new_user":1,"device_id_str":"71000000000000%02d","install_id_str":"71000000000001%02d"}`, registers, registers)
		case strings.HasPrefix(r.URL.Path, "/novel/commentapi/comment/list/"):
			n := 1
			if r.URL.Query().Get("device_id") != "7100000000000001" {
				n = 10
			}
			var rows strings.Builder
			for i := 0; i < n; i++ {
				if i > 0 {
					rows.WriteString(",")
				}
				fmt.Fprintf(&rows, `{"comment":{"common":{"content":{"text":"dm%d"},"user_info":{"user_id":"1"}},"expand":{"offset_time":%d},"stat":{"digg_count":0}}}`, i, 1000+i)
			}
			fmt.Fprintf(w, `{"code":0,"data":{"data_list":[%s],"common_list_info":{"cursor":"{\"start_offset_time\":0,\"end_offset_time\":30000,\"danmaku_count\":62}","has_more":false},"extra":{"next_query_danmaku_list_time":30000}}}`, rows.String())
		default:
			_, _ = w.Write([]byte(`{"code":0,"data":{}}`))
		}
	}))
	ctx := context.Background()
	page, err := client.CommentList(ctx, "7100000000000201", "7100000000000101", sdk.CommentOptions{DurationMs: 52000})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 10 || page.ReportedCount != 62 {
		t.Fatalf("items=%d reported=%d, want 10/62", len(page.Items), page.ReportedCount)
	}
	if registers != 2 {
		t.Fatalf("registers=%d, want 2 (main + one candidate)", registers)
	}
	// 第二集直接复用弹幕专用身份，不再注册。
	page, err = client.CommentList(ctx, "7100000000000202", "7100000000000101", sdk.CommentOptions{DurationMs: 52000})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 10 || registers != 2 {
		t.Fatalf("second episode items=%d registers=%d, want 10/2", len(page.Items), registers)
	}
}
