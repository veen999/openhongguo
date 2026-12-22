package sdk

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

func bvc2Playback() *model.Playback {
	return &model.Playback{EpisodeID: "7704571330154204185", Streams: []model.Stream{
		{Definition: "720p", Codec: "bytevc2", URL: "https://cdn.example/720.mp4"},
		{Definition: "1080p", Codec: "bvc2", URL: "https://cdn.example/1080.mp4"},
	}}
}

func bytevc1Playback() *model.Playback {
	return &model.Playback{EpisodeID: "7704571330154204185", Streams: []model.Stream{
		{Definition: "1080p", Codec: "bytevc1", URL: "https://cdn.example/1080.mp4"},
	}}
}

// 全 bvc2 通道结果必须转成 ErrNoPlayableStream 让整链继续换通道，
// 且不记成功（不当首选）不记空发放（不标 down）。
func TestAttemptChannelAllByteVC2ContinuesChain(t *testing.T) {
	c := &Client{clock: time.Now}
	ctx := c.withIdentityGeneration(context.Background())
	pb, err := c.attemptPlaybackChannel(ctx, channelMulti, func() (*model.Playback, error) {
		return bvc2Playback(), ErrDRMProtected
	})
	if pb != nil || !errors.Is(err, ErrNoPlayableStream) {
		t.Fatalf("pb=%v err=%v, want nil/ErrNoPlayableStream", pb, err)
	}
	if c.channels.isDown(channelMulti, time.Now()) {
		t.Fatal("bvc2-only channel marked down")
	}
	if pref, _, _ := c.channels.snapshot(time.Now()); pref != "" {
		t.Fatalf("bvc2-only channel became preferred %q", pref)
	}
	if isEmptyIssuanceError(ErrNoPlayableStream) {
		t.Fatal("ErrNoPlayableStream must not count as empty issuance (no rotation)")
	}
	// 混合模型（有可播流）照常成功。
	pb, err = c.attemptPlaybackChannel(ctx, channelPlayer, func() (*model.Playback, error) {
		mixed := bvc2Playback()
		mixed.Streams = append(mixed.Streams, bytevc1Playback().Streams...)
		return mixed, ErrDRMProtected
	})
	if pb == nil || !errors.Is(err, ErrDRMProtected) {
		t.Fatalf("mixed pb=%v err=%v", pb, err)
	}
}

// 全 bvc2 模型不进模型缓存；存量全 bvc2 缓存读时淘汰。
func TestPlaybackModelCacheRejectsByteVC2Only(t *testing.T) {
	c := &Client{clock: time.Now}
	c.storePlaybackModel("ep1", bvc2Playback())
	if got := c.cachedPlaybackModel("ep1"); got != nil {
		t.Fatalf("bvc2-only model cached: %+v", got)
	}
	// 手工塞存量条目模拟修复前写入。
	cache := c.modelCache()
	cache.mu.Lock()
	cache.entries["ep2"] = playbackModelEntry{pb: bvc2Playback(), storedAt: time.Now(), validUntil: time.Now().Add(time.Hour)}
	cache.mu.Unlock()
	if got := c.cachedPlaybackModel("ep2"); got != nil {
		t.Fatalf("stale bvc2-only cache returned: %+v", got)
	}
	c.storePlaybackModel("ep3", bytevc1Playback())
	if got := c.cachedPlaybackModel("ep3"); got == nil {
		t.Fatal("bytevc1 model not cached")
	}
}

// 全 ByteVC2 是身份+集编码分桶：轮换编排不得同身份重试整链
// （编码桶不变），直接交备用身份救援。
func TestRotationNoRetryOnByteVC2Only(t *testing.T) {
	c := &Client{clock: time.Now}
	calls := 0
	_, err, _ := c.resolveLocalWithRotation(context.Background(), func() (*model.Playback, error, bool) {
		calls++
		return nil, ErrNoPlayableStream, false
	}, true)
	if calls != 1 || !errors.Is(err, ErrNoPlayableStream) {
		t.Fatalf("calls=%d err=%v, want 1/ErrNoPlayableStream", calls, err)
	}
}

// 播放备用身份随档案深拷贝，不与原档案别名。
func TestClonePreservesPlaybackAltProfile(t *testing.T) {
	p := &DeviceProfile{DeviceID: "main", State: &IdentityState{
		PlaybackAltProfile:              &DeviceProfile{DeviceID: "alt"},
		PlaybackAltRegistrationAttempts: []int64{1, 2},
	}}
	cp := cloneDeviceProfile(p)
	if cp.State.PlaybackAltProfile == nil || cp.State.PlaybackAltProfile.DeviceID != "alt" {
		t.Fatalf("alt profile lost in clone: %+v", cp.State)
	}
	cp.State.PlaybackAltProfile.DeviceID = "mutated"
	cp.State.PlaybackAltRegistrationAttempts[0] = 99
	if p.State.PlaybackAltProfile.DeviceID != "alt" || p.State.PlaybackAltRegistrationAttempts[0] != 1 {
		t.Fatal("clone aliases alt profile state")
	}
}

// 批量响应全 bvc2 的集进 missing 且标记 bvc2Only，供换通道重取。
func TestParseBatchByteVC2OnlyMissing(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"video_model_data":{"7704571330154204185":{"video_model":"{\"video_list\":[{\"main_url\":\"https://cdn.example/720.mp4\",\"video_meta\":{\"definition\":\"720p\",\"codec_type\":\"bytevc2\",\"vwidth\":1282,\"vheight\":720}}]}"}}}}`)
	got, missing, bvc2Only := parseBatchPlaybackDetailed(raw, []string{"7704571330154204185", "7704571331030830105"})
	if len(got) != 0 || len(missing) != 2 {
		t.Fatalf("got=%d missing=%v", len(got), missing)
	}
	if len(bvc2Only) != 1 || bvc2Only[0] != "7704571330154204185" {
		t.Fatalf("bvc2Only=%v", bvc2Only)
	}
}
