package sdk

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
)

// decryptRegisterBody 解开 tt-data 信封 + gzip，返回注册明文
// （仅测试用，算法常量与 internal/protocol/tt_encrypt.go 同源）。
func decryptRegisterBody(t *testing.T, body []byte) string {
	t.Helper()
	constant, _ := hex.DecodeString("4dd4c2e6b83162090e52b3c7a6733ba41cb2462b829ab58a196b39db57177524f49baf7f08e8d68d26a72e37c1a95a2f1f05a51892aef2949732b62a38aadd58")
	prefixHash := sha512.Sum512(body[6:38])
	keyIV := sha512.Sum512(append(prefixHash[:], constant...))
	block, err := aes.NewCipher(keyIV[:16])
	if err != nil {
		t.Fatal(err)
	}
	plain := make([]byte, len(body)-38)
	cipher.NewCBCDecrypter(block, keyIV[16:32]).CryptBlocks(plain, body[38:])
	plain = plain[:len(plain)-int(plain[len(plain)-1])]
	r, err := gzip.NewReader(bytes.NewReader(plain[64:]))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func registerHeaderOf(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var env struct {
		Header map[string]any `json:"header"`
	}
	if err := json.Unmarshal([]byte(decryptRegisterBody(t, body)), &env); err != nil {
		t.Fatal(err)
	}
	return env.Header
}

// 注册自洽跨注册保持：apk_first_install_time 与 OAID 值不变，
// query_times 每次注册 +1，OAID 对象 req_id 每次现生成且与
// OAID 值/header req_id 独立；klink_egdi 解析落盘、重注册时
// 以 applog 头出示旧值、响应新值覆盖，log_settings 同样带。
func TestRegistrationCoherenceAcrossRegistrations(t *testing.T) {
	t0 := time.UnixMilli(1_700_000_000_123).UTC()
	now := t0
	var mu sync.Mutex
	var registerBodies [][]byte
	var registerHeaders []map[string]string
	var logSettings []*Request
	registers := 0
	store := &identityTestStore{}
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			mu.Lock()
			defer mu.Unlock()
			switch {
			case strings.Contains(req.URL, protocol.PathRegister):
				registers++
				registerBodies = append(registerBodies, append([]byte(nil), req.Body...))
				registerHeaders = append(registerHeaders, req.Headers)
				body := `{"device_id_str":"111000","install_id_str":"222000","device_token":"tok-1","klink_egdi":"klink-1"}`
				if registers == 2 {
					body = `{"device_id_str":"333000","install_id_str":"444000","device_token":"tok-2","klink_egdi":"klink-2"}`
				}
				return &Response{StatusCode: 200, Headers: map[string]string{},
					Cookies: map[string]string{"ttreq": "ticket", "store-region": "cn", "store-region-src": "did"},
					Body:    []byte(body)}, nil
			case strings.Contains(req.URL, protocol.PathLogSettings):
				logSettings = append(logSettings, req)
				return &Response{StatusCode: 200, Headers: map[string]string{}, Body: []byte(`{}`)}, nil
			}
			return &Response{StatusCode: 404, Headers: map[string]string{}, Body: []byte(`{}`)}, nil
		}},
		ProfileStore: store,
		Clock:        func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := c.ensureGuest(ctx); err != nil {
		t.Fatal(err)
	}
	first := store.p
	if first.KlinkEgdi != "klink-1" || first.State.ApkFirstInstallTime != t0.UnixMilli() ||
		first.State.OAIDQueryTimes != 1 || first.OAID == "" {
		t.Fatalf("first profile = %+v state=%+v", first, first.State)
	}
	h1 := registerHeaderOf(t, registerBodies[0])
	oaid1 := h1["oaid"].(map[string]any)
	if h1["apk_first_install_time"] != float64(t0.UnixMilli()) ||
		oaid1["id"] != first.OAID || oaid1["query_times"] != "1" ||
		oaid1["req_id"] == first.OAID || oaid1["req_id"] == h1["req_id"] || oaid1["req_id"] == "" {
		t.Fatalf("first header apk=%v oaid=%v req_id=%v", h1["apk_first_install_time"], oaid1, h1["req_id"])
	}
	if _, ok := registerHeaders[0]["klink_egdi"]; ok {
		t.Fatalf("first registration must not carry klink_egdi header: %v", registerHeaders[0])
	}

	now = t0.Add(7 * time.Hour)
	if err := c.ResetDevice(ctx); err != nil {
		t.Fatal(err)
	}
	second := store.p
	if second.OAID != first.OAID || second.State.ApkFirstInstallTime != t0.UnixMilli() ||
		second.State.OAIDQueryTimes != 2 || second.KlinkEgdi != "klink-2" ||
		second.DeviceID != "333000" {
		t.Fatalf("second profile = %+v state=%+v", second, second.State)
	}
	h2 := registerHeaderOf(t, registerBodies[1])
	oaid2 := h2["oaid"].(map[string]any)
	if h2["apk_first_install_time"] != float64(t0.UnixMilli()) ||
		oaid2["id"] != first.OAID || oaid2["query_times"] != "2" ||
		oaid2["req_id"] == oaid1["req_id"] || oaid2["req_id"] == first.OAID ||
		oaid2["req_id"] == h2["req_id"] {
		t.Fatalf("second header apk=%v oaid=%v req_id=%v", h2["apk_first_install_time"], oaid2, h2["req_id"])
	}
	if registerHeaders[1]["klink_egdi"] != "klink-1" {
		t.Fatalf("re-registration applog header klink_egdi = %q, want previous klink-1", registerHeaders[1]["klink_egdi"])
	}
	if len(logSettings) == 0 {
		t.Fatal("log_settings never fetched")
	}
	last := logSettings[len(logSettings)-1]
	if last.Headers["klink_egdi"] != "klink-2" || !strings.Contains(last.URL, "klink_egdi=klink-2") ||
		last.Headers["x-tt-dt"] != "tok-2" {
		t.Fatalf("log_settings = %s headers=%v", last.URL, last.Headers)
	}
}

