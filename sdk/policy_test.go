package sdk

// 算法策略层测试：本地可用性判定缓存（2026-11-25 重设计）——播放
// 路径只读判定，本地失败立即用 unidbg 顶上本次并记 45 秒临时判定，
// 多通道完整复核只在后台跑、确认不可用才记 180 秒确认判定（用户
// 2026-11-23 规则「先探测完多个通道再换远程」的复核搬到后台）；
// 远程成功后后台多通道复探本地，任一通道恢复则切回本地；重复下发
// 同一用户选择不重置策略。

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const policyEpisodeID = "7100000000000201"

const tabModelJSON = `{"code":0,"data":{"video_model":{"status":10,"video_id":"7100000000000201","video_list":{"540p":{"main_url":"https://media.invalid/540.mp4","video_meta":{"definition":"540p","vheight":960}}}}}}`

type policyFake struct {
	serveV5 atomic.Bool
	// recoverAt（UnixNano）非 0 时，本地通道在该时刻后开始发模型，
	// 模拟试用期结束、通道随身份存活恢复。
	recoverAt atomic.Int64
	// localMultiHits / remoteMultiHits 计数 multi_video_model/v1
	// 路径上本地签名与远程重签（medusa="m"）的请求数，供回退
	// 顺序断言（本地重试优先、远程只兜底）。
	localMultiHits  atomic.Int64
	remoteMultiHits atomic.Int64
	// serveLocalAfterHits > 0 时，本地 multi 请求计数超过该值后
	// 开始发模型，模拟本地首轮失败、重试轮恢复。
	serveLocalAfterHits atomic.Int64
}

// disableProbation 关掉试用期复探（默认目标年龄设为负值 = 身份永
// 远已达标，构造客户端时定版），供不测验试用期行为的用例隔离；
// 测验试用期的用例用 Options.ProbationWindow 显式调小。
func disableProbation(t *testing.T) {
	t.Helper()
	oldT, oldI := probationTargetAge, probationReprobeInterval
	probationTargetAge = -1
	t.Cleanup(func() { probationTargetAge, probationReprobeInterval = oldT, oldI })
}

func (f *policyFake) handler(req *Request) (*Response, error) {
	url := req.URL
	switch {
	case strings.Contains(url, "device_register"):
		return &Response{StatusCode: 200, Headers: map[string]string{},
			Body: []byte(`{"device_id_str":"333444","install_id_str":"555666","device_token":"tok"}`)}, nil
	case strings.Contains(url, "feature-hash"):
		return &Response{StatusCode: 200, Headers: map[string]string{},
			Body: []byte(`{"headers":` + sixHeadersJSON + `}`)}, nil
	case strings.Contains(url, "multi_video_model/v1"):
		// 服务重签后的请求带占位 medusa（"m"）：对其发模型，模拟
		// 本地签名被平台拒发、远程签名可发的情形；serveV5 置位则模拟
		// 本地通道恢复，本地签名的请求也发模型。发模型用 data.video_model
		// 信封（drm-playback.json）：该路径现由 tab 多集与 multi 通道
		// 共用，两者的解析器都吃这一形（v5 通道已于 2026-11-25 退役
		// 出链，其 1004 分桶信封不再经此路径下发）。
		medusa := ""
		for k, v := range req.Headers {
			if strings.EqualFold(k, "x-medusa") {
				medusa = v
			}
		}
		localServe := f.serveV5.Load()
		if medusa == "m" {
			f.remoteMultiHits.Add(1)
		} else if hits := f.localMultiHits.Add(1); f.serveLocalAfterHits.Load() > 0 && hits > f.serveLocalAfterHits.Load() {
			localServe = true
		}
		if localServe || medusa == "m" || (f.recoverAt.Load() != 0 && time.Now().UnixNano() > f.recoverAt.Load()) {
			raw, err := os.ReadFile(filepath.Join("..", "testdata", "protocol", "drm-playback.json"))
			if err != nil {
				return nil, err
			}
			return &Response{StatusCode: 200, Headers: map[string]string{}, Body: raw}, nil
		}
		return &Response{StatusCode: 200, Headers: map[string]string{}}, nil
	case strings.Contains(url, "video_tab/video_model"):
		return &Response{StatusCode: 200, Headers: map[string]string{}}, nil
	}
	return &Response{StatusCode: 200, Headers: map[string]string{}}, nil
}

