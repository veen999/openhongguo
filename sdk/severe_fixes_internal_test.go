package sdk

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// 弹幕合并只动弹幕字段：guestMu 下重载最新档案，合并不得覆盖
// 并发写入的通道首选/令牌；主身份已变时放弃合并。
func TestDanmakuMergeOnlyDanmakuFieldsUnderGuestMu(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000).UTC()
	p := legacyProfile()
	p.State = &IdentityState{ChannelPreferred: channelDocV5}
	store := &identityTestStore{p: p}
	c, err := NewClient(Options{
		Transport:    remoteStubTransport{handler: func(req *Request) (*Response, error) { return jsonResponse(200, map[string]any{"code": 0}), nil }},
		ProfileStore: store, Clock: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	// 模拟并发写入：首选与令牌已更新到最新档案。
	latest := cloneProfile(store.p)
	latest.DeviceToken = "token-new"
	latest.State.ChannelPreferred = channelTabMulti
	store.p = latest

	dm := legacyProfile()
	dm.DeviceID, dm.InstallID = "222333444", "555666777"
	if !c.mergeDanmakuFields(context.Background(), identityKey(p), dm, now.UnixMilli()) {
		t.Fatal("merge should succeed for same main identity")
	}
	if store.p.DeviceToken != "token-new" || store.p.State.ChannelPreferred != channelTabMulti {
		t.Fatalf("merge clobbered concurrent fields: token=%q pref=%q", store.p.DeviceToken, store.p.State.ChannelPreferred)
	}
	if store.p.State.DanmakuProfile == nil || store.p.State.DanmakuProfile.DeviceID != "222333444" ||
		store.p.State.DanmakuSearchAt != now.UnixMilli() {
		t.Fatalf("danmaku fields not merged: %+v", store.p.State)
	}
	// 主身份已变：放弃合并，不覆盖新档案。
	if c.mergeDanmakuFields(context.Background(), "old/identity/key", dm, now.UnixMilli()+1) {
		t.Fatal("merge must abort when main identity changed")
	}
	if store.p.State.DanmakuSearchAt != now.UnixMilli() {
		t.Fatal("aborted merge must not write")
	}
}

// 弹幕候选注册走独立预算：主身份账本满不挡候选，候选自己
// 的小时上限满才停搜，且不往主身份账本记账。
func TestDanmakuRegistrationBudget(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000).UTC()
	p := legacyProfile()
	p.State = &IdentityState{RegistrationAttempts: []int64{
		now.Add(-time.Minute).UnixMilli(), now.Add(-2 * time.Minute).UnixMilli(),
		now.Add(-3 * time.Minute).UnixMilli(),
	}}
	store := &identityTestStore{p: p}
	var registers atomic.Int32
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			if strings.Contains(req.URL, "device_register") {
				registers.Add(1)
			}
			return jsonResponse(200, map[string]any{"code": 0}), nil
		}},
		ProfileStore: store, Clock: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	key := identityKey(p)
	for i := 0; i < danmakuCandidateHourlyCap; i++ {
		if !c.reserveDanmakuRegistration(context.Background(), key) {
			t.Fatalf("candidate %d within separate cap should be allowed despite full main ledger", i)
		}
	}
	if len(store.p.State.RegistrationAttempts) != registrationHourlyCap {
		t.Fatalf("main attempts = %d, want untouched %d", len(store.p.State.RegistrationAttempts), registrationHourlyCap)
	}
	if len(store.p.State.DanmakuRegistrationAttempts) != danmakuCandidateHourlyCap {
		t.Fatalf("danmaku attempts = %d, want cap %d recorded", len(store.p.State.DanmakuRegistrationAttempts), danmakuCandidateHourlyCap)
	}
	if c.reserveDanmakuRegistration(context.Background(), key) {
		t.Fatal("danmaku budget exhausted: reserve must refuse")
	}
	// 预算满时整场搜索不注册任何候选，返回已有低产窗。
	best := &protocol.CommentListResult{ReportedCount: 62, Items: make([]model.CommentItem, 1)}
	res, err := c.searchDanmakuIdentity(context.Background(), p, "7100000000000201", "7100000000000101",
		CommentOptions{DurationMs: 52000}, best)
	if err != nil || res != best {
		t.Fatalf("search res=%v err=%v, want best window", res, err)
	}
	if registers.Load() != 0 {
		t.Fatalf("registers = %d, want 0 when budget exhausted", registers.Load())
	}
}

