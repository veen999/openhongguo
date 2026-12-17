package sdk

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// 相对产量口径以 2026-12-18 沙箱实测数字为据（见 danmaku_yield.go）：
// 低档首窗几十条也必须触发，高档不得误触发，边际候选不锁死。
func TestDanmakuYieldThresholdsFromProbe(t *testing.T) {
	cases := []struct {
		reported, first int
		durationMs      int64
		low, veryLow    bool
	}{
		{1015, 11, 57_000, true, true},    // 低档整集 11
		{1015, 22, 57_000, true, true},    // 中低档整集 22
		{1015, 36, 57_000, true, false},   // 中档：触发搜索但非极低
		{1015, 48, 57_000, true, false},   // 高档下沿仍可一试
		{1015, 159, 57_000, false, false}, // 顶档不触发
		{5615, 52, 149_000, true, true},   // 长集低档首窗 52（旧阈值永不触发）
		{5615, 174, 149_000, false, false},
		{348, 10, 45_000, true, true},
		{348, 27, 45_000, false, false},
		{348, 87, 45_000, false, false},
		{93, 4, 64_000, true, false},
		{93, 9, 64_000, false, false},
		{1034, 26, 82_000, true, false}, // 首窗占大头、整集仅 27
		{62, 1, 52_000, true, true},     // 2026-12-16 极端形态保留
		{29, 0, 52_000, false, false},   // 报量太小不搜索
	}
	for _, tc := range cases {
		if got := danmakuLowYield(tc.reported, tc.first, tc.durationMs); got != tc.low {
			t.Errorf("lowYield(%d,%d,%d)=%v want %v", tc.reported, tc.first, tc.durationMs, got, tc.low)
		}
		if got := danmakuVeryLowYield(tc.reported, tc.first, tc.durationMs); got != tc.veryLow {
			t.Errorf("veryLowYield(%d,%d,%d)=%v want %v", tc.reported, tc.first, tc.durationMs, got, tc.veryLow)
		}
	}
	if danmakuCandidateGoodEnough(12, 11, 1015, 57_000) {
		t.Error("candidate 12 vs baseline 11 must not count as high yield")
	}
	if !danmakuCandidateGoodEnough(159, 11, 1015, 57_000) || !danmakuCandidateGoodEnough(10, 1, 62, 52_000) {
		t.Error("candidate >=2x baseline (and >=6, not low yield) must stop search")
	}
	if danmakuCandidateGoodEnough(22, 10, 1015, 57_000) {
		t.Error("mid-tier candidate 22 vs baseline 10 is still low yield, must keep searching")
	}
	if danmakuPersistWorthwhile(11, 11) || !danmakuPersistWorthwhile(12, 11) || !danmakuPersistWorthwhile(62, 55) {
		t.Error("persist must keep any best candidate above baseline (re-search replaces it later)")
	}
}

// danmakuWindowJSON 造一个首窗响应：n 条、报量 reported。
func danmakuWindowJSON(n, reported int) string {
	var rows strings.Builder
	for i := 0; i < n; i++ {
		if i > 0 {
			rows.WriteString(",")
		}
		fmt.Fprintf(&rows, `{"comment":{"common":{"content":{"text":"dm%d"},"user_info":{"user_id":"1"}},"expand":{"offset_time":%d},"stat":{"digg_count":0}}}`, i, 1000+i)
	}
	return fmt.Sprintf(`{"code":0,"data":{"data_list":[%s],"common_list_info":{"cursor":"{\"start_offset_time\":0,\"end_offset_time\":60000,\"danmaku_count\":%d}","has_more":false},"extra":{"next_query_danmaku_list_time":60000}}}`,
		rows.String(), reported)
}

// yieldTestClient 按 device_id 分发首窗条数：counts 未命中用 def。
func yieldTestClient(t *testing.T, store *identityTestStore, now time.Time,
	counts map[string]int, def, reported int, registers *atomic.Int32) *Client {
	t.Helper()
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			switch {
			case strings.Contains(req.URL, "device_register"):
				n := registers.Add(1)
				return &Response{StatusCode: 200, Headers: map[string]string{},
					Body: []byte(fmt.Sprintf(`{"device_id_str":"71000000000000%02d","install_id_str":"71000000000001%02d"}`, 90+n, 90+n))}, nil
			case strings.Contains(req.URL, "/novel/commentapi/comment/list/"):
				n := def
				for id, cnt := range counts {
					if strings.Contains(req.URL, "device_id="+id) {
						n = cnt
					}
				}
				return &Response{StatusCode: 200, Headers: map[string]string{},
					Body: []byte(danmakuWindowJSON(n, reported))}, nil
			default:
				return jsonResponse(200, map[string]any{"code": 0}), nil
			}
		}},
		ProfileStore: store,
		Clock:        func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// 主身份低档（报量 1015 首窗 11，旧阈值永不触发）现在触发优选，
