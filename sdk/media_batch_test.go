package sdk

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// 批量 v5 响应是平铺布局：data[<episode>] 直接挂每集的条目（2026-11-19
// 实测）。用单集夹具的条目拼一个双集平铺响应，验证解析与缺失回退名单。
func TestParseBatchV5PlaybackFlattened(t *testing.T) {
	rawFixture, err := os.ReadFile(filepath.Join("..", "testdata", "protocol", "drm-playback-v5.json"))
	if err != nil {
		t.Fatal(err)
	}
	var single struct {
		Data map[string]map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rawFixture, &single); err != nil {
		t.Fatal(err)
	}
	entry := single.Data["1004"]["7100000000000201"]
	if len(entry) == 0 {
		t.Fatal("fixture entry missing")
	}
	batch, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]json.RawMessage{
			"7100000000000201": entry,
			"7100000000000202": entry,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, missing := parseBatchV5Playback(batch, []string{"7100000000000201", "7100000000000202", "7100000000000203"})
	if len(got) != 2 {
		t.Fatalf("got %d playbacks, want 2", len(got))
	}
	for id, pb := range got {
		if len(pb.Streams) == 0 {
			t.Fatalf("episode %s parsed with no streams", id)
		}
	}
	if len(missing) != 1 || missing[0] != "7100000000000203" {
		t.Fatalf("missing = %v, want [7100000000000203]", missing)
	}
	// 空响应：全部回退。
	got, missing = parseBatchV5Playback([]byte(`{"code":0,"data":{}}`), []string{"7100000000000201"})
	if len(got) != 0 || len(missing) != 1 {
		t.Fatalf("empty response: got %d missing %v", len(got), missing)
	}
}

// batchFake 是批量预取的假发放面：multi 路径按请求体 mixed 桶
// 回每集模型（video_model_data 布局），其余路径回空。记录每
// 次请求的路径/头/解压体/身份，供断言一窗一请求与官方形状。
type batchFake struct {
	mu       sync.Mutex
	reqs     []*Request
	bodies   []map[string]any
	empty    bool // true 时 multi 回空体（空发放）
	onlyIDs  map[string]bool
	expireIn int64 // 模型 url_expire 距今秒数
}

func (f *batchFake) handler(req *Request) (*Response, error) {
	u, _ := url.Parse(req.URL)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reqs = append(f.reqs, req)
	if u.Path != protocol.PathPlaybackMulti || f.empty {
		return &Response{StatusCode: 200, Headers: map[string]string{}, Body: nil}, nil
	}
	r, err := gzip.NewReader(bytes.NewReader(req.Body))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	f.bodies = append(f.bodies, body)
	mixed, _ := body["mixed_video_id_map"].(map[string]any)
	data := map[string]any{}
	for _, v := range mixed {
		for _, idAny := range v.([]any) {
			id := idAny.(string)
			if f.onlyIDs != nil && !f.onlyIDs[id] {
				continue
			}
			modelObj := fmt.Sprintf(
				`{"status":10,"video_id":%q,"url_expire":%d,"video_list":{"540p":{"main_url":"https://media.invalid/%s.mp4","video_meta":{"definition":"540p","vheight":960}}}}`,
				id, time.Now().Unix()+f.expireIn, id)
			data[id] = map[string]any{"video_model": modelObj}
		}
	}
	out, _ := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"video_model_data": data}})
	return &Response{StatusCode: 200, Headers: map[string]string{}, Body: out}, nil
}

func (f *batchFake) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.reqs)
}

