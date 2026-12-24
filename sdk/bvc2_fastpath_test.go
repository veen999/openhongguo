package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// 快速路径顺序：dl=4 拿到可播即停，不打 fallback。
func TestBvc2FastPathDL4First(t *testing.T) {
	fallbackCalls := 0
	pb, err := runBvc2FastPath(context.Background(), "https://vas.example/fplay?codec_type=4",
		func(context.Context) (*model.Playback, error) {
			return bytevc1Playback(), ErrDRMProtected
		},
		func(context.Context, string) (*model.Playback, error) {
			fallbackCalls++
			return bytevc1Playback(), nil
		}, nil)
	if pb == nil || !errors.Is(err, ErrDRMProtected) || fallbackCalls != 0 {
		t.Fatalf("pb=%v err=%v fallbackCalls=%d", pb, err, fallbackCalls)
	}
}

// dl=4 仍全 bvc2 时用其自带 fallback_api 打第二路；
// dl=4 空发放时用链内捕获的地址。
func TestBvc2FastPathFallbackSecond(t *testing.T) {
	var gotAPI string
	dl4Model := bvc2Playback()
	dl4Model.FallbackAPI = "https://vas.example/from-dl4?codec_type=4"
	pb, err := runBvc2FastPath(context.Background(), "https://vas.example/captured?codec_type=4",
		func(context.Context) (*model.Playback, error) { return dl4Model, ErrDRMProtected },
		func(_ context.Context, api string) (*model.Playback, error) {
			gotAPI = api
			return bytevc1Playback(), nil
		}, nil)
	if pb == nil || err != nil || gotAPI != dl4Model.FallbackAPI {
		t.Fatalf("pb=%v err=%v api=%q", pb, err, gotAPI)
	}

	gotAPI = ""
	pb, err = runBvc2FastPath(context.Background(), "https://vas.example/captured?codec_type=4",
		func(context.Context) (*model.Playback, error) { return nil, ErrAnonymousLimited },
		func(_ context.Context, api string) (*model.Playback, error) {
			gotAPI = api
			return bytevc1Playback(), nil
		}, nil)
	if pb == nil || err != nil || !strings.Contains(gotAPI, "captured") {
		t.Fatalf("pb=%v err=%v api=%q", pb, err, gotAPI)
	}
}

// 两路都失败收口 ErrNoPlayableStream 交备用身份；无 fallback
// 地址时不打第二路。
func TestBvc2FastPathExhausted(t *testing.T) {
	fallbackCalls := 0
	pb, err := runBvc2FastPath(context.Background(), "",
		func(context.Context) (*model.Playback, error) { return bvc2Playback(), ErrDRMProtected },
		func(context.Context, string) (*model.Playback, error) {
			fallbackCalls++
			return bytevc1Playback(), nil
		}, nil)
	if pb != nil || !errors.Is(err, ErrNoPlayableStream) || fallbackCalls != 0 {
		t.Fatalf("pb=%v err=%v fallbackCalls=%d", pb, err, fallbackCalls)
	}
	pb, err = runBvc2FastPath(context.Background(), "https://vas.example/fplay?codec_type=4",
		func(context.Context) (*model.Playback, error) { return nil, ErrAnonymousLimited },
		func(context.Context, string) (*model.Playback, error) { return bvc2Playback(), nil }, nil)
	if pb != nil || !errors.Is(err, ErrNoPlayableStream) {
		t.Fatalf("pb=%v err=%v", pb, err)
	}
}

// 链内全 bvc2 模型的 fallback_api 被捕获，供快速路径第二路。
func TestBvc2CaptureFromChain(t *testing.T) {
	c := &Client{}
	ctx, capture := withBvc2Capture(context.Background())
	m := bvc2Playback()
	m.FallbackAPI = "https://vas.example/fplay?codec_type=4"
	if _, err := c.attemptPlaybackChannel(ctx, channelMulti, func() (*model.Playback, error) {
		return m, ErrDRMProtected
	}); !errors.Is(err, ErrNoPlayableStream) {
		t.Fatalf("err=%v", err)
	}
	if capture.fallbackAPI() != m.FallbackAPI {
		t.Fatalf("captured=%q", capture.fallbackAPI())
	}
}

