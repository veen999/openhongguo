package sdk

import (
	"context"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// 身份被确定拒绝必须报 identity（本地/unidbg 共用同一身份，换
// 计算方式救不了），不能误标算法/远程服务问题；frida 用服务方
// 身份，其硬错误仍归远程服务。
func TestProbeErrorKindIdentity(t *testing.T) {
	ctx := context.Background()
	if got := probeErrorKind(ctx, SigningModeLocal, ErrDeviceRejected); got != "identity" {
		t.Fatalf("local device rejected: got %q, want identity", got)
	}
	if got := probeErrorKind(ctx, SigningModeUnidbg, ErrDeviceRejected); got != "identity" {
		t.Fatalf("unidbg device rejected: got %q, want identity", got)
	}
	if got := probeErrorKind(ctx, SigningModeFrida, ErrDeviceRejected); got != "unreachable" {
		t.Fatalf("frida device rejected: got %q, want unreachable", got)
	}
	if got := probeErrorKind(ctx, SigningModeLocal, ErrAnonymousLimited); got != "empty" {
		t.Fatalf("local empty: got %q, want empty", got)
	}
}

// 竖屏 1080×1920 在接口里标作 "1080p"：标签必须取短边，
// 不能按高度报成 1920P（用户报障 2026-11-25）。
func TestMaxDefinitionLabelUsesShortSide(t *testing.T) {
	pb := &model.Playback{Streams: []model.Stream{
		{Definition: "720p", Width: 720, Height: 1280},
		{Definition: "1080p", Width: 1080, Height: 1920},
	}}
	if got := maxDefinitionLabel(pb); got != "1080P" {
		t.Fatalf("portrait ladder: got %q, want 1080P", got)
	}
	landscape := &model.Playback{Streams: []model.Stream{
		{Definition: "1080p", Width: 1920, Height: 1080},
	}}
	if got := maxDefinitionLabel(landscape); got != "1080P" {
		t.Fatalf("landscape ladder: got %q, want 1080P", got)
	}
	labelOnly := &model.Playback{Streams: []model.Stream{
		{Definition: "720p"},
	}}
	if got := maxDefinitionLabel(labelOnly); got != "720P" {
		t.Fatalf("label-only ladder: got %q, want 720P", got)
	}
}

// 并行检测的探针空返不毒化健康表：local 与 unidbg 同探头部通道，
// 一路空返不能撤销首选/标 down 盖掉另一路的成功；PLAYER 成功
// 永不首选（单次发放）；无标记的真实取址空返照常标 down。
func TestProbeNoPoisonOutcome(t *testing.T) {
	now := time.Now()
	c := &Client{clock: func() time.Time { return now }}
	c.channels.recordSuccess(channelPlayerV1, now, "V1")

	c.noteChannelOutcome(withProbeNoPoison(context.Background()), channelPlayerV1, nil, ErrAnonymousLimited)
	if pref, _ := c.channels.preferredChannel(now); pref != channelPlayerV1 {
		t.Fatalf("probe empty revoked preferred: %q", pref)
	}
	if c.channels.isDown(channelPlayerV1, now) {
		t.Fatal("probe empty marked channel down")
	}

	c.noteChannelOutcome(withProbeNoPoison(context.Background()), channelPlayer, &model.Playback{}, nil)
	if pref, _ := c.channels.preferredChannel(now); pref != channelPlayerV1 {
		t.Fatalf("PLAYER success must not become preferred, got %q", pref)
	}

	c.noteChannelOutcome(context.Background(), channelPlayer, nil, ErrAnonymousLimited)
	if pref, _ := c.channels.preferredChannel(now); pref != channelPlayerV1 {
		t.Fatalf("PLAYER empty must not revoke other preferred: %q", pref)
	}
	if !c.channels.isDown(channelPlayer, now) {
		t.Fatal("real empty did not mark channel down")
	}
}

// 检测隔离（hongguoTV 口径）：检测成功不记首选、不下本地
// 判定、不改正式档案；副本改写不回流。
func TestProbeIsolatedFromFormalState(t *testing.T) {
	s := &rotationServer{}
	client := rotationClient(t, s, nil)
	// 先真实播放一次建立正式身份与首选。
	if _, err := client.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{}); err != nil {
		t.Fatal(err)
	}
	prefBefore, _ := client.channels.preferredChannel(client.clock())
	verdictBefore := client.localVerdict.Load()
	registersBefore := s.registers
	res := client.ProbeSigningMode(context.Background(), "local")
	if !res.OK {
		t.Fatalf("probe = %+v, want OK", res)
	}
	if pref, _ := client.channels.preferredChannel(client.clock()); pref != prefBefore {
		t.Fatalf("preferred changed by probe: %q -> %q", prefBefore, pref)
	}
	if client.localVerdict.Load() != verdictBefore {
		t.Fatalf("local verdict changed by probe: %d -> %d", verdictBefore, client.localVerdict.Load())
	}
	if s.registers != registersBefore {
		t.Fatalf("registers changed by probe: %d -> %d", registersBefore, s.registers)
	}
	// 副本深拷贝：改副本不回流正式档案。
	formal, err := client.ensureGuest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	cp := cloneDeviceProfile(formal)
	cp.DeviceID = "mutated"
	if cp.State != nil {
		cp.State.ChannelPreferred = "mutated"
	}
	if formal.DeviceID == "mutated" || (formal.State != nil && formal.State.ChannelPreferred == "mutated") {
		t.Fatal("probe copy mutation leaked into formal profile")
	}
}