// 自动轮换单飞：同一代际并发两路轮换，只注册一台新身份。
func TestRotationSingleFlightByGeneration(t *testing.T) {
	s := &rotationServer{emptyFor: 99}
	client := rotationClient(t, s, nil)
	if _, err := client.ensureGuest(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.registers != 1 {
		t.Fatalf("registers = %d, want 1 initial", s.registers)
	}
	gen := client.identityGeneration()
	var wg sync.WaitGroup
	dids := make([]bool, 2)
	for i := range dids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			budget := time.Second
			did, err := client.rotateIdentityBudget(context.Background(), &budget, gen)
			if err != nil {
				t.Errorf("rotate: %v", err)
			}
			dids[i] = did
		}()
	}
	wg.Wait()
	if dids[0] == dids[1] {
		t.Fatalf("dids = %v, want exactly one rotation", dids)
	}
	if s.registers != 2 {
		t.Fatalf("registers = %d, want 2 (single-flight)", s.registers)
	}
}

// 代际栅栏：旧身份的通道健康/本地判定/异常计数不落到新身份。
func TestGenerationFenceHealthVerdictAndFailure(t *testing.T) {
	store := &identityTestStore{p: legacyProfile()}
	c, err := NewClient(Options{
		Transport:    remoteStubTransport{handler: func(req *Request) (*Response, error) { return jsonResponse(200, map[string]any{"code": 0}), nil }},
		ProfileStore: store,
	})
	if err != nil {
		t.Fatal(err)
	}
	oldCtx := c.withIdentityGeneration(context.Background())
	oldGen := c.identityGeneration()
	c.identityGen.Add(1) // 模拟途中轮换/重置

	c.noteChannelOutcome(oldCtx, channelTabMulti, &model.Playback{}, nil)
	if pref, _ := c.channels.preferredChannel(c.clock()); pref != "" {
		t.Fatalf("preferred = %q, old identity success must not record", pref)
	}
	c.recordLocalVerdictGen(true, oldGen)
	if v, _ := c.localVerdictFresh(); v != localVerdictUnknown {
		t.Fatalf("verdict = %d, old identity verdict must not record", v)
	}
	if c.noteIdentityFailure(oldCtx, "device_rejected", true) {
		t.Fatal("old identity failure must not prompt/count")
	}
	if store.p.State != nil && store.p.State.IdentityFailureStreak != 0 {
		t.Fatalf("failure streak = %d, want 0", store.p.State.IdentityFailureStreak)
	}
	// 当前代际照常记录。
	c.recordLocalVerdictGen(true, c.identityGeneration())
	if v, fresh := c.localVerdictFresh(); !fresh || v != localVerdictAlive {
		t.Fatalf("verdict = %d fresh=%v, want alive", v, fresh)
	}
}

// ctx force 重签不依赖全局 effSignMode（本地生效时 force 仍重签，
// 且不改全局生效方式）；bypass 无 force 时不重签。
func TestResignForceWithoutEffSwap(t *testing.T) {
	rec := &resignRecorder{}
	c := resignTestClient(t, rec, "local")
	if c.effectiveSigningMode() != SigningModeLocal {
		t.Fatal("precondition: eff must be local")
	}
	if _, err := c.transport.Do(withResignForce(context.Background()), v5Request()); err != nil {
		t.Fatal(err)
	}
	if rec.signCalls != 1 || rec.lastMedusa != "m" {
		t.Fatalf("force sign=%d medusa=%q, want resigned", rec.signCalls, rec.lastMedusa)
	}
	if c.effectiveSigningMode() != SigningModeLocal {
		t.Fatal("force must not swap global effSignMode")
	}
	if _, err := c.transport.Do(withResignBypass(context.Background()), v5Request()); err != nil {
		t.Fatal(err)
	}
	if rec.signCalls != 1 {
		t.Fatalf("bypass sign=%d, want still 1", rec.signCalls)
	}
}

// 信任链定时器跑完重排：长驻进程里节拍不断链。
func TestTrustChainTimerReschedules(t *testing.T) {
	oldInit, oldInterval := trustChainInitialDelay, trustChainInterval
	trustChainInitialDelay, trustChainInterval = 5*time.Millisecond, 10*time.Millisecond
	defer func() { trustChainInitialDelay, trustChainInterval = oldInit, oldInterval }()

	var nowMs atomic.Int64
	nowMs.Store(1_700_000_000_000)
	var alerts atomic.Int32
	p := legacyProfile()
	p.State = &IdentityState{RegisteredAt: nowMs.Load()}
	store := &identityTestStore{p: p}
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			if strings.Contains(req.URL, "app_alert_check") {
				alerts.Add(1)
			}
			return jsonResponse(200, map[string]any{"message": "success"}), nil
		}},
		ProfileStore: store,
		Clock:        func() time.Time { return time.UnixMilli(nowMs.Load()).UTC() },
	})
	if err != nil {
		t.Fatal(err)
	}
	c.guestMu.Lock()
	c.scheduleTrustChainLocked()
	c.guestMu.Unlock()
	defer func() {
		c.guestMu.Lock()
		c.stopTrustChainLocked()
		c.guestMu.Unlock()
	}()
	deadline := time.Now().Add(3 * time.Second)
	for alerts.Load() < 1 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if alerts.Load() < 1 {
		t.Fatal("first trust-chain beat never ran")
	}
	// 推进时钟过 alert 节流，靠重排的下一拍再打一次。
	nowMs.Add(int64(16 * time.Minute / time.Millisecond))
	for alerts.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if alerts.Load() < 2 {
		t.Fatalf("alerts = %d, timer did not reschedule", alerts.Load())
	}
}

