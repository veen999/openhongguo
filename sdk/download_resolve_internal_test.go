package sdk

// 下载取址内部测试：动态序（首选最前、AB 定链首）
// 2026-12-16）；videoModelV5 overlay 降尾部不再每集白打。

import (
	"context"
	"strings"
	"sync"
	"testing"
)

// playerOnlyStubTransport 只在 player 通道发模型，其余空发放。
// videomodelv5 与 player 同路径，靠画像参数区分：player 按目录
// 画像呈现（channel=xiaomi_8662_64），v5 是 Redmi overlay
// （channel=update_64）。
type playerOnlyStubTransport struct {
	mu    sync.Mutex
	paths []string
}

func (s *playerOnlyStubTransport) Do(_ context.Context, req *Request) (*Response, error) {
	s.mu.Lock()
	s.paths = append(s.paths, req.URL)
	s.mu.Unlock()
	if strings.Contains(req.URL, "/novel/player/video_model/v1/") &&
		strings.Contains(req.URL, "channel=xiaomi_8662_64") {
		return &Response{StatusCode: 200, Headers: map[string]string{}, Body: []byte(tabModelJSON)}, nil
	}
	return &Response{StatusCode: 200, Headers: map[string]string{}}, nil
}

func playerOnlyClient(t *testing.T, stub *playerOnlyStubTransport) *Client {
	t.Helper()
	old := docV5RetryDelay
	docV5RetryDelay = 0
	t.Cleanup(func() { docV5RetryDelay = old })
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

// TestDownloadResolveDynamicOrder 下载取址动态序
// 两发空返后 player 次之命中，不逐集烧 overlay 空返。
func TestDownloadResolveDynamicOrder(t *testing.T) {
	stub := &playerOnlyStubTransport{}
	c := playerOnlyClient(t, stub)
	pb, err := c.resolvePlaybackChain(
		context.Background(), "7100000000000201", SigningModeLocal,
		PlaybackOptions{ForDownload: true},
	)
	if err != nil || pb == nil {
		t.Fatalf("pb = %v err = %v, want model from player channel", pb, err)
	}
	stub.mu.Lock()
	defer stub.mu.Unlock()
	if len(stub.paths) != 1 || !strings.Contains(stub.paths[0], "/novel/player/video_model/v1/") {
		t.Fatalf("requests = %v, want player first (shape order, no config/preferred)", stub.paths)
	}
}

// TestPlaybackResolveDynamicOrderCatalog 目录形状身份播放取址
// 形状序 player 首发命中。
func TestPlaybackResolveDynamicOrderCatalog(t *testing.T) {
	stub := &playerOnlyStubTransport{}
	c := playerOnlyClient(t, stub)
	pb, err := c.resolvePlaybackChain(
		context.Background(), "7100000000000201", SigningModeLocal,
		PlaybackOptions{},
	)
	if err != nil || pb == nil {
		t.Fatalf("pb = %v err = %v, want model eventually from player channel", pb, err)
	}
	stub.mu.Lock()
	defer stub.mu.Unlock()
	if len(stub.paths) != 1 || !strings.Contains(stub.paths[0], "/novel/player/video_model/v1/") {
		t.Fatalf("requests = %v, want player first (shape order, no config/preferred)", stub.paths)
	}
}