// 候选 159 持久化为专用身份。
func TestCommentWindowRelativeLowYieldSelectsDanmakuIdentity(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000).UTC()
	p := legacyProfile()
	p.State = &IdentityState{}
	store := &identityTestStore{p: cloneProfile(p)}
	var registers atomic.Int32
	c := yieldTestClient(t, store, now, map[string]int{"111222333": 11}, 159, 1015, &registers)
	res, err := c.commentWindow(context.Background(), p, "7100000000000201", "7100000000000101",
		CommentOptions{DurationMs: 57_000})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 159 {
		t.Fatalf("items=%d want candidate window 159", len(res.Items))
	}
	if registers.Load() != 1 {
		t.Fatalf("registers=%d want 1 candidate", registers.Load())
	}
	if store.p.State.DanmakuProfile == nil || store.p.State.DanmakuProfile.DeviceID != "7100000000000091" {
		t.Fatalf("danmaku profile not persisted: %+v", store.p.State.DanmakuProfile)
	}
}

// 候选只比主身份多 1 条（12 对 11）：不算高产、不停搜（试到预算
// 上限），本集返回 12 条窗但不持久化锁死。
func TestCommentWindowMarginalCandidateNotPersisted(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000).UTC()
	p := legacyProfile()
	p.State = &IdentityState{}
	store := &identityTestStore{p: cloneProfile(p)}
	var registers atomic.Int32
	c := yieldTestClient(t, store, now, map[string]int{"111222333": 11}, 12, 1015, &registers)
	res, err := c.commentWindow(context.Background(), p, "7100000000000201", "7100000000000101",
		CommentOptions{DurationMs: 57_000})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 12 {
		t.Fatalf("items=%d want best candidate window 12", len(res.Items))
	}
	if registers.Load() != registrationHourlyCap {
		t.Fatalf("registers=%d want budget cap %d tries", registers.Load(), registrationHourlyCap)
	}
	if store.p.State.DanmakuProfile != nil {
		t.Fatalf("marginal candidate persisted: %+v", store.p.State.DanmakuProfile)
	}
}

// 专用身份已不如主身份（11 对 48，冷却已过）：复核清掉旧专用
// 身份并重跑优选，候选 159 成为新专用身份。
func TestCommentWindowRevalidatesStaleDanmakuIdentity(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000).UTC()
	p := legacyProfile()
	dp := legacyProfile()
	dp.DeviceID, dp.InstallID, dp.CDID = "222333444", "555666777", "cdid-dp"
	p.State = &IdentityState{
		DanmakuProfile:  dp,
		DanmakuSearchAt: now.Add(-25 * time.Hour).UnixMilli(),
	}
	store := &identityTestStore{p: cloneProfile(p)}
	var registers atomic.Int32
	c := yieldTestClient(t, store, now,
		map[string]int{"222333444": 11, "111222333": 48}, 159, 1015, &registers)
	res, err := c.commentWindow(context.Background(), p, "7100000000000201", "7100000000000101",
		CommentOptions{DurationMs: 57_000})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 159 {
		t.Fatalf("items=%d want new candidate window 159", len(res.Items))
	}
	if store.p.State.DanmakuProfile == nil || store.p.State.DanmakuProfile.DeviceID != "7100000000000091" {
		t.Fatalf("stale danmaku profile not replaced: %+v", store.p.State.DanmakuProfile)
	}
}

// 专用身份低产但仍优于主身份（36 对 11）：保留专用身份、不烧
// 候选注册，只把下次复核推后一个冷却期。
func TestCommentWindowKeepsDanmakuIdentityStillBest(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000).UTC()
	p := legacyProfile()
	dp := legacyProfile()
	dp.DeviceID, dp.InstallID, dp.CDID = "222333444", "555666777", "cdid-dp"
	p.State = &IdentityState{
		DanmakuProfile:  dp,
		DanmakuSearchAt: now.Add(-25 * time.Hour).UnixMilli(),
	}
	store := &identityTestStore{p: cloneProfile(p)}
	var registers atomic.Int32
	c := yieldTestClient(t, store, now,
		map[string]int{"222333444": 36, "111222333": 11}, 159, 1015, &registers)
	res, err := c.commentWindow(context.Background(), p, "7100000000000201", "7100000000000101",
		CommentOptions{DurationMs: 57_000})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 36 || registers.Load() != 0 {
		t.Fatalf("items=%d registers=%d want 36/0", len(res.Items), registers.Load())
	}
	if store.p.State.DanmakuProfile == nil || store.p.State.DanmakuProfile.DeviceID != "222333444" {
		t.Fatalf("danmaku profile must be kept: %+v", store.p.State.DanmakuProfile)
	}
	if store.p.State.DanmakuSearchAt != now.UnixMilli() {
		t.Fatalf("searchAt=%d want bumped to now", store.p.State.DanmakuSearchAt)
	}
}
