package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// identityTestStore 深拷贝档案，模拟落盘后重启读取。
type identityTestStore struct{ p *DeviceProfile }

func cloneProfile(p *DeviceProfile) *DeviceProfile {
	if p == nil {
		return nil
	}
	raw, _ := json.Marshal(p)
	var out DeviceProfile
	_ = json.Unmarshal(raw, &out)
	return &out
}

func (s *identityTestStore) Load(context.Context) (*DeviceProfile, error) {
	if s.p == nil {
		return nil, ErrProfileNotFound
	}
	return cloneProfile(s.p), nil
}

func (s *identityTestStore) Save(_ context.Context, p *DeviceProfile) error {
	s.p = cloneProfile(p)
	return nil
}

func (s *identityTestStore) Reset(context.Context) error { s.p = nil; return nil }

func legacyProfile() *DeviceProfile {
	dev := model.DefaultDevice
	return &DeviceProfile{
		CDID: "cdid-legacy", OpenUDID: "open-legacy", ClientUDID: "client-legacy",
		OAID: "oaid-legacy", ReqID: "req-legacy",
		DeviceID: "111222333", InstallID: "444555666", DeviceToken: "token-legacy",
		TTReq: "ticket-legacy", StoreRegion: "cn", StoreRegionSrc: "did",
		CreatedAt: time.UnixMilli(1_700_000_000_000).UTC(),
		Device:    &dev,
	}
}

func TestLegacyProfileMigratesInPlaceWithoutRegistration(t *testing.T) {
	store := &identityTestStore{p: legacyProfile()}
	var registers atomic.Int32
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			if strings.Contains(req.URL, "device_register") {
				registers.Add(1)
			}
			return jsonResponse(200, map[string]any{"code": 0}), nil
		}},
		ProfileStore: store,
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.ensureGuest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if registers.Load() != 0 {
		t.Fatalf("registers = %d, want 0 on upgrade", registers.Load())
	}
	if p.DeviceID != "111222333" || p.InstallID != "444555666" || p.CDID != "cdid-legacy" {
		t.Fatalf("identity changed on migration: %+v", p)
	}
	if p.State == nil || p.State.Registration != registrationLegacyCatalog {
		t.Fatalf("state = %+v, want legacy-catalog", p.State)
	}
	if store.p.State == nil || store.p.State.Registration != registrationLegacyCatalog {
		t.Fatalf("persisted state = %+v", store.p.State)
	}
}

func TestChannelHealthAndVerdictSurviveRestart(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_123).UTC()
	clock := func() time.Time { return now }
	store := &identityTestStore{p: legacyProfile()}
	var requests atomic.Int32
	handler := func(req *Request) (*Response, error) {
		requests.Add(1)
		return jsonResponse(200, map[string]any{"code": 0}), nil
	}
	c1, err := NewClient(Options{Transport: remoteStubTransport{handler}, ProfileStore: store, Clock: clock})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c1.ensureGuest(context.Background()); err != nil {
		t.Fatal(err)
	}
	c1.channels.recordSuccess(channelTabMulti, now, "")
	c1.channels.recordEmpty(channelVideoModelV5, now)
	c1.recordLocalVerdict(true)
	if err := c1.flushIdentityState(context.Background()); err != nil {
		t.Fatal(err)
	}

	// 模拟重启：新 Client、同一档案文件。通道健康与新鲜判定
	// 直接复用，顺序探测零网络请求。
	c2, err := NewClient(Options{Transport: remoteStubTransport{handler}, ProfileStore: store, Clock: clock})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c2.ensureGuest(context.Background()); err != nil {
		t.Fatal(err)
	}
	plan := c2.channels.plan(now)
	if plan.preferred != channelTabMulti || !plan.down[channelVideoModelV5] {
		t.Fatalf("restored plan = %+v", plan)
	}
	if verdict, fresh := c2.localVerdictFresh(); !fresh || verdict != localVerdictAlive {
		t.Fatalf("restored verdict = %d fresh=%v", verdict, fresh)
	}
	before := requests.Load()
	results := c2.ProbePlaybackChannels(context.Background())
	if requests.Load() != before {
		t.Fatalf("probe made %d requests with fresh persisted verdict, want 0", requests.Load()-before)
	}
	if !results[channelTabMulti] {
		t.Fatalf("probe results = %v", results)
	}
}