// 手动重置保留弹幕专用身份与搜索冷却，并清空播放模型缓存。
func TestResetPreservesDanmakuAndClearsModelCache(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000).UTC()
	p := legacyProfile()
	dm := legacyProfile()
	dm.DeviceID, dm.InstallID = "222333444", "555666777"
	p.State = &IdentityState{DanmakuProfile: dm, DanmakuSearchAt: now.UnixMilli()}
	store := &identityTestStore{p: p}
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			if strings.Contains(req.URL, "device_register") {
				return &Response{StatusCode: 200, Headers: map[string]string{},
					Cookies: map[string]string{"ttreq": "t-new"},
					Body:    []byte(`{"device_id_str":"999888777","install_id_str":"666555444","device_token":"tok-new"}`)}, nil
			}
			return jsonResponse(200, map[string]any{"message": "success"}), nil
		}},
		ProfileStore: store, Clock: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	c.storePlaybackModel("7100000000000201", &model.Playback{
		EpisodeID: "7100000000000201",
		Streams:   []model.Stream{{URL: "https://media.invalid/x.mp4", BackupURLs: []string{"https://media.invalid/b.mp4"}}},
	})
	if c.cachedPlaybackModel("7100000000000201") == nil {
		t.Fatal("precondition: model cached")
	}
	if err := c.ResetDevice(context.Background()); err != nil {
		t.Fatal(err)
	}
	if store.p.DeviceID != "999888777" {
		t.Fatalf("device = %q, want new identity", store.p.DeviceID)
	}
	if store.p.State.DanmakuProfile == nil || store.p.State.DanmakuProfile.DeviceID != "222333444" ||
		store.p.State.DanmakuSearchAt != now.UnixMilli() {
		t.Fatalf("danmaku not preserved across reset: %+v", store.p.State)
	}
	if c.cachedPlaybackModel("7100000000000201") != nil {
		t.Fatal("model cache must be cleared on reset")
	}
}

// 6 小时续期响应 id 不同：不采纳新 token/klink/cookie，不更新
// 续期时刻，退避重试。
func TestRefreshRejectsDifferentID(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000).UTC()
	p := legacyProfile()
	p.KlinkEgdi = "k-old"
	registeredAt := now.Add(-7 * time.Hour).UnixMilli()
	p.State = &IdentityState{RegisteredAt: registeredAt}
	store := &identityTestStore{p: p}
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			if strings.Contains(req.URL, "device_register") {
				return &Response{StatusCode: 200, Headers: map[string]string{},
					Cookies: map[string]string{"ttreq": "t-other"},
					Body:    []byte(`{"device_id_str":"000111222","install_id_str":"333444555","device_token":"tok-other","klink_egdi":"k-other"}`)}, nil
			}
			return jsonResponse(200, map[string]any{"message": "success"}), nil
		}},
		ProfileStore: store, Clock: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	c.maybeRefreshIdentityLocked(context.Background(), p)
	if p.DeviceID != "111222333" || p.DeviceToken != "token-legacy" || p.KlinkEgdi != "k-old" || p.TTReq != "ticket-legacy" {
		t.Fatalf("different-id refresh must keep identity untouched: id=%s klink=%s", p.DeviceID, p.KlinkEgdi)
	}
	if p.State.RegisteredAt != registeredAt {
		t.Fatal("registeredAt must not advance on different-id refresh")
	}
	if p.State.RefreshRetryAt != now.Add(time.Hour).UnixMilli() {
		t.Fatalf("refreshRetryAt = %d, want +1h backoff", p.State.RefreshRetryAt)
	}
}

