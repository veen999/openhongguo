package sdk_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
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

// guessHandler 是猜你喜欢会话测试的假服务端（官方线程）：plan
// 首屏回剧 A（顶层 session_id=s0、next_offset=0，506 格
// has_more=false、next_offset=6——2026-12-10 用户锚点实测形状：
// 格 has_more=false 只是同题材池尽，扩池内容在 offset=6 之后）；
// cell/change 按 offset 出新——offset=6 回 B（next_offset=12），
// offset=12 回 C 并 has_more=false；failFirstCC 时首轮
// cell/change 报 110001。
type guessHandler struct {
	mu          sync.Mutex
	planCalls   int
	ccCalls     int
	ccQueries   []url.Values
	failFirstCC bool
	// failOffset/failTimes：指定 offset 的 cell/change 前
	// failTimes 次报 110001（模拟服务端 session 失效）。
	failOffset string
	failTimes  int
	// stall：offset=6 的 cell/change 回剧 B 但 next_offset 停在
	// 6 不前进（has_more 仍真）。
	stall bool
}

func (g *guessHandler) handler(t *testing.T) http.Handler {
	register := fixture(t, "register-response.json")
	batch := fixture(t, "series-batch.json")
	plan := []byte(`{"code":0,"session_id":"s0","next_offset":0,"has_more":true,"data":[{"show_type":506,"cell_id_str":"6975711477277655048","has_more":false,"next_offset":6,"cell_data":[{"show_type":507,"video_data":[{"series_id":"7100000000000101","title":"剧A","cover":"https://x/a.heic"}]},{"show_type":557,"post_data":[{"post_id":7716695187505840664,"post_type":22,"title":"帖子","cover_url":"https://x/cover.heic","content":"{\"materials\":[{\"type\":\"series_card_id\",\"data\":{\"series_card_id\":\"7100000000000101\"}}],\"skeleton\":{\"data\":\"<h1>帖子</h1><p>正文</p><cc_material_0 data-type=\\\"series_card_id\\\" />\"}}"}]}]}]}`)
	cc := func(id, title, nextOffset string, hasMore bool) []byte {
		return []byte(`{"code":0,"data":{"session_id":"s1","next_offset":` + nextOffset + `,"has_more":` + map[bool]string{true: "true", false: "false"}[hasMore] + `,"cell_view":{"cell_data":[{"show_type":507,"video_data":[{"series_id":"` + id + `","title":"` + title + `","cover":"https://x/c.heic"}]}]}}}`)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		defer g.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == protocol.PathRegister:
			_, _ = w.Write(register)
		case strings.Contains(r.URL.Path, "/reading/bookapi/plan/"):
			g.planCalls++
			_, _ = w.Write(plan)
		case strings.Contains(r.URL.Path, "/reading/bookapi/bookmall/cell/change/"):
			g.ccCalls++
			g.ccQueries = append(g.ccQueries, r.URL.Query())
			if g.failFirstCC && g.ccCalls == 1 {
				_, _ = w.Write([]byte(`{"code":110001,"message":"device rejected"}`))
				return
			}
			if g.failTimes > 0 && r.URL.Query().Get("offset") == g.failOffset {
				g.failTimes--
				_, _ = w.Write([]byte(`{"code":110001,"message":"device rejected"}`))
				return
			}
			if g.stall && r.URL.Query().Get("offset") == "6" {
				_, _ = w.Write(cc("7100000000000102", "剧B", "6", true))
				return
			}
			switch r.URL.Query().Get("offset") {
			case "6":
				_, _ = w.Write(cc("7100000000000102", "剧B", "12", true))
			case "12":
				_, _ = w.Write(cc("7100000000000103", "剧C", "18", false))
			default:
				_, _ = w.Write(cc("7100000000000101", "剧A", "6", true))
			}
		case r.URL.Path == protocol.PathSeriesBatch:
			_, _ = w.Write(batch)
		default:
			http.NotFound(w, r)
		}
	})
}