func Test110001NoncriticalAndDetailFailSoft(t *testing.T) {
	store := &identityTestStore{p: legacyProfile()}
	var registers atomic.Int32
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			if strings.Contains(req.URL, "device_register") {
				registers.Add(1)
				return &Response{StatusCode: 200, Headers: map[string]string{},
					Cookies: map[string]string{"ttreq": "scratch-ticket"},
					Body:    []byte(`{"device_id_str":"999888777","install_id_str":"666555444","device_token":"tok"}`)}, nil
			}
			return &Response{StatusCode: 200, Headers: map[string]string{},
				Body: []byte(`{"code":110001,"message":"未知异常"}`)}, nil
		}},
		ProfileStore: store,
		APIOrigin:    "https://api.example", RegisterOrigin: "https://reg.example",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// 评论（非关键）110001：降级报错，不计数、不提示、不注册。
	if _, err := c.CommentList(ctx, "7100000000000201", "7100000000000101", CommentOptions{}); err == nil ||
		errors.Is(err, ErrManualResetRecommended) || errors.Is(err, ErrDeviceRejected) {
		t.Fatalf("comment err = %v, want plain downgraded error", err)
	}
	if got := c.identityFailureStreak.Load(); got != 0 {
		t.Fatalf("streak after noncritical 110001 = %d, want 0", got)
	}
	// video_detail 与播放共用主身份，但详情走非关键守卫：
	// 110001 不累计主身份连击、不提示手动重置、不额外注册。
	for i := 0; i < 2; i++ {
		if _, err := c.GetSeries(ctx, "7100000000000101"); !errors.Is(err, ErrDeviceRejected) ||
			errors.Is(err, ErrManualResetRecommended) {
			t.Fatalf("detail err #%d = %v, want plain device rejected", i, err)
		}
	}
	if registers.Load() != 0 {
		t.Fatalf("registers = %d, want 0 (no scratch registration)", registers.Load())
	}
	if got := c.identityFailureStreak.Load(); got != 0 {
		t.Fatalf("streak after detail 110001 = %d, want 0", got)
	}
	if store.p.DeviceID != "111222333" {
		t.Fatalf("main device id changed: %s", store.p.DeviceID)
	}
}

func TestRegistrationFailureBackoffAndManualBypass(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_123).UTC()
	clock := func() time.Time { return now }
	store := &identityTestStore{}
	var registers atomic.Int32
	failRegister := atomic.Bool{}
	failRegister.Store(true)
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			if strings.Contains(req.URL, "device_register") {
				registers.Add(1)
				if failRegister.Load() {
					return &Response{StatusCode: 429, Headers: map[string]string{}, Body: []byte(`{}`)}, nil
				}
				return &Response{StatusCode: 200, Headers: map[string]string{"Set-Cookie": "ttreq=ticket"},
					Cookies: map[string]string{"ttreq": "ticket", "store-region": "cn", "store-region-src": "did"},
					Body:    []byte(`{"device_id_str":"999888","install_id_str":"777666","device_token":"tok","klink_egdi":"klink-1"}`)}, nil
			}
			return jsonResponse(200, map[string]any{"code": 0}), nil
		}},
		ProfileStore: store,
		Clock:        clock,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// 首次注册失败计入退避连击。
	if _, err := c.ensureGuest(ctx); !errors.Is(err, ErrRegistrationBackoff) {
		t.Fatalf("first register err = %v", err)
	}
	if registers.Load() != 1 || store.p.State.RegistrationFailures != 1 {
		t.Fatalf("registers=%d failures=%d", registers.Load(), store.p.State.RegistrationFailures)
	}
	// 退避内自动重试不发网络请求。
	if _, err := c.ensureGuest(ctx); !errors.Is(err, ErrRegistrationBackoff) {
		t.Fatalf("backoff err = %v", err)
	}
	if registers.Load() != 1 {
		t.Fatalf("registers during backoff = %d, want 1", registers.Load())
	}
	// 用户手动重置绕过退避，立即注册。
	failRegister.Store(false)
	if err := c.ResetDevice(ctx); err != nil {
		t.Fatal(err)
	}
	if registers.Load() != 2 || store.p.DeviceID != "999888" {
		t.Fatalf("registers=%d device=%s", registers.Load(), store.p.DeviceID)
	}
	if store.p.State.Registration != registrationCatalog {
		t.Fatalf("registration = %q", store.p.State.Registration)
	}
}

