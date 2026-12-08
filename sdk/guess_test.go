package sdk_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
)

// TestGuessYouLikeTimeout 用每请求 20s 的慢服务端验证 GuessYouLike 的总预算：
// 无总预算时注册 20s + plan 20s + 批量详情 20s = 约 60s 才成功返回；
// 有 30s 总预算时，调用应在约 30s 时因 ctx 到期返回错误。App 的续拉
// 骨架只在调用在途时显示，没有总预算，一次续拉能在手机上拖几分钟
// （2026-12-08 用户录屏：骨架 00:02→00:17 一直不消）。
func TestGuessYouLikeTimeout(t *testing.T) {
	register := fixture(t, "register-response.json")
	batch := fixture(t, "series-batch.json")
	planGuess := []byte(`{"code":0,"data":[{"show_type":506,"cell_name":"猜你喜欢","cell_data":[{"show_type":507,"video_data":[{"series_id":"7707978318166903833","title":"剧A","cover":"https://x/1.heic","rec_text":"100万热度","score":"8.1","episode_cnt":50,"category_schema":"玄幻/系统","content_type":1004,"vertical":true}]}]}]}`)
	client, _ := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(20 * time.Second)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == protocol.PathRegister:
			_, _ = w.Write(register)
		case strings.Contains(r.URL.Path, "/reading/bookapi/plan/"):
			_, _ = w.Write(planGuess)
		case r.URL.Path == protocol.PathSeriesBatch:
			_, _ = w.Write(batch)
		default:
			http.NotFound(w, r)
		}
	}))
	start := time.Now()
	_, err := client.GuessYouLike(context.Background(), "7707978318166903833")
	elapsed := time.Since(start)
	if err == nil {
		t.Fatalf("GuessYouLike err = nil, want deadline error; elapsed=%s", elapsed)
	}
	t.Logf("GuessYouLike err=%v elapsed=%s", err, elapsed)
	if elapsed < 25*time.Second || elapsed > 45*time.Second {
		t.Errorf("elapsed=%s, want ~30s (total budget), not ~60s (unbounded chain)", elapsed)
	}
}