// PLAYER 请求体 device_level：常规 1、快速路径 4。
func TestPlaybackBodyDeviceLevel(t *testing.T) {
	for level, want := range map[int]float64{1: 1, 4: 4} {
		raw, err := protocol.PlaybackBodyLevel("7704571330154204185", level)
		if err != nil {
			t.Fatal(err)
		}
		var body struct {
			BizParam map[string]any `json:"biz_param"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatal(err)
		}
		if body.BizParam["device_level"] != want {
			t.Fatalf("level=%d body=%s", level, raw)
		}
	}
}

// ParsePlayback 保留 fallback_api；ParseFallbackPlayback 解析
// video_info.data 形状的 bytevc1 明文模型。
func TestFallbackAPIParse(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"video_model":"{\"video_id\":\"v1\",\"video_duration\":51.3,\"fallback_api\":{\"fallback_api\":\"https://vas.example/video/fplay/1/v1?codec_type=4&aid=8662\"},\"video_list\":[{\"main_url\":\"https://cdn.example/720.mp4\",\"video_meta\":{\"definition\":\"720p\",\"codec_type\":\"bytevc2\",\"vwidth\":1282,\"vheight\":720}}]}"}}`)
	pb, err := protocol.ParsePlayback(raw, "ep1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pb.FallbackAPI, "codec_type=4") {
		t.Fatalf("fallback=%q", pb.FallbackAPI)
	}

	fbRaw := []byte(`{"code":0,"video_info":{"data":{"video_id":"v1","video_duration":51.3,"video_list":[{"main_url":"https://cdn.example/1080.mp4","video_meta":{"definition":"1080p","codec_type":"bytevc1","vwidth":1922,"vheight":1080,"bitrate":808164}}]}}}`)
	fb, err := protocol.ParseFallbackPlayback(fbRaw, "ep1")
	if err != nil {
		t.Fatal(err)
	}
	if !fb.HasPlayableStream() || fb.Protected || fb.DurationSeconds != 51 {
		t.Fatalf("fb=%+v", fb)
	}
	// data 为条目数组形状同样可解析。
	fbRaw2 := []byte(`{"video_info":{"data":[{"main_url":"https://cdn.example/720.mp4","video_meta":{"definition":"720p","codec_type":"h265","vwidth":1282,"vheight":720}}]}}`)
	fb2, err := protocol.ParseFallbackPlayback(fbRaw2, "ep1")
	if err != nil || !fb2.HasPlayableStream() {
		t.Fatalf("fb2=%+v err=%v", fb2, err)
	}
}

// 链短路：无首选时首个全 bvc2 即停，剩余通道不串行空跑。
func TestPlaybackChainShortCircuitsOnByteVC2(t *testing.T) {
	var calls []string
	mk := func(name string, pb *model.Playback, err error) playbackChainAttempt {
		return playbackChainAttempt{name, func() (*model.Playback, error) {
			calls = append(calls, name)
			return pb, err
		}}
	}
	chain := []playbackChainAttempt{
		mk(channelMulti, nil, ErrNoPlayableStream),
		mk(channelDocV5, nil, ErrAnonymousLimited),
		mk(channelPlayer, bytevc1Playback(), nil),
	}
	pb, err, state, short := runPlaybackChainAttempts(context.Background(), chain,
		chainPlan{}, nil, true, func(a playbackChainAttempt) (*model.Playback, error) { return a.fn() })
	if pb != nil || !errors.Is(err, ErrNoPlayableStream) || !short ||
		len(calls) != 1 || !state.sawNoPlayable || state.lastAttempted != channelMulti {
		t.Fatalf("pb=%v err=%v short=%v calls=%v state=%+v", pb, err, short, calls, state)
	}
}

// 首选语义：bvc2 在首选之前出现时继续到首选，首选可播优先
// 返回；首选空发放后立即短路，不跑首选之后的通道。
func TestPlaybackChainPreferredBeforeShortCircuit(t *testing.T) {
	run := func(preferredPB *model.Playback, preferredErr error) (*model.Playback, []string, bool) {
		var calls []string
		mk := func(name string, pb *model.Playback, err error) playbackChainAttempt {
			return playbackChainAttempt{name, func() (*model.Playback, error) {
				calls = append(calls, name)
				return pb, err
			}}
		}
		chain := []playbackChainAttempt{
			mk(channelMulti, nil, ErrNoPlayableStream),
			mk(channelDocV5, preferredPB, preferredErr),
			mk(channelPlayer, bytevc1Playback(), nil),
		}
		pb, _, _, short := runPlaybackChainAttempts(context.Background(), chain,
			chainPlan{preferred: channelDocV5}, nil, true,
			func(a playbackChainAttempt) (*model.Playback, error) { return a.fn() })
		return pb, calls, short
	}
	pb, calls, short := run(bytevc1Playback(), ErrDRMProtected)
	if pb == nil || short || len(calls) != 2 || calls[1] != channelDocV5 {
		t.Fatalf("preferred playable: pb=%v short=%v calls=%v", pb, short, calls)
	}
	pb, calls, short = run(nil, ErrAnonymousLimited)
	if pb != nil || !short || len(calls) != 2 {
		t.Fatalf("preferred empty: pb=%v short=%v calls=%v", pb, short, calls)
	}
}

// 短路关闭（检测/备用身份/远程锚点）时保持整链：bvc2 后
// 的可播通道仍能命中。
func TestPlaybackChainNoShortCircuitKeepsChain(t *testing.T) {
	chain := []playbackChainAttempt{
		{channelMulti, func() (*model.Playback, error) { return nil, ErrNoPlayableStream }},
		{channelPlayer, func() (*model.Playback, error) { return bytevc1Playback(), nil }},
	}
	pb, _, _, short := runPlaybackChainAttempts(context.Background(), chain,
		chainPlan{}, nil, false, func(a playbackChainAttempt) (*model.Playback, error) { return a.fn() })
	if pb == nil || short {
		t.Fatalf("pb=%v short=%v", pb, short)
	}
}

// 短路门控：本地锚点（含判定 Down 的 unidbg 链）开；远程
// 锚点、frida 链、检测与备用身份隔离链关。
func TestBvc2ShortCircuitGate(t *testing.T) {
	c := &Client{}
	c.SetSigningMode("local")
	if !c.bvc2ShortCircuitEnabled(context.Background(), SigningModeLocal) ||
		!c.bvc2ShortCircuitEnabled(context.Background(), SigningModeUnidbg) {
		t.Fatal("local anchor must short-circuit")
	}
	if c.bvc2ShortCircuitEnabled(context.Background(), SigningModeFrida) ||
		c.bvc2ShortCircuitEnabled(withProbeFast(context.Background()), SigningModeLocal) ||
		c.bvc2ShortCircuitEnabled(withProbeProfile(context.Background(), &DeviceProfile{}), SigningModeLocal) {
		t.Fatal("frida/probe/alt chain must not short-circuit")
	}
	c.SetSigningMode("unidbg")
	if c.bvc2ShortCircuitEnabled(context.Background(), SigningModeLocal) {
		t.Fatal("remote anchor must not short-circuit (no dl4 fast path)")
	}
}

// 分桶记忆门控：无记忆/过期/代际不符时不发请求（tried=false）。
func TestBvc2BucketGate(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	c := &Client{clock: func() time.Time { return now }}
	ctx := c.withIdentityGeneration(context.Background())
	if _, _, tried := c.tryBvc2BucketDL4(ctx, "7704571331030830105"); tried {
		t.Fatal("no bucket memory must not fetch")
	}
	c.noteBvc2Bucket(ctx)
	now = now.Add(bvc2BucketTTL + time.Second)
	if _, _, tried := c.tryBvc2BucketDL4(ctx, "7704571331030830105"); tried {
		t.Fatal("expired bucket must not fetch")
	}
	now = now.Add(-bvc2BucketTTL)
	c.identityGen.Add(1)
	if _, _, tried := c.tryBvc2BucketDL4(ctx, "7704571331030830105"); tried {
		t.Fatal("stale generation bucket must not fetch")
	}
}

// 短路补跑门控：禁用标记后不再短路（被跳过通道补试）；
// 短路标记经 capture 传递，供救援全失败后决定补跑。
func TestBvc2ShortCircuitFallbackGate(t *testing.T) {
	c := &Client{}
	c.SetSigningMode("local")
	if c.bvc2ShortCircuitEnabled(withBvc2ShortCircuitDisabled(context.Background()), SigningModeLocal) {
		t.Fatal("fallback round must not short-circuit")
	}
	ctx, capture := withBvc2Capture(context.Background())
	if capture.wasShortCircuited() {
		t.Fatal("fresh capture must not report short-circuit")
	}
	markBvc2ShortCircuited(ctx)
	if !capture.wasShortCircuited() {
		t.Fatal("marked capture must report short-circuit")
	}
	var nilCapture *bvc2Capture
	if nilCapture.wasShortCircuited() {
		t.Fatal("nil capture must not report short-circuit")
	}
}

// dl4 flat video_model 是常规靠前通道：紧跟 PLAYER，
// PLAYER 空发放下一发即 dl=4；永不成为首选。
func TestPlayerDL4EarlyChannel(t *testing.T) {
	order := resolveChainOrder(registrationCatalog, "", "", "V1", false)
	idx := map[string]int{}
	for i, n := range order {
		idx[n] = i
	}
	if idx[channelPlayerDL4] != idx[channelPlayer]+1 {
		t.Fatalf("order=%v", order)
	}
	h := &channelHealth{}
	h.recordSuccess(channelPlayerDL4, time.Now(), "V1")
	if pref, _ := h.preferredChannel(time.Now()); pref != "" {
		t.Fatalf("dl4 preferred=%q", pref)
	}
}

// fallback 编码梯队 1→3→0+force h264：逐级失败才下一级，可播即停。
func TestFallbackCodecLadder(t *testing.T) {
	var tried []string
	pb, err := runFallbackCodecLadder(context.Background(),
		func(_ context.Context, step fallbackCodecStep) (*model.Playback, error) {
			tried = append(tried, step.codecType+"+"+step.forceCodec)
			if step.forceCodec == "h264" {
				return bytevc1Playback(), nil
			}
			return nil, ErrAnonymousLimited
		})
	if pb == nil || err != nil || len(tried) != 3 ||
		tried[0] != "1+" || tried[1] != "3+" || tried[2] != "0+h264" {
		t.Fatalf("pb=%v err=%v tried=%v", pb, err, tried)
	}
	tried = nil
	pb, _ = runFallbackCodecLadder(context.Background(),
		func(_ context.Context, step fallbackCodecStep) (*model.Playback, error) {
			tried = append(tried, step.codecType)
			return bytevc1Playback(), nil
		})
	if pb == nil || len(tried) != 1 || tried[0] != "1" {
		t.Fatalf("pb=%v tried=%v", pb, tried)
	}
}
