package sdk

// 下载取址内部测试：目录形状身份播放与下载取址都是一致形状
// 的 player 通道（/novel/player/video_model/v1/）在链首，首发
// 命中零浪费；videoModelV5 overlay 降尾部不再每集白打。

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

// TestDownloadResolvePlayerChannelFirst 下载取址第一请求就是
// player 通道且一次命中，不再逐集烧 overlay 空返。
func TestDownloadResolvePlayerChannelFirst(t *testing.T) {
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
	if len(stub.paths) != 1 || !strings.Contains(stub.paths[0], "channel=xiaomi_8662_64") {
		t.Fatalf("requests = %v, want exactly one player request first", stub.paths)
	}
}

// TestPlaybackResolvePlayerFirstCatalog 目录形状身份播放取址
// player 在链首，一次命中，不先打 overlay 空返。
func TestPlaybackResolvePlayerFirstCatalog(t *testing.T) {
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
	if len(stub.paths) != 1 || !strings.Contains(stub.paths[0], "channel=xiaomi_8662_64") {
		t.Fatalf("requests = %v, want exactly one player request first", stub.paths)
	}
}