func policyTestClient(t *testing.T, fake *policyFake) *Client {
	t.Helper()
	// 本地重试等待在测试里清零，顺序断言不靠真实延时。
	oldDelay := localRetryDelay
	localRetryDelay = 0
	t.Cleanup(func() { localRetryDelay = oldDelay })
	prof, err := NewAnonymousDeviceProfile(nil, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	prof.DeviceID = "111222"
	prof.InstallID = "333444"
	c, err := NewClient(Options{
		Transport:    remoteStubTransport{handler: fake.handler},
		ProfileStore: &remoteStubStore{p: prof},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestPolicyAutoSwitchOnFirstLocalFailure(t *testing.T) {
	disableProbation(t)
	fake := &policyFake{}
	c := policyTestClient(t, fake)
	c.SetSigningMode("local")
	ctx := context.Background()

	// 本地重试优先、远程只兜底（2026-12-13 用户裁定）+ 迟滞：
	// 本地首轮失败先重试本地一次，仍失败才由 unidbg 兜底；单轮
	// 失败远程成功不翻转不弹窗，连续第二轮才正式切远程。
	pb, err := c.ResolvePlayback(ctx, policyEpisodeID, PlaybackOptions{})
	if pb == nil {
		t.Fatalf("first resolve should succeed via unidbg fallback, err = %v", err)
	}
	if got := fake.localMultiHits.Load(); got < 4 {
		t.Fatalf("local multi hits = %d, want >= 4 (initial pass + retry pass before remote)", got)
	}
	if got := fake.remoteMultiHits.Load(); got != 1 {
		t.Fatalf("remote multi hits = %d, want 1 (fallback only)", got)
	}
	if got := c.EffectiveSigningMode(); got != "local" {
		t.Fatalf("after first failure effective = %q, want local (hysteresis)", got)
	}
	pb, err = c.ResolvePlayback(ctx, policyEpisodeID, PlaybackOptions{})
	if pb == nil {
		t.Fatalf("second resolve should succeed via unidbg, err = %v", err)
	}
	if got := c.EffectiveSigningMode(); got != "unidbg" {
		t.Fatalf("after second consecutive failure effective = %q, want unidbg", got)
	}
}

func TestPolicyLocalRetrySucceedsWithoutRemote(t *testing.T) {
	disableProbation(t)
	fake := &policyFake{}
	// 本地首轮两条 multi 通道空返、重试轮恢复发放。
	fake.serveLocalAfterHits.Store(2)
	c := policyTestClient(t, fake)
	c.SetSigningMode("local")

	pb, err := c.ResolvePlayback(context.Background(), policyEpisodeID, PlaybackOptions{})
	if pb == nil {
		t.Fatalf("resolve should succeed on local retry, err = %v", err)
	}
	if got := fake.remoteMultiHits.Load(); got != 0 {
		t.Fatalf("remote multi hits = %d, want 0 (local retry recovered first)", got)
	}
	if got := c.EffectiveSigningMode(); got != "local" {
		t.Fatalf("effective = %q, want local", got)
	}
	if got := c.localFailCount.Load(); got != 0 {
		t.Fatalf("failure count = %d, want 0 after local retry success", got)
	}
}

func TestPolicyProbeSwitchesBackToLocal(t *testing.T) {
	disableProbation(t)
	fake := &policyFake{}
	c := policyTestClient(t, fake)
	c.SetSigningMode("local")
	ctx := context.Background()
	// 先触发自动切换到 unidbg（迟滞：连续两轮本地失败才翻转）。
	for i := 0; i < 2; i++ {
		if pb, _ := c.ResolvePlayback(ctx, policyEpisodeID, PlaybackOptions{}); pb == nil {
			t.Fatal("setup: expected auto-switch resolve to succeed via unidbg")
		}
	}
	if got := c.EffectiveSigningMode(); got != "unidbg" {
		t.Fatalf("setup: effective = %q, want unidbg", got)
	}
	// 本地 v5 通道恢复：探测冷却已过后远程再成功一次，后台顺序
	// 探测应把生效方式切回本地。
	c.lastLocalProbeAtMs.Store(0)
	fake.serveV5.Store(true)
	if pb, _ := c.ResolvePlayback(ctx, policyEpisodeID, PlaybackOptions{}); pb == nil {
		t.Fatal("remote resolve should still succeed")
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if c.EffectiveSigningMode() == "local" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("effective = %q, want local after probe success", c.EffectiveSigningMode())
}

func TestSetSigningModeSameValueKeepsPolicyState(t *testing.T) {
	fake := &policyFake{}
	c := policyTestClient(t, fake)
	c.SetSigningMode("unidbg")
	// 模拟策略层已把生效方式切回本地；重复下发同一用户选择不得重置。
	c.effSignMode.Store(SigningModeLocal)
	c.localFailCount.Store(1)
	c.SetSigningMode("unidbg")
	if got := c.EffectiveSigningMode(); got != "local" {
		t.Fatalf("same-value SetSigningMode reset effective mode to %q", got)
	}
	if got := c.localFailCount.Load(); got != 1 {
		t.Fatalf("same-value SetSigningMode reset failure count to %d", got)
	}
	// 换一个不同的选择则应立即生效并清零计数。
	c.SetSigningMode("frida")
	if got := c.EffectiveSigningMode(); got != "frida" {
		t.Fatalf("effective = %q, want frida", got)
	}
	if got := c.localFailCount.Load(); got != 0 {
		t.Fatalf("failure count = %d, want 0", got)
	}
}

func TestUserConfirmSigningModeOverridesAutoFlip(t *testing.T) {
	fake := &policyFake{}
	c := policyTestClient(t, fake)
	// 用户选本地，策略层已自动切到 unidbg 生效并留下「不可用」判定。
	c.SetSigningMode("local")
	c.recordLocalVerdict(false)
	if got := c.EffectiveSigningMode(); got != "unidbg" {
		t.Fatalf("effective = %q, want unidbg after down verdict", got)
	}
	epoch := c.userActionEpoch.Load()
	// 用户在弹层再次确认本地（同值重选）：必须立即重新生效、作废旧
	// 判定、推进纪元——同值早退会把这个动作吞成空操作（2026-11-29
	// 用户实报「选本地选不回去」）。
	c.UserConfirmSigningMode("local")
	if got := c.EffectiveSigningMode(); got != "local" {
		t.Fatalf("effective = %q, want local after user confirm", got)
	}
	if v, fresh := c.localVerdictFresh(); fresh && v == localVerdictDown {
		t.Fatalf("stale down verdict still fresh after user confirm")
	}
	if got := c.userActionEpoch.Load(); got != epoch+1 {
		t.Fatalf("epoch = %d, want %d", got, epoch+1)
	}
	// 用户改选远程同样立即生效。
	c.UserConfirmSigningMode("unidbg")
	if got := c.EffectiveSigningMode(); got != "unidbg" {
		t.Fatalf("effective = %q, want unidbg after user confirm", got)
	}
}

func TestSetSigningModeAutoKeepsAnchorAndProbe(t *testing.T) {
	disableProbation(t)
	fake := &policyFake{}
	c := policyTestClient(t, fake)
	c.SetSigningMode("local")
	ctx := context.Background()

	// App 同步回写：生效方式镜像为 unidbg，但用户锚点仍是本地。
	c.SetSigningModeAuto("unidbg")
	if got := c.EffectiveSigningMode(); got != "unidbg" {
		t.Fatalf("effective = %q, want unidbg after auto sync", got)
	}
	if got := c.signingMode(); got != SigningModeLocal {
		t.Fatalf("anchor changed by auto sync: %d", got)
	}
	// 锚点仍是本地 → 探测冷却已过后远程成功仍会探活，本地恢复即切回。
	c.lastLocalProbeAtMs.Store(0)
	fake.serveV5.Store(true)
	if pb, _ := c.ResolvePlayback(ctx, policyEpisodeID, PlaybackOptions{}); pb == nil {
		t.Fatal("remote resolve should succeed")
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if c.EffectiveSigningMode() == "local" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if got := c.EffectiveSigningMode(); got != "local" {
		t.Fatalf("effective = %q, want local after probe success", got)
	}
	// 用户手动改选后，自动同步入口必须失效（不得覆盖用户选择）。
	c.SetSigningMode("unidbg")
	c.SetSigningModeAuto("local")
	if got := c.EffectiveSigningMode(); got != "unidbg" {
		t.Fatalf("auto sync overrode manual selection: effective = %q", got)
	}
}

func TestPolicyProbationRecoversViaBackgroundConfirm(t *testing.T) {
	// 试用期场景：本地通道在身份养到一定年龄后恢复。新设计下播放
	// 路径不等试用期：本次先用 unidbg 顶上（不出现失败），后台完
	// 整复核在同一身份上间隔复探、等到恢复后记「可用」判定并把生
	// 效方式切回本地，后续播放直接走本地。
	oldT, oldI := probationTargetAge, probationReprobeInterval
	probationTargetAge = 4 * time.Second
	probationReprobeInterval = 1 * time.Second
	t.Cleanup(func() { probationTargetAge, probationReprobeInterval = oldT, oldI })
	oldDelay := localRetryDelay
	localRetryDelay = 0
	t.Cleanup(func() { localRetryDelay = oldDelay })

	fake := &policyFake{}
	fake.recoverAt.Store(time.Now().Add(2500 * time.Millisecond).UnixNano())
	prof, err := NewAnonymousDeviceProfile(nil, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	prof.DeviceID = "111222"
	prof.InstallID = "333444"
	c, err := NewClient(Options{
		Transport:       remoteStubTransport{handler: fake.handler},
		ProfileStore:    &remoteStubStore{p: prof},
		ProbationWindow: 4 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	c.SetSigningMode("local")
	pb, err := c.ResolvePlayback(context.Background(), policyEpisodeID, PlaybackOptions{})
	if pb == nil {
		t.Fatalf("probation resolve should succeed via unidbg fallback, err = %v", err)
	}
	if got := c.signingMode(); got != SigningModeLocal {
		t.Fatalf("anchor changed: %d", got)
	}
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if c.EffectiveSigningMode() == "local" {
			if v, fresh := c.localVerdictFresh(); fresh && v == localVerdictAlive {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("effective = %q, want local after background probation recovery", c.EffectiveSigningMode())
}

func TestSequentialProbePreFlipsWhenConfirmedDown(t *testing.T) {
	disableProbation(t)
	fake := &policyFake{}
	c := policyTestClient(t, fake)
	c.SetSigningMode("local")
	// 顺序探测至多两条关键通道全灭 → 后台顺序复核确认全灭 →
	// 生效方式预切到 unidbg（锚点仍是本地），不换身份。
	results := c.ProbePlaybackChannels(context.Background())
	for name, alive := range results {
		if alive {
			t.Fatalf("setup: channel %s unexpectedly alive", name)
		}
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if c.EffectiveSigningMode() == "unidbg" {
			if got := c.signingMode(); got != SigningModeLocal {
				t.Fatalf("anchor changed by pre-flip: %d", got)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("effective = %q, want unidbg after confirmed-down sequential probe", c.EffectiveSigningMode())
}