// TestGuessYouLikeOfficialThread 官方线程：首轮 cell/change 带
// plan 顶层 session_id + offset=506 格 next_offset + extra_params、
// 无 filter_ids（plan 格 has_more=false 也照拉，扩池内容在格
// next_offset 之后）；续拉 offset/session_id 按上一轮
// next_offset/session_id 推进；has_more=false 后再调直接回空、
// 不再发请求（2026-12-08 反编译 zr3.f0 + 2026-12-10 锚点探针：
// plan 4 部 has_more=false，offset=6 续拉到 118 部）。
func TestGuessYouLikeOfficialThread(t *testing.T) {
	g := &guessHandler{}
	client, _ := testClient(t, g.handler(t))
	ctx := context.Background()
	first, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Dramas) != 2 || first.Dramas[0].SeriesID != "7100000000000101" || first.Dramas[1].SeriesID != "7100000000000102" {
		t.Fatalf("first dramas = %+v, want [A B] (plan + cc at cell next_offset despite cell has_more=false)", first.Dramas)
	}
	if !first.HasMore {
		t.Errorf("first HasMore = false, want true (cc has_more)")
	}
	// 成员剧分类来自批量详情 secondary_infos 的 data_type=3 行
	// （fixture 里是「古装」），零额外请求。
	if len(first.Posts) != 1 || len(first.Posts[0].Members) != 1 {
		t.Fatalf("first posts = %+v, want 1 post with 1 member", first.Posts)
	}
	if got := first.Posts[0].Members[0].Category; got != "古装" {
		t.Errorf("member category = %q, want 古装 (secondary_infos data_type=3)", got)
	}
	second, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Dramas) != 1 || second.Dramas[0].SeriesID != "7100000000000103" {
		t.Fatalf("second dramas = %+v, want [C]", second.Dramas)
	}
	if second.HasMore {
		t.Errorf("second HasMore = true, want false (cc has_more=false)")
	}
	third, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatal(err)
	}
	if len(third.Dramas) != 0 || third.HasMore {
		t.Fatalf("third = %+v, want empty + HasMore=false after has_more=false", third)
	}
	if g.planCalls != 1 || g.ccCalls != 2 {
		t.Fatalf("planCalls=%d ccCalls=%d, want 1/2 (no request after has_more=false)", g.planCalls, g.ccCalls)
	}
	q0 := g.ccQueries[0]
	if q0.Get("session_id") != "s0" || q0.Get("offset") != "6" {
		t.Errorf("first cc session/offset = %q/%q, want s0/6 (plan session, cell next_offset)", q0.Get("session_id"), q0.Get("offset"))
	}
	if q0.Get("extra_params") != `{"show_double_col":"1","with_other_genre":"1"}` {
		t.Errorf("first cc extra_params = %q", q0.Get("extra_params"))
	}
	if _, ok := q0["filter_ids"]; ok {
		t.Errorf("first cc must not carry filter_ids, got %q", q0.Get("filter_ids"))
	}
	if q0.Get("limit") != "10" || q0.Get("client_req_type") != "2" || q0.Get("related_book_id") != "7707978318166903833" {
		t.Errorf("first cc limit/client_req_type/related = %q/%q/%q", q0.Get("limit"), q0.Get("client_req_type"), q0.Get("related_book_id"))
	}
	q1 := g.ccQueries[1]
	if q1.Get("session_id") != "s1" || q1.Get("offset") != "12" {
		t.Errorf("second cc session/offset = %q/%q, want s1/12", q1.Get("session_id"), q1.Get("offset"))
	}
}

// TestGuessYouLikeFirstCCFailureKeepsPlan 首轮 cell/change 被拒
// （110001）时不能把已成功的 plan 首批一起丢掉：先返回 plan
// 短剧并建会话，续拉再重试 cell/change 出新。
func TestGuessYouLikeFirstCCFailureKeepsPlan(t *testing.T) {
	g := &guessHandler{failFirstCC: true}
	client, _ := testClient(t, g.handler(t))
	ctx := context.Background()
	first, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatalf("first err = %v, want plan-only success", err)
	}
	if len(first.Dramas) != 1 || first.Dramas[0].SeriesID != "7100000000000101" {
		t.Fatalf("first dramas = %+v, want [A]", first.Dramas)
	}
	// 续拉原样重试 offset=6（格 next_offset）：出 B。
	second, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Dramas) != 1 || second.Dramas[0].SeriesID != "7100000000000102" {
		t.Fatalf("second dramas = %+v, want [B] (retry at cell next_offset)", second.Dramas)
	}
	if g.planCalls != 1 || g.ccCalls != 2 {
		t.Fatalf("planCalls=%d ccCalls=%d, want 1/2", g.planCalls, g.ccCalls)
	}
}

