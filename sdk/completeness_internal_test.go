package sdk

// 取数完整性修复的内部测试：手动重置清理身份绑定状态、取址链
// 补试被健康计划跳过的通道、后台复核顺序补探尾部通道。

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// TestResetDeviceClearsIdentityBoundState 新身份不继承旧身份的
// video_detail 冷却、内容键、AB 配置快照与排队探测；内容事实
// 缓存（分集时长）保留。
func TestResetDeviceClearsIdentityBoundState(t *testing.T) {
	store := &identityTestStore{p: legacyProfile()}
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			if strings.Contains(req.URL, "device_register") {
				return &Response{StatusCode: 200, Headers: map[string]string{},
					Body: []byte(`{"device_id_str":"999888777","install_id_str":"666555444","device_token":"tok"}`)}, nil
			}
			return jsonResponse(200, map[string]any{"code": 0}), nil
		}},
		ProfileStore: store,
	})
	if err != nil {
		t.Fatal(err)
	}
	c.videoDetailDownUntilMs.Store(c.clock().Add(30 * time.Minute).UnixMilli())
	c.contentKeys = map[string]string{"111222333": "old-key"}
	c.configSnap = &ConfigSnapshot{DrSceneEnabled: true}
	c.localProbeAgain.Store(true)
	c.localProbeAgainConfirm.Store(true)
	c.localProbeAgainEpisode.Store("7100000000000201")
	c.guessSession = &guessSession{seriesID: "7100000000000101"}
	c.channels.recordEmpty(channelTabMulti, c.clock())
	c.durations.put([]model.Episode{{ID: "7100000000000201", Duration: 90 * time.Second}})

	if err := c.ResetDevice(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := c.videoDetailDownUntilMs.Load(); got != 0 {
		t.Fatalf("videoDetailDownUntilMs = %d, want 0 after manual reset", got)
	}
	if len(c.contentKeys) != 0 {
		t.Fatalf("contentKeys = %v, want cleared", c.contentKeys)
	}
	if c.configSnap != nil {
		t.Fatalf("configSnap = %+v, want cleared", c.configSnap)
	}
	if c.localProbeAgain.Load() || c.localProbeAgainConfirm.Load() {
		t.Fatal("queued local probes must be cleared on reset")
	}
	if ep, _ := c.localProbeAgainEpisode.Load().(string); ep != "" {
		t.Fatalf("queued probe episode = %q, want cleared", ep)
	}
	if c.guessSession != nil {
		t.Fatal("guess session must be cleared on reset")
	}
	if c.channels.isDown(channelTabMulti, c.clock()) {
		t.Fatal("channel health must be cleared on reset")
	}
	if _, ok := c.durations.get("7100000000000201"); !ok {
		t.Fatal("episode duration cache is a content fact and must survive reset")
	}
}

// playbackStubTransport 记录请求路径顺序；只有 tab 单集通道
// （video_tab/video_model）发模型，其余通道空响应。
type playbackStubTransport struct {
	mu    sync.Mutex
	paths []string
}

func (s *playbackStubTransport) Do(_ context.Context, req *Request) (*Response, error) {
	s.mu.Lock()
	s.paths = append(s.paths, req.URL)
	s.mu.Unlock()
	if strings.Contains(req.URL, "video_tab/video_model") {
		return &Response{StatusCode: 200, Headers: map[string]string{}, Body: []byte(tabModelJSON)}, nil
	}
	// 200 空响应体 = 空发放（ErrAnonymousLimited）。
	return &Response{StatusCode: 200, Headers: map[string]string{}}, nil
}

