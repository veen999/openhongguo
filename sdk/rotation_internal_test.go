package sdk

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
)

// rotationServer 模拟发放面：累计注册数 <= emptyFor 时所有取流
// 通道回空体，之后回明文播放模型；explicit 时取流回 500。
type rotationServer struct {
	mu         sync.Mutex
	registers  int
	emptyFor   int
	explicit   bool
	playerOnly bool // 只有 PLAYER 路径发放，其余通道空返
	docV5Only  bool // 只有 docV5 路径发放（分桶体），其余空返
}

func (s *rotationServer) transport(t *testing.T) Transport {
	reg, err := os.ReadFile(filepath.Join("..", "testdata", "protocol", "register-response.json"))
	if err != nil {
		t.Fatal(err)
	}
	clear, err := os.ReadFile(filepath.Join("..", "testdata", "protocol", "clear-playback.json"))
	if err != nil {
		t.Fatal(err)
	}
	playbackPaths := map[string]bool{
		protocol.PathPlayback: true, protocol.PathPlaybackMobileV5: true,
		protocol.PathPlaybackMulti: true, protocol.PathVideoTabMulti: true,
		protocol.PathVideoTabModel:                              true,
		fmt.Sprintf(protocol.PathPlaybackMultiV2Fmt, "player"):  true,
		fmt.Sprintf(protocol.PathPlaybackMultiV2Fmt, "preload"): true,
		fmt.Sprintf(protocol.PathPlaybackMultiV2Fmt, "default"): true,
		fmt.Sprintf(protocol.PathPlaybackMultiV2Fmt, "detail"):  true,
	}
	return rotationTransportFunc(func(ctx context.Context, req *Request) (*Response, error) {
		u, err := url.Parse(req.URL)
		if err != nil {
			return nil, err
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		switch {
		case u.Path == protocol.PathRegister:
			s.registers++
			return &Response{StatusCode: 200, Body: reg, Cookies: map[string]string{"ttreq": "fixture-ticket"}}, nil
		case playbackPaths[u.Path]:
			if s.explicit {
				return &Response{StatusCode: 500, Body: []byte("{}")}, nil
			}
			if s.docV5Only {
				if u.Path != protocol.PathPlaybackDocV5 {
					return &Response{StatusCode: 200, Body: nil}, nil
				}
				if s.registers <= s.emptyFor {
					return &Response{StatusCode: 200, Body: nil}, nil
				}
				model := `{"video_model":{"status":10,"video_id":"7100000000000201","video_list":{"540p":{"main_url":"https://media.invalid/540.mp4","video_meta":{"definition":"540p","vheight":960}}}}}`
				return &Response{StatusCode: 200, Body: []byte(`{"code":0,"data":{"1":{"7100000000000201":` + model + `}}}`)}, nil
			}
			if s.playerOnly && u.Path != protocol.PathPlayback {
				return &Response{StatusCode: 200, Body: nil}, nil
			}
			if s.registers <= s.emptyFor {
				return &Response{StatusCode: 200, Body: nil}, nil // 空发放
			}
			return &Response{StatusCode: 200, Body: clear}, nil
		default:
			return &Response{StatusCode: 404, Body: []byte("{}")}, nil
		}
	})
}

type rotationTransportFunc func(ctx context.Context, req *Request) (*Response, error)

func (f rotationTransportFunc) Do(ctx context.Context, req *Request) (*Response, error) {
	return f(ctx, req)
}

type rotationMemStore struct {
	mu      sync.Mutex
	profile *DeviceProfile
}

func (m *rotationMemStore) Load(ctx context.Context) (*DeviceProfile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.profile == nil {
		return nil, ErrProfileNotFound
	}
	cp := *m.profile
	return &cp, nil
}

func (m *rotationMemStore) Save(ctx context.Context, profile *DeviceProfile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *profile
	m.profile = &cp
	return nil
}

func (m *rotationMemStore) Reset(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profile = nil
	return nil
}

type rotationLog struct{ t *testing.T }

func (l rotationLog) Printf(format string, args ...any) { l.t.Logf(format, args...) }

func rotationClient(t *testing.T, s *rotationServer, autoRotate *bool) *Client {
	t.Helper()
	// 冷却/重试间隔压到毫秒级，测试不等真实时长。
	oldRetry, oldOK, oldFail, oldCap, oldDoc := localRetryDelay, rotationCooldownAfterSuccess, rotationCooldownAfterFailure, maxRotationCooldownWaitInRequest, docV5RetryDelay
	localRetryDelay = time.Millisecond
	rotationCooldownAfterSuccess = 30 * time.Second // 成功冷却保持真实值验等待上限
	rotationCooldownAfterFailure = time.Millisecond
	maxRotationCooldownWaitInRequest = 50 * time.Millisecond
	docV5RetryDelay = 0
	t.Cleanup(func() {
		localRetryDelay, rotationCooldownAfterSuccess, rotationCooldownAfterFailure, maxRotationCooldownWaitInRequest, docV5RetryDelay = oldRetry, oldOK, oldFail, oldCap, oldDoc
	})
	client, err := NewClient(Options{
		Transport: s.transport(t), ProfileStore: &rotationMemStore{},
		APIOrigin: "https://api.example", RegisterOrigin: "https://reg.example", DistributionOrigin: "https://api.example",
		ProbationWindow: -1, AutoRotateIdentity: autoRotate, Logger: rotationLog{t},
		Clock: func() time.Time { return time.UnixMilli(1_700_000_000_123).UTC() },
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestAutoRotationAfterRepeatedAllEmptyRounds(t *testing.T) {
	// 第一台身份连续两轮整链纯空 → 被动轮换 → 新身份 t0 发放；
	// 单轮全空不轮换（见 TestSingleAllEmptyRoundNoRotation）。
	s := &rotationServer{emptyFor: 1}
	client := rotationClient(t, s, nil) // nil = 默认开
	pb, err := client.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{})
	if err != nil || pb == nil {
		t.Fatalf("pb = %v err = %v, want playback after rotation", pb, err)
	}
	if s.registers != 2 {
		t.Fatalf("registers = %d, want 2 (initial + 1 rotation)", s.registers)
	}
	if got := client.autoRotationCount(); got != 1 {
		t.Fatalf("autoRotationCount = %d, want 1", got)
	}
	health, err := client.IdentityHealth(context.Background())
	if err != nil || health.AutoRotations != 1 || health.AutoRotatedAt == 0 || !health.AutoRotateEnabled {
		t.Fatalf("health = %+v err = %v, want rotation recorded", health, err)
	}
}

func TestAutoRotationCapPerRequest(t *testing.T) {
	// 永远全空：单请求至多轮换 5 次后诚实失败。
	s := &rotationServer{emptyFor: 99}
	client := rotationClient(t, s, nil)
	_, err := client.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{})
	if err == nil {
		t.Fatal("want honest failure after cap")
	}
	if s.registers != 1+maxRotationsPerRequest+1 {
		t.Fatalf("registers = %d, want %d (initial + rotation cap + one alt candidate)", s.registers, 1+maxRotationsPerRequest+1)
	}
}

func TestAutoRotationExplicitErrorNoRotate(t *testing.T) {
	// 明确错误（500）不轮换主身份；前台救援只补注册 1 台
	// 备用候选（异身份一试，小时账本封顶），主身份不动。
	s := &rotationServer{explicit: true}
	client := rotationClient(t, s, nil)
	_, err := client.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{})
	if err == nil {
		t.Fatal("want error")
	}
	if s.registers != 2 {
		t.Fatalf("registers = %d, want 2 (no main rotation, one alt candidate)", s.registers)
	}
}

func TestAutoRotationDisabled(t *testing.T) {
	off := false
	s := &rotationServer{emptyFor: 99}
	client := rotationClient(t, s, &off)
	_, err := client.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{})
	if err == nil || s.registers != 1 {
		t.Fatalf("err = %v registers = %d, want failure with 1 registration", err, s.registers)
	}
	// 运行期打开后下一次请求即轮换。
	client.SetAutoRotateIdentity(true)
	s.mu.Lock()
	s.emptyFor = 1
	s.mu.Unlock()
	pb, err := client.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{})
	if err != nil || pb == nil || s.registers != 2 {
		t.Fatalf("pb = %v err = %v registers = %d, want rotation after enable", pb, err, s.registers)
	}
}