// x-tt-dt 全通道统一出示真实 device_token，klink_egdi 进每条
// 通道的公共参数 query。空响应只为捕获请求头/URL。
func TestAllChannelsPresentDeviceTokenAndKlink(t *testing.T) {
	var mu sync.Mutex
	var reqs []*Request
	store := &identityTestStore{p: legacyProfile()}
	store.p.KlinkEgdi = "klink-legacy"
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			mu.Lock()
			reqs = append(reqs, req)
			mu.Unlock()
			return &Response{StatusCode: 200, Headers: map[string]string{}, Body: []byte{}}, nil
		}},
		ProfileStore: store, APIOrigin: "https://api.example", RegisterOrigin: "https://reg.example",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	p := store.p
	ep := "7100000000000201"
	_, _ = c.docV5Attempt(ctx, p, ep, "1")
	_, _ = c.videoModelV5Attempt(ctx, p, ep, 1)
	_, _ = c.resolvePlaybackViaMobileV5(ctx, p, ep)
	_, _ = c.resolvePlaybackViaPlayerV1(ctx, p, ep)
	_, _ = c.resolvePlaybackViaMultiPlayer(ctx, p, ep)
	_, _ = c.resolvePlaybackViaMultiPlayerV2(ctx, p, ep)
	_, _ = c.resolvePlaybackViaTabMulti(ctx, p, ep)
	_, _ = c.resolvePlaybackViaTab(ctx, ep)
	_, _ = c.resolvePlaybackViaPlayer(ctx, ep)
	_, _ = c.resolvePlaybackViaMobileSparse(ctx, p, ep)
	_, _ = c.resolvePlaybackViaLegacyScene(ctx, p, ep, "preload")
	_, _ = c.resolveBatchV5Raw(ctx, p, []string{ep})
	if h := anonymousHeaders(c, p, 1, map[string]string{}); h["x-tt-dt"] != "token-legacy" {
		t.Fatalf("catalog x-tt-dt = %q", h["x-tt-dt"])
	}
	mu.Lock()
	defer mu.Unlock()
	if len(reqs) < 12 {
		t.Fatalf("captured %d channel requests, want >= 12", len(reqs))
	}
	for _, req := range reqs {
		if req.Headers["x-tt-dt"] != "token-legacy" {
			t.Fatalf("%s x-tt-dt = %q, want real device_token", req.URL, req.Headers["x-tt-dt"])
		}
		if !strings.Contains(req.URL, "klink_egdi=klink-legacy") {
			t.Fatalf("%s missing klink_egdi common param", req.URL)
		}
	}
}