func batchClient(t *testing.T, f *batchFake) *Client {
	t.Helper()
	c, err := NewClient(Options{
		Transport:    remoteStubTransport{handler: f.handler},
		ProfileStore: &identityTestStore{p: legacyProfile()},
		APIOrigin:    "https://api.example", RegisterOrigin: "https://reg.example",
		DistributionOrigin: "https://api.example", ProbationWindow: -1,
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// 一窗 current+next 只发一次 multi 请求：key "1" 装全窗、
// 官方 biz_param、cpu_abi + fresh x-reading-request、同一身份；
// 模型进缓存，后续单集 resolve 零请求命中。
func TestPrefetchBatchOneRequestAndModelCacheReuse(t *testing.T) {
	f := &batchFake{expireIn: 3600}
	c := batchClient(t, f)
	ids := []string{"7100000000000201", "7100000000000202", "7100000000000203", "7100000000000204"}
	window := PlaybackWindow(ids, 0, 3)
	got, errs := c.PrefetchPlayback(context.Background(), window)
	if len(got) != 4 || len(errs) != 0 {
		t.Fatalf("prefetch got=%d errs=%v, want 4/0", len(got), errs)
	}
	if f.count() != 1 {
		t.Fatalf("requests = %d, want exactly 1 batch request for the window", f.count())
	}
	req := f.reqs[0]
	if req.Headers["cpu_abi"] != "arm64-v8a" {
		t.Fatalf("cpu_abi = %q", req.Headers["cpu_abi"])
	}
	if req.Headers["x-reading-request"] == "" {
		t.Fatal("x-reading-request missing")
	}
	u, _ := url.Parse(req.URL)
	if u.Query().Get("device_id") != "111222333" {
		t.Fatalf("device_id = %q, want unified identity", u.Query().Get("device_id"))
	}
	body := f.bodies[0]
	biz := body["biz_param"].(map[string]any)
	if biz["need_all_video_definition"] != false {
		t.Fatalf("need_all = %v, want false", biz["need_all_video_definition"])
	}
	if v, ok := biz["detail_page_version"]; !ok || v != nil {
		t.Fatalf("detail_page_version = %v present=%v, want null", v, ok)
	}
	mixed := body["mixed_video_id_map"].(map[string]any)
	bucket, ok := mixed["1"].([]any)
	if !ok || len(bucket) != 4 {
		t.Fatalf("mixed = %v, want key \"1\" with 4 ids", mixed)
	}
	// 切到后续集：缓存命中，零新请求。
	pb, err := c.ResolvePlayback(context.Background(), ids[2], PlaybackOptions{})
	if err != nil || pb == nil || len(pb.Streams) == 0 {
		t.Fatalf("cached resolve pb=%v err=%v", pb, err)
	}
	if f.count() != 1 {
		t.Fatalf("requests after cached resolve = %d, want still 1", f.count())
	}
	// 再次预取同窗：缓存新鲜，不重复请求。
	if _, errs := c.PrefetchPlayback(context.Background(), window); len(errs) != 0 {
		t.Fatalf("second prefetch errs=%v", errs)
	}
	if f.count() != 1 {
		t.Fatalf("requests after fresh re-prefetch = %d, want still 1", f.count())
	}
	// RefreshModel 绕过缓存现场重取（批量一发），x-reading-request 换新。
	if _, errs := c.ResolvePlaybackBatchWithOptions(context.Background(), window, PlaybackOptions{RefreshModel: true}); len(errs) != 0 {
		t.Fatalf("refresh batch errs=%v", errs)
	}
	if f.count() != 2 {
		t.Fatalf("requests after refresh = %d, want 2", f.count())
	}
	if f.reqs[0].Headers["x-reading-request"] == f.reqs[1].Headers["x-reading-request"] {
		t.Fatal("x-reading-request reused across batch requests")
	}
}

// 投机预取批量空发放：只发一发、不逐集整链回退，错误如实返回。
func TestPrefetchSpeculativeEmptyNoPerEpisodeChain(t *testing.T) {
	f := &batchFake{empty: true, expireIn: 3600}
	c := batchClient(t, f)
	got, errs := c.PrefetchPlayback(context.Background(),
		[]string{"7100000000000201", "7100000000000202", "7100000000000203"})
	if len(got) != 0 || len(errs) != 3 {
		t.Fatalf("got=%d errs=%v, want 0/3", len(got), errs)
	}
	if f.count() != 1 {
		t.Fatalf("requests = %d, want 1 (no per-episode chain on speculative)", f.count())
	}
}

// 模型缓存 TTL：临近过期不存、过期淘汰、续期窗口内批量重取、
// 续期失败保留旧模型。
func TestPlaybackModelCacheTTLAndRenew(t *testing.T) {
	f := &batchFake{expireIn: 3600}
	c := batchClient(t, f)
	now := time.Now()
	// 地址 30 秒后过期（余量 60 秒内）：不进缓存。
	c.storePlaybackModel("7100000000000201", &model.Playback{
		EpisodeID: "7100000000000201", ExpiresAt: now.Unix() + 30,
		Streams: []model.Stream{{URL: "https://media.invalid/x.mp4"}},
	})
	if c.cachedPlaybackModel("7100000000000201") != nil {
		t.Fatal("near-expiry model must not be cached")
	}
	// 续期窗口：剩余有效期 2 分钟的缓存，预取触发一发续期。
	c.storePlaybackModel("7100000000000202", &model.Playback{
		EpisodeID: "7100000000000202", ExpiresAt: now.Unix() + 180,
		Streams: []model.Stream{{URL: "https://media.invalid/old.mp4"}},
	})
	got, errs := c.PrefetchPlayback(context.Background(), []string{"7100000000000202"})
	if len(errs) != 0 || got["7100000000000202"] == nil {
		t.Fatalf("renew got=%v errs=%v", got, errs)
	}
	if f.count() != 1 {
		t.Fatalf("renew requests = %d, want 1", f.count())
	}
	if got["7100000000000202"].Streams[0].URL == "https://media.invalid/old.mp4" {
		t.Fatal("renew must replace the stale model")
	}
	// 续期失败保留旧模型：再放一份临近过期的，批量空发放。
	c.storePlaybackModel("7100000000000203", &model.Playback{
		EpisodeID: "7100000000000203", ExpiresAt: time.Now().Unix() + 180,
		Streams: []model.Stream{{URL: "https://media.invalid/keep.mp4"}},
	})
	f.mu.Lock()
	f.empty = true
	f.mu.Unlock()
	// 批量通道刚成功过、未 down，这发会真打并空返。
	got, errs = c.PrefetchPlayback(context.Background(), []string{"7100000000000203"})
	if len(errs) != 0 || got["7100000000000203"] == nil ||
		got["7100000000000203"].Streams[0].URL != "https://media.invalid/keep.mp4" {
		t.Fatalf("renew-failure must keep stale model: got=%v errs=%v", got, errs)
	}
	// 过期淘汰：手动把条目有效期拨到过去。
	cache := c.modelCache()
	cache.mu.Lock()
	e := cache.entries["7100000000000203"]
	e.validUntil = time.Now().Add(-time.Second)
	cache.entries["7100000000000203"] = e
	cache.mu.Unlock()
	if c.cachedPlaybackModel("7100000000000203") != nil {
		t.Fatal("expired model must be evicted")
	}
}

func TestPlaybackWindow(t *testing.T) {
	ids := []string{"1", "2", "3", "4", "5"}
	if w := PlaybackWindow(ids, 1, 2); len(w) != 3 || w[0] != "2" || w[2] != "4" {
		t.Fatalf("window = %v, want [2 3 4]", w)
	}
	if w := PlaybackWindow(ids, 4, 3); len(w) != 1 || w[0] != "5" {
		t.Fatalf("tail window = %v, want [5]", w)
	}
	if w := PlaybackWindow(ids, 9, 3); w != nil {
		t.Fatalf("out-of-range window = %v, want nil", w)
	}
}