func playbackStubClient(t *testing.T, stub *playbackStubTransport) *Client {
	t.Helper()
	c, err := NewClient(Options{
		Transport:    stub,
		ProfileStore: &identityTestStore{p: legacyProfile()},
		APIOrigin:    "https://example.invalid",
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestResolveChainRetriesSkippedChannel 整轮按健康计划失败后，
// 被跳过的通道（此处 tab 标 down）同身份补试一次：它是唯一
// 发放通道时取址仍成功，而不是整链失败。
func TestResolveChainRetriesSkippedChannel(t *testing.T) {
	stub := &playbackStubTransport{}
	c := playbackStubClient(t, stub)
	c.channels.recordEmpty(channelTab, c.clock())
	pb, err := c.resolvePlaybackChain(context.Background(), "7100000000000201", SigningModeLocal, PlaybackOptions{})
	if err != nil || pb == nil {
		t.Fatalf("pb = %v err = %v, want model from skipped tab channel retry", pb, err)
	}
	stub.mu.Lock()
	defer stub.mu.Unlock()
	tabHits := 0
	for _, u := range stub.paths {
		if strings.Contains(u, "video_tab/video_model") {
			tabHits++
		}
	}
	if tabHits != 1 {
		t.Fatalf("tab requests = %d, want exactly 1 (the skipped-channel retry); paths=%v", tabHits, stub.paths)
	}
	if last := stub.paths[len(stub.paths)-1]; !strings.Contains(last, "video_tab/video_model") {
		t.Fatalf("last request = %s, want tab retry after first pass failed", last)
	}
}

// TestFullProbeChannelOrderTailAfterHead 后台复核顺序与真实取址
// 链完全同序：目录形状身份一致形状通道在前、videoModelV5 殿后；
// 快速检测头部是全序前三条。
func TestFullProbeChannelOrderTailAfterHead(t *testing.T) {
	c := healthTestClient()
	head := c.probeChannelOrder(registrationCatalog)
	if len(head) != 3 {
		t.Fatalf("head order = %v, want 3 channels", head)
	}
	full := c.fullProbeChannelOrder(registrationCatalog)
	want := []string{channelDocV5, channelPlayer, channelPlayerDL4, channelPlayerV1, channelTabMulti, channelMobileSparse,
		channelLegacyPreload, channelMultiV2, channelMulti, channelTab,
		channelLegacyDefault, channelLegacyDetail, channelVideoModelV5}
	if len(full) != len(want) {
		t.Fatalf("full order = %v, want %v", full, want)
	}
	for i := range want {
		if full[i] != want[i] {
			t.Fatalf("full order = %v, want %v", full, want)
		}
	}
	for i := range head {
		if head[i] != full[i] {
			t.Fatalf("head %v is not full prefix %v", head, full)
		}
	}
	// 首选置前对所有通道生效，其余相对顺序稳定、v5 仍殿后。
	c.channels.recordSuccess(channelTabMulti, healthT0, "")
	full = c.fullProbeChannelOrder(registrationCatalog)
	if full[0] != channelTabMulti || full[len(full)-1] != channelVideoModelV5 {
		t.Fatalf("full order with preferred tabmulti = %v", full)
	}
}

// TestLocalChannelsAliveProbesTailChannels 头部全空、只有尾部
// tab 发放时，后台复核顺序探完整链并判本地可用，不误判全灭。
func TestLocalChannelsAliveProbesTailChannels(t *testing.T) {
	stub := &playbackStubTransport{}
	c := playbackStubClient(t, stub)
	c.probationWindow = -1
	if !c.localChannelsAlive(context.Background(), "7100000000000201") {
		t.Fatal("localChannelsAlive = false, want true via tail tab channel")
	}
	stub.mu.Lock()
	defer stub.mu.Unlock()
	if len(stub.paths) == 0 {
		t.Fatal("no probe requests recorded")
	}
	if last := stub.paths[len(stub.paths)-1]; !strings.Contains(last, "video_tab/video_model") {
		t.Fatalf("last probe = %s, want tail tab channel; paths=%v", last, stub.paths)
	}
	// 头部与尾部都探过（顺序单发、任一发放即停）：tab 之前
	// 至少有头部与 multi 尾部通道的请求。
	joined := strings.Join(stub.paths, "\n")
	for _, marker := range []string{"multi_video_model", "video_tab/multi_video_model"} {
		if !strings.Contains(joined, marker) {
			t.Fatalf("probe paths missing %s: %v", marker, stub.paths)
		}
	}
}
