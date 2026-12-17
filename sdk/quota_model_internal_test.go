package sdk

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// 目录与播放共用同一身份（hongguoTV 口径，无 scratch 隔离）：
// video_detail / multi_video_detail 单查与批量 / 弹幕时长详情
// 全部出示主身份，不额外注册；x-tt-dt 恒空、不出示 token。
func TestCatalogReadsUseMainIdentity(t *testing.T) {
	series, err := os.ReadFile(filepath.Join("..", "testdata", "protocol", "series-response.json"))
	if err != nil {
		t.Fatal(err)
	}
	batch, err := os.ReadFile(filepath.Join("..", "testdata", "protocol", "series-batch.json"))
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	registers := 0
	deviceByPath := map[string][]string{}
	var ttDT []string
	store := &identityTestStore{p: legacyProfile()}
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			u, _ := url.Parse(req.URL)
			mu.Lock()
			defer mu.Unlock()
			switch u.Path {
			case protocol.PathRegister:
				registers++
				return &Response{StatusCode: 200, Headers: map[string]string{}, Body: []byte("{}")}, nil
			case protocol.PathSeries:
				deviceByPath[u.Path] = append(deviceByPath[u.Path], u.Query().Get("device_id"))
				ttDT = append(ttDT, req.Headers["x-tt-dt"])
				return &Response{StatusCode: 200, Headers: map[string]string{}, Body: series}, nil
			case protocol.PathSeriesBatch:
				deviceByPath[u.Path] = append(deviceByPath[u.Path], u.Query().Get("device_id"))
				ttDT = append(ttDT, req.Headers["x-tt-dt"])
				return &Response{StatusCode: 200, Headers: map[string]string{}, Body: batch}, nil
			}
			return &Response{StatusCode: 404, Headers: map[string]string{}, Body: []byte("{}")}, nil
		}},
		ProfileStore: store, APIOrigin: "https://api.example", RegisterOrigin: "https://reg.example",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := c.GetSeries(ctx, "7100000000000101"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetSeriesDetailV1(ctx, "7100000000000101"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetSeriesBatch(ctx, []string{"7100000000000101"}); err != nil {
		t.Fatal(err)
	}
	c.durations = durationCache{}
	if _, err := c.episodeDuration(ctx, "7100000000000101", "7100000000000201"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if registers != 0 {
		t.Fatalf("registers = %d, want 0 (no scratch registration)", registers)
	}
	for path, devices := range deviceByPath {
		for _, d := range devices {
			if d != "111222333" {
				t.Fatalf("%s device_id = %s, want main identity 111222333", path, d)
			}
		}
	}
	if len(deviceByPath[protocol.PathSeries]) == 0 || len(deviceByPath[protocol.PathSeriesBatch]) < 2 {
		t.Fatalf("player catalog requests = %v, want video_detail + multi single/batch", deviceByPath)
	}
	for _, v := range ttDT {
		if v != "token-legacy" {
			t.Fatalf("x-tt-dt = %q, want real device_token (official presentation)", v)
		}
	}
}

type logFunc func(format string, args ...any)

func (f logFunc) Printf(format string, args ...any) { f(format, args...) }

// docV5 成功不预轮换（docV5 同身份可多次连发）：连续取址
// 同身份复用，注册只发生一次。
func TestDocV5SuccessNoPreRotation(t *testing.T) {
	s := &rotationServer{emptyFor: 0, docV5Only: true}
	client := rotationClient(t, s, nil)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if _, err := client.ResolvePlayback(ctx, "7100000000000201", PlaybackOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, errs := client.ResolvePlaybackBatch(ctx, []string{"7100000000000201"}); len(errs) != 0 {
		t.Fatalf("batch errs=%v", errs)
	}
	if s.registers != 1 {
		t.Fatalf("registers = %d, want 1 (same identity reused after docV5 success)", s.registers)
	}
	// docV5 复合通道成功记其子通道首选（playerv1）；关键是
	// 可多次发放通道可首选、PLAYER 不可。
	if pref, _ := client.channels.preferredChannel(client.clock()); pref == "" || pref == channelPlayer {
		t.Fatalf("preferred = %q, want a multi-issue channel, not player/empty", pref)
	}
}

// PLAYER 单次发放成功也不预轮换、永不首选（2026-12-16 身份
// 复用裁定，参照 hongguoTV 单身份复用/Veyra 长复用）：连续
// 多集同身份复用、注册只一次；重启后存量 quota_spent=true 与
// 首选=player 一律忽略/丢弃，第一集仍同身份不轮换。
func TestPlayerSuccessNoPreRotationIdentityReused(t *testing.T) {
	s := &rotationServer{emptyFor: 0, playerOnly: true}
	store := &rotationMemStore{}
	mk := func() *Client {
		c, err := NewClient(Options{
			Transport: s.transport(t), ProfileStore: store,
			APIOrigin: "https://api.example", RegisterOrigin: "https://reg.example", DistributionOrigin: "https://api.example",
			ProbationWindow: -1, Logger: rotationLog{t},
		})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	c1 := mk()
	for i := 0; i < 3; i++ {
		if _, err := c1.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	if s.registers != 1 {
		t.Fatalf("registers = %d, want 1 (identity reused across episodes after PLAYER success)", s.registers)
	}
	if pref, _ := c1.channels.preferredChannel(c1.clock()); pref == channelPlayer {
		t.Fatal("PLAYER must never become preferred")
	}
	if err := c1.flushIdentityState(context.Background()); err != nil {
		t.Fatal(err)
	}
	if store.profile.State.QuotaSpent {
		t.Fatal("quota_spent must persist false")
	}
	// 旧档案存量：quota_spent=true + 首选 player，装载须忽略。
	store.profile.State.QuotaSpent = true
	store.profile.State.ChannelPreferred = channelPlayer
	c2 := mk()
	if _, err := c2.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{}); err != nil {
		t.Fatal(err)
	}
	if s.registers != 1 {
		t.Fatalf("registers = %d, want 1 (legacy quota_spent/preferred=player must not rotate)", s.registers)
	}
	if pref, _ := c2.channels.preferredChannel(c2.clock()); pref == channelPlayer {
		t.Fatal("persisted preferred=player must be dropped on restore")
	}
}

// PLAYER 永不首选：成功只清 down、不抢已有首选；restore 丢弃
// 存量首选 player；链序也不把存量 player 置前。
func TestPlayerNeverPreferred(t *testing.T) {
	var h channelHealth
	now := healthT0
	h.recordSuccess(channelDocV5, now, "")
	h.recordSuccess(channelPlayer, now, "")
	if pref, _ := h.preferredChannel(now); pref != channelDocV5 {
		t.Fatalf("preferred = %q, want docv5 retained after PLAYER success", pref)
	}
	var h2 channelHealth
	h2.recordSuccess(channelPlayer, now, "")
	if pref, _ := h2.preferredChannel(now); pref != "" {
		t.Fatalf("preferred = %q, want empty after PLAYER-only success", pref)
	}
	var h3 channelHealth
	h3.restore(channelPlayer, "V1", nil)
	if pref, _ := h3.preferredChannel(now); pref != "" {
		t.Fatalf("restored preferred = %q, want player dropped", pref)
	}
	if order := resolveChainOrder(registrationCatalog, channelPlayer, "", "V1", false); order[0] == channelPlayer {
		t.Fatalf("chain order = %v, want AB head, not legacy preferred player", order)
	}
}

// 单轮整链纯空不轮换（hongguoTV 被动轮换口径）：第一轮全空
// 同身份第二轮命中即返回，零注册、零轮换。
func TestSingleAllEmptyRoundNoRotation(t *testing.T) {
	s := &rotationServer{emptyFor: 0}
	client := rotationClient(t, s, nil)
	attempts := 0
	pb, err, rotated := client.resolveLocalWithRotation(context.Background(), func() (*model.Playback, error, bool) {
		attempts++
		if attempts == 1 {
			return nil, ErrAnonymousLimited, true
		}
		return &model.Playback{}, nil, false
	}, true)
	if pb == nil || err != nil || rotated {
		t.Fatalf("pb=%v err=%v rotated=%v, want same-identity recovery, no rotation", pb, err, rotated)
	}
	if attempts != 2 || s.registers != 0 {
		t.Fatalf("attempts=%d registers=%d, want 2 attempts, 0 registrations", attempts, s.registers)
	}
}

// 连续两轮整链纯空才轮换：fake attempt 前两轮全空（第二轮
// 开始时仍未注册新身份）、轮换后第三轮成功。
func TestTwoAllEmptyRoundsRotate(t *testing.T) {
	s := &rotationServer{emptyFor: 0}
	client := rotationClient(t, s, nil)
	attempts := 0
	registersAtSecondRound := -1
	pb, err, rotated := client.resolveLocalWithRotation(context.Background(), func() (*model.Playback, error, bool) {
		attempts++
		if attempts == 2 {
			registersAtSecondRound = s.registers
		}
		if attempts <= 2 {
			return nil, ErrAnonymousLimited, true
		}
		return &model.Playback{}, nil, false
	}, true)
	if pb == nil || err != nil || !rotated {
		t.Fatalf("pb=%v err=%v rotated=%v", pb, err, rotated)
	}
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3 (2 all-empty rounds, rotate, retry)", attempts)
	}
	if registersAtSecondRound != 0 {
		t.Fatalf("registers at second round = %d, want 0 (no rotation after single all-empty round)", registersAtSecondRound)
	}
	if s.registers != 1 {
		t.Fatalf("registers = %d, want 1 (single rotation registration)", s.registers)
	}
}

// 投机取址（预加载）全空不轮换：编排层 allowRotation=false
// 单遍即返；ResolvePlayback Speculative 整链全空也只注册
// 初始身份、零轮换，前台同条件则轮换（见 rotation 测试）。
func TestSpeculativeAllEmptyNoRotation(t *testing.T) {
	s := &rotationServer{emptyFor: 99}
	client := rotationClient(t, s, nil)
	attempts := 0
	_, err, rotated := client.resolveLocalWithRotation(context.Background(), func() (*model.Playback, error, bool) {
		attempts++
		return nil, ErrAnonymousLimited, true
	}, false)
	if err == nil || rotated || attempts != 1 {
		t.Fatalf("err=%v rotated=%v attempts=%d, want single speculative pass, no rotation", err, rotated, attempts)
	}
	if _, err := client.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{Speculative: true}); err == nil {
		t.Fatal("want speculative failure when always empty")
	}
	if s.registers != 1 || client.autoRotationCount() != 0 {
		t.Fatalf("registers=%d rotations=%d, want initial identity only, no rotation", s.registers, client.autoRotationCount())
	}
}

// 自动轮换保留动态首选：清掉首选等于废掉「成功通道最前」
// 用户规则；手动重置才清。
func TestAutoRotationPreservesPreferredChannel(t *testing.T) {
	s := &rotationServer{emptyFor: 0, docV5Only: true}
	client := rotationClient(t, s, nil)
	if _, err := client.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{}); err != nil {
		t.Fatal(err)
	}
	pref, _ := client.channels.preferredChannel(client.clock())
	if pref == "" {
		t.Fatal("preferred must be recorded after success")
	}
	// 下一集同身份复用（docV5 成功不预轮换），首选仍最前；
	// 全空轮换后同样保留。
	if _, err := client.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{}); err != nil {
		t.Fatal(err)
	}
	if s.registers != 1 {
		t.Fatalf("registers = %d, want 1 (no pre-rotation after docV5 success)", s.registers)
	}
	if err := client.rotateIdentity(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := client.probeChannelOrder(registrationCatalog); got[0] != pref {
		t.Fatalf("head after rotation = %v, want preferred %s frontmost", got, pref)
	}
	// 手动重置清首选。
	if err := client.ResetDevice(context.Background()); err != nil {
		t.Fatal(err)
	}
	if pref, _ := client.channels.preferredChannel(client.clock()); pref != "" {
		t.Fatalf("preferred after manual reset = %q, want cleared", pref)
	}
}
