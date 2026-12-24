package sdk

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"strings"
	"sync"
	"testing"
)

// 动态链序：首选最前；无首选 AB 定链首（V1=multi，
// dr_scene=docV5）；无配置形状序 player 首；下载同序。
func TestDocV5ChainOrder(t *testing.T) {
	want := []string{channelPlayer, channelPlayerDL4, channelPlayerV1, channelDocV5, channelTabMulti, channelMobileSparse, channelLegacyPreload, channelMultiV2, channelMulti, channelTab, channelLegacyDefault, channelLegacyDetail, channelVideoModelV5}
	assertOrder(t, resolveChainOrder(registrationCatalog, "", "", "", false), want)
	if got := resolveChainOrder(registrationCatalog, channelTabMulti, "V1", "V1", false); got[0] != channelTabMulti {
		t.Fatalf("preferred order = %v, want tabmulti frontmost", got)
	}
	if got := resolveChainOrder(registrationCatalog, "", "", "V1", false); got[0] != channelMulti {
		t.Fatalf("V1 order = %v, want AB multi front", got)
	}
	if got := resolveChainOrder(registrationCatalog, "", "", "V2 · dr_scene", false); got[0] != channelDocV5 {
		t.Fatalf("dr_scene order = %v, want AB docv5 front", got)
	}
	if got := resolveChainOrder(registrationCatalog, channelTabMulti, "V1", "V2 · dr_scene", false); got[0] != channelDocV5 {
		t.Fatalf("config-changed order = %v, want AB docv5 front", got)
	}
	if got := resolveChainOrder(registrationCatalog, "", "", "V1", true); got[0] != channelMulti {
		t.Fatalf("download order = %v, want AB multi front", got)
	}
	c := healthTestClient()
	if full := c.fullProbeChannelOrder(registrationCatalog); len(full) != len(want) || full[0] != channelPlayer {
		t.Fatalf("full probe order = %v", full)
	}
	c.channels.recordSuccess(channelDocV5, healthT0, "")
	if pref, _ := c.channels.preferredChannel(healthT0); pref != channelDocV5 {
		t.Fatalf("preferred = %q, want docv5", pref)
	}
}

type docV5Stub struct {
	mu      sync.Mutex
	reqs    []*Request
	respond func(n int, req *Request) *Response
}

func (s *docV5Stub) Do(_ context.Context, req *Request) (*Response, error) {
	s.mu.Lock()
	s.reqs = append(s.reqs, req)
	n := len(s.reqs)
	s.mu.Unlock()
	return s.respond(n, req), nil
}

const docV5ModelBucket1 = `{"code":0,"data":{"1":{"7100000000000201":{"video_model":{"status":10,"video_id":"7100000000000201","video_list":{"540p":{"main_url":"https://media.invalid/540.mp4","video_meta":{"definition":"540p","vheight":960}}}}}}}}`

