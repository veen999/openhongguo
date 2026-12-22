package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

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