// 检测顺序门：unidbg 先到达、本地随后到达时，本地仍确定性
// 先完成，unidbg 身份段在其后才开始；单独 unidbg 只等到达
// 窗口。frida 不进门（ProbeSigningMode 直接跳过）。
func TestProbeOrderGateLocalBeforeUnidbg(t *testing.T) {
	oldGrace := probeLocalArrivalGrace
	probeLocalArrivalGrace = 2 * time.Second
	defer func() { probeLocalArrivalGrace = oldGrace }()
	gate := &probeOrderGate{changed: make(chan struct{})}
	ctx := context.Background()
	order := make(chan string, 4)
	// unidbg 先到。
	go func() {
		release, err := gate.acquireUnidbg(ctx)
		if err != nil {
			order <- "unidbg-err"
			return
		}
		order <- "unidbg-start"
		release()
		order <- "unidbg-done"
	}()
	time.Sleep(50 * time.Millisecond)
	// 本地后到，但必须先跑。
	releaseLocal, err := gate.acquireLocal(ctx)
	if err != nil {
		t.Fatal(err)
	}
	order <- "local-start"
	select {
	case got := <-order:
		if got != "local-start" {
			t.Fatalf("first identity segment = %q, want local-start (unidbg must wait)", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("local probe did not acquire")
	}
	// 本地未完成时 unidbg 不得开始。
	select {
	case got := <-order:
		t.Fatalf("unidbg started before local completed: %q", got)
	case <-time.After(100 * time.Millisecond):
	}
	releaseLocal()
	for _, want := range []string{"unidbg-start", "unidbg-done"} {
		select {
		case got := <-order:
			if got != want {
				t.Fatalf("order = %q, want %q", got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting %q", want)
		}
	}
	// 单独 unidbg：只等到达窗口（压到 30ms）后直接占用。
	probeLocalArrivalGrace = 30 * time.Millisecond
	start := time.Now()
	release, err := gate.acquireUnidbg(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("solo unidbg waited %v, want only the arrival grace", elapsed)
	}
	release()
	// 等待中取消：本地占用时 unidbg 等待可被 ctx 取消。
	releaseLocal, err = gate.acquireLocal(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := gate.acquireUnidbg(cancelCtx); err == nil {
		t.Fatal("cancelled unidbg wait must error")
	}
	releaseLocal()
}