func TestAutoRotationSuccessCooldownCappedInRequest(t *testing.T) {
	// 轮换成功后成功冷却 30 秒（时钟固定，冷却不流逝），但
	// 同请求内等待被上限封顶（测试置 50ms）：下一次取址全空
	// 轮换到上限，不被 30 秒挡死；
	// 成功同时清零全空连击。
	s := &rotationServer{emptyFor: 1}
	client := rotationClient(t, s, nil)
	if _, err := client.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{}); err != nil {
		t.Fatal(err)
	}
	if s.registers != 2 {
		t.Fatalf("registers = %d, want 2", s.registers)
	}
	client.rotationMu.Lock()
	streak := client.rotationAllEmptyStreak
	client.rotationMu.Unlock()
	if streak != 0 {
		t.Fatalf("streak = %d, want 0 after success", streak)
	}
	if wait := client.rotationCooldownWait(); wait != 30*time.Second {
		t.Fatalf("cooldown wait = %v, want 30s retained after successful rotation", wait)
	}
	// 本轮 PLAYER 兜底发放：PLAYER 永不首选、不预轮换。
	if pref, _ := client.channels.preferredChannel(client.clock()); pref == channelPlayer {
		t.Fatal("PLAYER must never become preferred")
	}
	// 身份再全空：连续两轮全空才轮换，冷却等待封顶后照常
	// 轮换到上限，不新增等待 30 秒。
	s.mu.Lock()
	s.emptyFor = 99
	s.mu.Unlock()
	start := time.Now()
	_, err := client.ResolvePlayback(context.Background(), "7100000000000201", PlaybackOptions{})
	if err == nil {
		t.Fatal("want honest failure when always empty")
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Fatalf("resolve took %v, cooldown must not block in-request rotation beyond cap", elapsed)
	}
	// 主身份轮换仍封顶 maxRotationsPerRequest；其后空发放
	// 救援再注册 1 台备用候选（playback_rescue.go），不连环。
	if want := 2 + maxRotationsPerRequest + 1; s.registers != want {
		t.Fatalf("registers = %d, want %d (rotation capped + one alt candidate)", s.registers, want)
	}
}

func TestProbeLocalRotationHonest(t *testing.T) {
	// 快速检测不轮换：全空一遍即报空，身份不动。
	s := &rotationServer{emptyFor: 1}
	client := rotationClient(t, s, nil)
	res := client.ProbeSigningMode(context.Background(), "local")
	if res.OK || res.Rotated {
		t.Fatalf("probe = %+v, want fast empty, no rotation", res)
	}
	if s.registers != 1 {
		t.Fatalf("registers = %d, want 1 (no rotation in probe)", s.registers)
	}
	if !strings.Contains(res.Mode, "local") {
		t.Fatalf("mode = %q", res.Mode)
	}
}
