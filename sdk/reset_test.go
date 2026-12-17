package sdk_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/adapters/httptransport"
	"github.com/beilunyang/openhongguo/adapters/memstore"
	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk"
)

// devicePerRequest 模拟服务端：累计注册数不超过 emptyFor 时，
// 所有取流通道（multi/tab/单集）都返回空结果；累计注册数不超过
// rejectFor 时搜索报设备被拒。注册计数只应包含首次统一注册与
// 用户手动重置，任何失败都不得让它自动增加。
type devicePerRequest struct {
	mu        sync.Mutex
	registers int
	playbacks int
	emptyFor  int
	rejectFor int
	searchErr bool
}

func (s *devicePerRequest) handler(t *testing.T) http.Handler {
	reg := fixture(t, "register-response.json")
	clear := fixture(t, "clear-playback.json")
	search := fixture(t, "search-response.json")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case protocol.PathRegister:
			s.registers++
			w.Header().Add("Set-Cookie", "ttreq=fixture-ticket; Path=/")
			_, _ = w.Write(reg)
		case protocol.PathPlayback, protocol.PathPlaybackMobileV5, protocol.PathPlaybackMulti, fmt.Sprintf(protocol.PathPlaybackMultiV2Fmt, "player"), fmt.Sprintf(protocol.PathPlaybackMultiV2Fmt, "preload"), fmt.Sprintf(protocol.PathPlaybackMultiV2Fmt, "default"), fmt.Sprintf(protocol.PathPlaybackMultiV2Fmt, "detail"), protocol.PathVideoTabMulti, protocol.PathVideoTabModel:
			s.playbacks++
			if s.registers <= s.emptyFor {
				return
			}
			_, _ = w.Write(clear)
		case protocol.PathSearch:
			if s.searchErr {
				return
			}
			if s.registers <= s.rejectFor {
				_, _ = w.Write([]byte(`{"BaseResp":{"StatusCode":263175}}`))
				return
			}
			_, _ = w.Write(search)
		default:
			http.NotFound(w, r)
		}
	})
}

// syncLog 是可并发写入的 Logger。
type syncLog struct {
	mu    sync.Mutex
	lines []string
}

func (l *syncLog) Printf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func resetClient(t *testing.T, h http.Handler, resets *int) (*sdk.Client, *syncLog) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	logs := &syncLog{}
	autoRotateOff := false
	client, err := sdk.NewClient(sdk.Options{
		Transport: httptransport.New(), ProfileStore: memstore.New(),
		APIOrigin: srv.URL, RegisterOrigin: srv.URL, DistributionOrigin: srv.URL,
		Logger: logs, DeviceResets: resets, ProbationWindow: -1,
		// 本文件验的是关轮换时的旧行为（手动重置提示）；自动
		// 轮换默认开，其行为在 rotation_internal_test.go 验。
		AutoRotateIdentity: &autoRotateOff,
		Clock:              func() time.Time { return time.UnixMilli(1_700_000_000_123).UTC() },
	})
	if err != nil {
		t.Fatal(err)
	}
	return client, logs
}

func TestUnifiedIdentitySharedByCatalogAndPlayback(t *testing.T) {
	// 目录与播放共用一台持久化统一身份：搜索 + 播放只注册一次。
	s := &devicePerRequest{}
	client, _ := resetClient(t, s.handler(t), nil)
	if _, err := client.Search(context.Background(), "短剧", sdk.SearchOptions{}); err != nil {
		t.Fatal(err)
	}
	pb, err := client.ResolvePlayback(context.Background(), "7100000000000201", sdk.PlaybackOptions{})
	if err != nil || pb == nil {
		t.Fatalf("pb = %v err = %v", pb, err)
	}
	if s.registers != 1 {
		t.Fatalf("registers = %d, want exactly 1 unified registration", s.registers)
	}
}