func TestRegistrationHourlyCapBlocksAutomaticOnly(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_123).UTC()
	st := &IdentityState{RegistrationAttempts: []int64{
		now.Add(-10 * time.Minute).UnixMilli(),
		now.Add(-5 * time.Minute).UnixMilli(),
		now.Add(-time.Minute).UnixMilli(),
	}}
	if until := registrationBackoffUntil(st, now, false); until.IsZero() {
		t.Fatal("automatic registration should be capped")
	}
	if until := registrationBackoffUntil(st, now, true); !until.IsZero() {
		t.Fatalf("manual reset must bypass cap, until=%v", until)
	}
	// 失败退避随连击增长并封顶。
	if got := registrationFailureBackoff(1); got != 30*time.Second {
		t.Fatalf("backoff(1) = %v", got)
	}
	if got := registrationFailureBackoff(99); got != 5*time.Minute {
		t.Fatalf("backoff(99) = %v", got)
	}
}

func TestClassify110001OnlyVideoDetail(t *testing.T) {
	noncritical := &CodeError{Code: 110001, Kind: protocol.KindUnknown, Path: protocol.PathPlan}
	if _, _, counts := classifyIdentityFailure(noncritical, identityPolicyCore); counts {
		t.Fatal("110001 on plan must not count as identity failure")
	}
	// video_detail 110001 是已证实的身份拒绝信号：core 策略下
	// 计数（非确定性），详情路径本身走非关键守卫不累计。
	proven := &CodeError{Code: 110001, Kind: protocol.KindDeviceRejected, Path: protocol.PathSeries}
	if _, definitive, counts := classifyIdentityFailure(proven, identityPolicyCore); !counts || definitive {
		t.Fatalf("video_detail 110001 counts=%v definitive=%v, want counts only", counts, definitive)
	}
}

func TestVideoDetail110001FallsBackToMultiSameIdentity(t *testing.T) {
	store := &identityTestStore{p: legacyProfile()}
	var registers, videoDetail, multi atomic.Int32
	batch, err := os.ReadFile("../testdata/protocol/series-batch.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			switch {
			case strings.Contains(req.URL, "device_register"):
				registers.Add(1)
				return &Response{StatusCode: 200, Headers: map[string]string{},
					Cookies: map[string]string{"ttreq": "scratch-ticket"},
					Body:    []byte(`{"device_id_str":"999888777","install_id_str":"666555444","device_token":"tok"}`)}, nil
			case strings.Contains(req.URL, protocol.PathSeriesDetailV1):
				multi.Add(1)
				return &Response{StatusCode: 200, Headers: map[string]string{}, Body: batch}, nil
			case strings.Contains(req.URL, protocol.PathSeries):
				videoDetail.Add(1)
				return &Response{StatusCode: 200, Headers: map[string]string{},
					Body: []byte(`{"code":110001,"message":"未知异常"}`)}, nil
			}
			return jsonResponse(200, map[string]any{"code": 0}), nil
		}},
		ProfileStore: store,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	page, err := c.ListEpisodes(ctx, "7100000000000101", EpisodeOptions{})
	if err != nil || len(page.Items) == 0 {
		t.Fatalf("episodes via multi fallback = %+v err=%v", page, err)
	}
	// 冷却内第二次直走 multi，不再打被拒的 video_detail。
	if _, err := c.GetSeries(ctx, "7100000000000101"); err != nil {
		t.Fatal(err)
	}
	if registers.Load() != 0 || videoDetail.Load() != 1 || multi.Load() != 2 {
		t.Fatalf("registers=%d videoDetail=%d multi=%d, want 0 registrations (same main identity)", registers.Load(), videoDetail.Load(), multi.Load())
	}
	if store.p.DeviceID != "111222333" {
		t.Fatalf("main identity changed: %s", store.p.DeviceID)
	}
}