// docV5 两发：第一发 mixed 1004 空发放，等 300ms（测试置 0）
// 第二发 mixed "1" 命中普通短剧分桶；请求形状逐项核对
// （路径、query、gzip 体、cookie 回带、x-reading-request、
// Accept/x-xs-from-web/Content-Encoding、74332 UA、签名头）。
func TestDocV5TwoAttemptsMixedKeysAndShape(t *testing.T) {
	old := docV5RetryDelay
	docV5RetryDelay = 0
	t.Cleanup(func() { docV5RetryDelay = old })
	stub := &docV5Stub{respond: func(n int, req *Request) *Response {
		if n == 1 {
			return &Response{StatusCode: 200, Headers: map[string]string{}}
		}
		return &Response{StatusCode: 200, Headers: map[string]string{}, Body: []byte(docV5ModelBucket1)}
	}}
	c, err := NewClient(Options{
		Transport:    stub,
		ProfileStore: &identityTestStore{p: legacyProfile()},
		APIOrigin:    "https://example.invalid",
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.playbackIdentity(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	p.TTReq = "ttreq-value"
	pb, err := c.resolvePlaybackViaDocV5(context.Background(), p, "7100000000000201")
	if pb == nil || len(pb.Streams) == 0 {
		t.Fatalf("pb = %+v err = %v, want model from bucket 1", pb, err)
	}
	stub.mu.Lock()
	defer stub.mu.Unlock()
	if len(stub.reqs) != 2 {
		t.Fatalf("requests = %d, want 2 attempts", len(stub.reqs))
	}
	wantKeys := []string{"1004", "1"}
	for i, req := range stub.reqs {
		if !strings.Contains(req.URL, "/novel/player/multi_video_model/player/v1?") {
			t.Fatalf("url = %s", req.URL)
		}
		q := req.URL[strings.Index(req.URL, "?")+1:]
		for _, frag := range []string{"app_name=nh_main", "version_code=74332", "pv_player=74332", "compliance_status=0", "need_personal_recommend=1", "player_so_load=1", "is_android_pad_screen=0"} {
			if !strings.Contains(q, frag) {
				t.Fatalf("query missing %s: %s", frag, q)
			}
		}
		if strings.Contains(q, "&ts=") || strings.HasPrefix(q, "ts=") {
			t.Fatalf("query must not carry ts: %s", q)
		}
		if strings.Index(q, "iid=") > strings.Index(q, "device_id=") {
			t.Fatalf("iid must precede device_id: %s", q)
		}
		h := req.Headers
		if h["Content-Encoding"] != "gzip" || h["x-xs-from-web"] != "0" ||
			h["Accept"] != "application/json; charset=utf-8,application/x-protobuf" ||
			!strings.Contains(h["User-Agent"], "com.phoenix.read/74332 ") ||
			h["x-reading-request"] == "" || h["x-medusa"] == "" ||
			h["x-khronos"] == "" || h["x-helios"] == "" || h["x-ss-stub"] == "" ||
			!strings.Contains(h["Cookie"], "ttreq=ttreq-value") {
			t.Fatalf("headers = %v", h)
		}
		r, err := gzip.NewReader(bytes.NewReader(req.Body))
		if err != nil {
			t.Fatalf("body not gzip: %v", err)
		}
		plain, _ := io.ReadAll(r)
		var body struct {
			BizParam map[string]any      `json:"biz_param"`
			Mixed    map[string][]string `json:"mixed_video_id_map"`
			DrScene  string              `json:"dr_scene"`
		}
		if err := json.Unmarshal(plain, &body); err != nil {
			t.Fatalf("body %s: %v", plain, err)
		}
		if body.DrScene != "player" || body.BizParam["device_level"] != float64(1) ||
			body.BizParam["disable_digg_stat"] != false ||
			len(body.Mixed) != 1 || body.Mixed[wantKeys[i]][0] != "7100000000000201" {
			t.Fatalf("attempt %d body = %s, want mixed key %s", i, plain, wantKeys[i])
		}
	}
}

// finishMobileV5Playback 认 "1" / "1004" / 扁平三种分桶。
func TestFinishMobileV5Buckets(t *testing.T) {
	model := `{"video_model":{"status":10,"video_id":"7100000000000201","video_list":{"540p":{"main_url":"https://media.invalid/540.mp4","video_meta":{"definition":"540p","vheight":960}}}}}`
	for name, raw := range map[string]string{
		"bucket1":    `{"code":0,"data":{"1":{"7100000000000201":` + model + `}}}`,
		"bucket1004": `{"code":0,"data":{"1004":{"7100000000000201":` + model + `}}}`,
		"flat":       `{"code":0,"data":{"7100000000000201":` + model + `}}`,
	} {
		pb, err := finishMobileV5Playback([]byte(raw), "7100000000000201")
		if pb == nil || len(pb.Streams) == 0 {
			t.Fatalf("%s: pb=%+v err=%v", name, pb, err)
		}
	}
}