// TestGuessYouLikeIdentityChangeRestartsSession 用户手动重置身份后旧会话
// （cell/session/offset/seen）作废：下一次调用重走 plan 建新
// 会话，而不是拿旧线程在新身份下续拉只回重复批。
func TestGuessYouLikeIdentityChangeRestartsSession(t *testing.T) {
	g := &guessHandler{}
	client, _ := testClient(t, g.handler(t))
	ctx := context.Background()
	if _, err := client.GuessYouLike(ctx, "7707978318166903833"); err != nil {
		t.Fatal(err)
	}
	if err := client.ResetDevice(ctx); err != nil {
		t.Fatal(err)
	}
	again, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatal(err)
	}
	if g.planCalls != 2 {
		t.Fatalf("planCalls = %d, want 2 (identity change re-plans)", g.planCalls)
	}
	if len(again.Dramas) != 2 {
		t.Fatalf("again dramas = %d, want 2 (fresh plan A + cc B)", len(again.Dramas))
	}
}

// TestGuessYouLikeContinuationFailureRebuildsSession 续拉连续
// 失败 2 次判定服务端 session 失效：第二次失败的同一次调用内
// 同身份重走 plan 重建，保留 seen/seenPosts（剧 A 与帖子不
// 重复返回），之后续拉正常出新，不再无限重试同一 offset。
func TestGuessYouLikeContinuationFailureRebuildsSession(t *testing.T) {
	g := &guessHandler{failOffset: "12", failTimes: 2}
	client, _ := testClient(t, g.handler(t))
	ctx := context.Background()
	first, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Dramas) != 2 || len(first.Posts) != 1 {
		t.Fatalf("first = %+v, want dramas A+B + 1 post", first)
	}
	// 第一次续拉失败原样报错（瞬时抖动先原样重试一轮）。
	if _, err := client.GuessYouLike(ctx, "7707978318166903833"); err == nil {
		t.Fatal("second err = nil, want continuation failure surfaced once")
	}
	if g.planCalls != 1 {
		t.Fatalf("planCalls = %d, want 1 before threshold", g.planCalls)
	}
	// 第二次续拉失败达阈值：同一次调用内重建。重建轮 plan 回
	// 剧 A + 同一帖子、cc 回剧 A，全部被 seen/seenPosts 拦掉，
	// 返回空但成功，且线程已推进。
	third, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatalf("third err = %v, want rebuild success in same call", err)
	}
	if len(third.Dramas) != 0 || len(third.Posts) != 0 {
		t.Fatalf("third = %+v, want empty (seen dramas/posts not repeated)", third)
	}
	if g.planCalls != 2 {
		t.Fatalf("planCalls = %d, want 2 (session rebuilt via plan)", g.planCalls)
	}
	// 重建后续拉正常出新剧 C。
	fourth, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatal(err)
	}
	if len(fourth.Dramas) != 1 || fourth.Dramas[0].SeriesID != "7100000000000103" {
		t.Fatalf("fourth dramas = %+v, want [C] after rebuild", fourth.Dramas)
	}
}

// TestGuessYouLikeStalledOffsetRebuildsSession offset 不前进
// （has_more 仍真）连续 2 次后下一轮重建会话，保留 seen 去重，
// 不再原样重复同一批。
func TestGuessYouLikeStalledOffsetRebuildsSession(t *testing.T) {
	g := &guessHandler{stall: true}
	client, _ := testClient(t, g.handler(t))
	ctx := context.Background()
	// 首轮 offset=6 回剧 B 但 next_offset 停在 6：本轮内容照常返回。
	first, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Dramas) != 2 {
		t.Fatalf("first dramas = %+v, want [A B]", first.Dramas)
	}
	// 再拉同一 offset 又回剧 B（seen 拦掉 = 0 新），第二次
	// 不前进达阈值，标记重建。
	second, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Dramas) != 0 {
		t.Fatalf("second dramas = %+v, want empty (stalled repeat deduped)", second.Dramas)
	}
	if g.planCalls != 1 {
		t.Fatalf("planCalls = %d, want 1 before rebuild round", g.planCalls)
	}
	// 下一轮重走 plan 重建：剧 A/B/帖子已见不重复返回。
	third, err := client.GuessYouLike(ctx, "7707978318166903833")
	if err != nil {
		t.Fatal(err)
	}
	if g.planCalls != 2 {
		t.Fatalf("planCalls = %d, want 2 (stalled session rebuilt)", g.planCalls)
	}
	if len(third.Dramas) != 0 || len(third.Posts) != 0 {
		t.Fatalf("third = %+v, want empty (seen not repeated after rebuild)", third)
	}
}