func TestProbeChannelOrderMatchesRealChainHead(t *testing.T) {
	c, err := NewClient(Options{
		Transport:    remoteStubTransport{handler: func(req *Request) (*Response, error) { return jsonResponse(200, map[string]any{"code": 0}), nil }},
		ProfileStore: &identityTestStore{p: legacyProfile()},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := c.probeChannelOrder(registrationLegacyCatalog)
	want := []string{channelPlayer, channelPlayerDL4, channelPlayerV1}
	if len(got) != len(want) {
		t.Fatalf("probe order = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("probe order = %v, want %v", got, want)
		}
	}
}

// IdentityHealth 只报 cookie/token 是否捕获与 store-region，
// JSON 里不得出现 ttreq/device_token 的值。
func TestIdentityHealthCookieCaptureObservability(t *testing.T) {
	store := &identityTestStore{p: legacyProfile()}
	c, err := NewClient(Options{ProfileStore: store, Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
		return &Response{StatusCode: 200, Body: []byte(`{}`)}, nil
	}}})
	if err != nil {
		t.Fatal(err)
	}
	h, err := c.IdentityHealth(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !h.TTReqPresent || !h.DeviceTokenPresent || h.StoreRegion != "cn" {
		t.Fatalf("health = %+v", h)
	}
	raw, _ := json.Marshal(h)
	if strings.Contains(string(raw), "ticket-legacy") || strings.Contains(string(raw), "token-legacy") {
		t.Fatalf("health leaks credential values: %s", raw)
	}
}

// TestRegistrationTVWireShape 首次注册走 TV 注册体 + 老栈
// applog 形状：log.snssdk.com host、query 只带 tt_data=a、
// 73932 UA 与头集、tt-data 信封体 + X-SS-STUB。doc 形状
// （lq/74732）保留未用。手动重置边界不变（见退避/手动
// 绕过测试）。
func TestRegistrationTVWireShape(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_123).UTC()
	var got *Request
	store := &identityTestStore{}
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			if strings.Contains(req.URL, "device_register") {
				got = req
			}
			return &Response{StatusCode: 200, Headers: map[string]string{},
				Cookies: map[string]string{"ttreq": "ticket", "store-region": "cn", "store-region-src": "did"},
				Body:    []byte(`{"device_id_str":"999888","install_id_str":"777666","device_token":"tok","klink_egdi":"klink-1"}`)}, nil
		}},
		ProfileStore: store,
		Clock:        func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.ensureGuest(context.Background()); err != nil {
		t.Fatal(err)
	}
	wantURL := "https://log.snssdk.com/service/2/device_register/?tt_data=a"
	if got == nil || got.Method != "POST" || got.URL != wantURL {
		t.Fatalf("register request = %+v, want POST %s", got, wantURL)
	}
	h := got.Headers
	wantHeaders := map[string]string{
		"User-Agent":                protocol.UserAgentFor(model.DefaultDevice, protocol.TabVersionCode),
		"Content-Type":              "application/octet-stream;tt-data=a",
		"log-encode-type":           "gzip",
		"x-ss-dp":                   protocol.AID,
		"x-ss-req-ticket":           "1700000000123",
		"x-vc-bdturing-sdk-version": "4.0.3.cn",
		"lc":                        "101",
		"sdk-version":               "2",
		"passport-sdk-version":      "5051452",
		"x-neptune":                 "-8|50:51:59:30:40:47:49:39",
		"X-SS-STUB":                 protocol.ContentMD5(got.Body),
	}
	for k, want := range wantHeaders {
		if h[k] != want {
			t.Fatalf("header %s = %q, want %q (all %v)", k, h[k], want, h)
		}
	}
	if !strings.Contains(h["User-Agent"], "com.phoenix.read/73932 ") {
		t.Fatalf("register UA = %q, want 73932", h["User-Agent"])
	}
	if len(got.Body) < 6 || got.Body[0] != 0x74 || got.Body[1] != 0x63 || got.Body[2] != 0x05 || got.Body[3] != 0x10 {
		t.Fatalf("register body envelope = %x", got.Body[:6])
	}
	if store.p.DeviceID != "999888" || store.p.TTReq != "ticket" || store.p.KlinkEgdi != "klink-1" {
		t.Fatalf("stored profile = %+v", store.p)
	}
}