// 模型缓存深拷贝 BackupURLs：改原模型/改取出副本都不串缓存。
func TestModelCacheDeepCopiesBackupURLs(t *testing.T) {
	c := &Client{clock: time.Now}
	orig := &model.Playback{
		EpisodeID: "7100000000000201",
		Streams: []model.Stream{{
			URL:        "https://media.invalid/a.mp4",
			BackupURLs: []string{"https://media.invalid/b1.mp4", "https://media.invalid/b2.mp4"},
		}},
	}
	c.storePlaybackModel(orig.EpisodeID, orig)
	orig.Streams[0].BackupURLs[0] = "https://media.invalid/mutated.mp4"
	got := c.cachedPlaybackModel(orig.EpisodeID)
	if got == nil || got.Streams[0].BackupURLs[0] != "https://media.invalid/b1.mp4" {
		t.Fatalf("cached backup = %v, want unmutated", got)
	}
	got.Streams[0].BackupURLs[1] = "https://media.invalid/mutated2.mp4"
	again := c.cachedPlaybackModel(orig.EpisodeID)
	if again.Streams[0].BackupURLs[1] != "https://media.invalid/b2.mp4" {
		t.Fatalf("cached backup = %v, copy mutation leaked into cache", again.Streams[0].BackupURLs)
	}
}

// epContent / audio 音色缓存有上限，不无界增长。
func TestEpContentAndAudioCachesCapped(t *testing.T) {
	c := &Client{clock: time.Now}
	eps := make([]model.Episode, 0, epContentCacheCap+500)
	for i := 0; i < epContentCacheCap+500; i++ {
		eps = append(eps, model.Episode{ID: fmt.Sprintf("ep%d", i), ContentType: model.ContentPUGC})
	}
	c.noteEpisodeContentTypes(eps)
	if len(c.epContentTypes) > epContentCacheCap {
		t.Fatalf("epContent size = %d, cap %d", len(c.epContentTypes), epContentCacheCap)
	}
	if got := c.episodeContentType(fmt.Sprintf("ep%d", epContentCacheCap+499)); got != model.ContentPUGC {
		t.Fatalf("newest episode type = %v, want retained", got)
	}

	ac, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			return jsonResponse(200, map[string]any{"code": 0, "data": map[string]any{"recommend_tone": 7}}), nil
		}},
		ProfileStore: &identityTestStore{p: legacyProfile()},
	})
	if err != nil {
		t.Fatal(err)
	}
	ac.audioToneLists = make(map[string][]int, audioToneCacheCap)
	for i := 0; i < audioToneCacheCap; i++ {
		ac.audioToneLists[fmt.Sprintf("book%d", i)] = []int{1}
	}
	got := ac.audioToneCandidates(context.Background(), legacyProfile(), "999000111")
	if len(got) == 0 || got[0] != 7 {
		t.Fatalf("candidates = %v, want recommend tone first", got)
	}
	if len(ac.audioToneLists) > audioToneCacheCap {
		t.Fatalf("audio cache size = %d, cap %d", len(ac.audioToneLists), audioToneCacheCap)
	}
	if _, ok := ac.audioToneLists["999000111"]; !ok {
		t.Fatal("new book must be cached")
	}
}

// Pager 同游标停步：服务端回同游标时不无限拉同一页。
func TestPagerStopsOnSameCursor(t *testing.T) {
	calls := 0
	pager := NewPager("", func(_ context.Context, cursor string) (*Page[model.SeriesSummary], error) {
		calls++
		// 永远同游标、同行、HasMore=true：旧实现 Next 内死循环。
		return &Page[model.SeriesSummary]{
			Items: []model.SeriesSummary{{ID: "1"}}, Cursor: "c1", HasMore: true,
		}, nil
	})
	items, more, err := pager.Next(context.Background())
	if err != nil || len(items) != 1 || !more {
		t.Fatalf("first Next items=%v more=%v err=%v", items, more, err)
	}
	items, more, err = pager.Next(context.Background())
	if err != nil || len(items) != 0 || more {
		t.Fatalf("second Next items=%v more=%v err=%v, want stop", items, more, err)
	}
	if calls != 2 {
		t.Fatalf("fetch calls = %d, want 2", calls)
	}
	// 游标成环 c1->c2->c1 同样停。
	calls = 0
	cycle := NewPager("c1", func(_ context.Context, cursor string) (*Page[model.SeriesSummary], error) {
		calls++
		next := "c2"
		if cursor == "c2" {
			next = "c1"
		}
		return &Page[model.SeriesSummary]{
			Items: []model.SeriesSummary{{ID: cursor}}, Cursor: next, HasMore: true,
		}, nil
	})
	for {
		_, more, err := cycle.Next(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !more {
			break
		}
		if calls > 4 {
			t.Fatal("pager did not stop on cursor cycle")
		}
	}
	if calls != 2 {
		t.Fatalf("cycle fetch calls = %d, want 2", calls)
	}
}