func TestEmptyPlaybackNoRotateWhenDisabledPromptsOnSecondRound(t *testing.T) {
	// 关轮换时整轮播放全空不换身份：第一轮原样报错，第二轮
	// 才提示用户手动重置；两轮注册数始终为 1。
	s := &devicePerRequest{emptyFor: 99}
	client, _ := resetClient(t, s.handler(t), nil)
	_, err := client.ResolvePlayback(context.Background(), "7100000000000201", sdk.PlaybackOptions{})
	if !errors.Is(err, sdk.ErrAnonymousLimited) || errors.Is(err, sdk.ErrManualResetRecommended) {
		t.Fatalf("first round err = %v, want plain anonymous limited", err)
	}
	if s.registers != 1 {
		t.Fatalf("registers after first round = %d, want 1", s.registers)
	}
	_, err = client.ResolvePlayback(context.Background(), "7100000000000201", sdk.PlaybackOptions{})
	if !errors.Is(err, sdk.ErrManualResetRecommended) || !errors.Is(err, sdk.ErrAnonymousLimited) {
		t.Fatalf("second round err = %v, want manual reset recommended", err)
	}
	if s.registers != 1 {
		t.Fatalf("registers after second round = %d, want 1 (no auto rotation)", s.registers)
	}
}

func TestDeviceResetsOptionIgnored(t *testing.T) {
	// 已废弃的 DeviceResets 无论取何值都不影响轮换开关。
	s := &devicePerRequest{emptyFor: 99}
	client, _ := resetClient(t, s.handler(t), sdk.Int(5))
	_, err := client.ResolvePlayback(context.Background(), "7100000000000201", sdk.PlaybackOptions{})
	if !errors.Is(err, sdk.ErrAnonymousLimited) || s.registers != 1 {
		t.Fatalf("err = %v registers = %d, want anonymous limited with 1 registration", err, s.registers)
	}
}

func TestEmptyReadOutsidePlaybackKeepsDevice(t *testing.T) {
	s := &devicePerRequest{searchErr: true}
	client, _ := resetClient(t, s.handler(t), nil)
	_, err := client.Search(context.Background(), "短剧", sdk.SearchOptions{})
	if !errors.Is(err, sdk.ErrAnonymousLimited) || s.registers != 1 {
		t.Fatalf("err = %v registers = %d", err, s.registers)
	}
}

func TestRejectedDevicePromptsManualResetOnly(t *testing.T) {
	// 确定设备拒绝不自动换身份，只提示手动重置；用户手动重置后
	// 才注册第二台并恢复。
	s := &devicePerRequest{rejectFor: 1}
	client, _ := resetClient(t, s.handler(t), nil)
	_, err := client.Search(context.Background(), "短剧", sdk.SearchOptions{})
	if !errors.Is(err, sdk.ErrManualResetRecommended) || !errors.Is(err, sdk.ErrDeviceRejected) {
		t.Fatalf("err = %v, want manual reset recommended wrapping device rejected", err)
	}
	if s.registers != 1 {
		t.Fatalf("registers = %d, want 1 before manual reset", s.registers)
	}
	if err := client.ResetDevice(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.registers != 2 {
		t.Fatalf("registers = %d, want 2 after manual reset", s.registers)
	}
	if _, err := client.Search(context.Background(), "短剧", sdk.SearchOptions{}); err != nil {
		t.Fatal(err)
	}
	if s.registers != 2 {
		t.Fatalf("registers = %d, want still 2", s.registers)
	}
}

func TestConcurrentPlaybackFailuresNeverRegister(t *testing.T) {
	// 并发整轮全空同样不注册新身份：8 个并发失败共享同一台
	// 统一身份，注册数始终为 1。
	s := &devicePerRequest{emptyFor: 99}
	client, _ := resetClient(t, s.handler(t), nil)
	if _, err := client.Search(context.Background(), "短剧", sdk.SearchOptions{}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := client.ResolvePlayback(context.Background(), "7100000000000201", sdk.PlaybackOptions{})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if !errors.Is(err, sdk.ErrAnonymousLimited) {
			t.Fatalf("err = %v, want anonymous limited", err)
		}
	}
	if s.registers != 1 {
		t.Fatalf("registers = %d, want 1", s.registers)
	}
}
