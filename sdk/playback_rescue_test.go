package sdk

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

func rescuePlayable() *model.Playback {
	return &model.Playback{Streams: []model.Stream{
		{Definition: "720p", Codec: "bytevc1", URL: "https://media.invalid/720.mp4"},
	}}
}

// 空发放必须进救援：旧编排只有全 ByteVC2 才走备用身份，
// ep131/147 手机空发放时 alt/frida 从不触发。
func TestPlaybackRescueEligible(t *testing.T) {
	eligible := []error{
		ErrAnonymousLimited,
		ErrNoPlayableStream,
		fmt.Errorf("multi has no model for episode 1"),
		ErrRateLimited,
		ErrTransport,
		ErrSignatureRejected,
		ErrSignerUnavailable,
		ErrDeviceRejected,
		&APIError{HTTPStatus: 500},
		&APIError{HTTPStatus: 429},
		errors.New("parse drift"),
	}
	for _, err := range eligible {
		if !playbackRescueEligible(err) {
			t.Fatalf("err %v should be rescue-eligible", err)
		}
	}
	ineligible := []error{
		nil,
		context.Canceled,
		ErrContentUnavailable,
		ErrParamInvalid,
		ErrChallengeRequired,
		ErrAuthenticationRequired,
		&APIError{HTTPStatus: 404},
	}
	for _, err := range ineligible {
		if playbackRescueEligible(err) {
			t.Fatalf("err %v should not be rescue-eligible", err)
		}
	}
}

// 救援阶段顺序执行、首个可播即停；全失败保留主链原始错误。
func TestRunPlaybackRescueStages(t *testing.T) {
	c := &Client{clock: time.Now}
	cause := ErrAnonymousLimited
	var order []string
	stages := []playbackRescueStage{
		{name: "alt-identity", run: func() (*model.Playback, error) {
			order = append(order, "alt")
			return nil, ErrAnonymousLimited
		}},
		{name: "frida", run: func() (*model.Playback, error) {
			order = append(order, "frida")
			return rescuePlayable(), ErrDRMProtected
		}},
		{name: "unidbg", run: func() (*model.Playback, error) {
			order = append(order, "unidbg")
			return rescuePlayable(), nil
		}},
	}
	pb, err := c.runPlaybackRescueStages(context.Background(), "ep1", cause, stages)
	if pb == nil || !errors.Is(err, ErrDRMProtected) {
		t.Fatalf("pb=%v err=%v, want playable via frida", pb, err)
	}
	if strings.Join(order, ",") != "alt,frida" {
		t.Fatalf("order = %v, want alt then frida, stop at success", order)
	}

	order = nil
	failStages := []playbackRescueStage{
		{name: "alt-identity", run: func() (*model.Playback, error) {
			order = append(order, "alt")
			return nil, ErrTransport
		}},
		{name: "frida", run: func() (*model.Playback, error) {
			order = append(order, "frida")
			return nil, ErrSignerUnavailable
		}},
	}
	pb, err = c.runPlaybackRescueStages(context.Background(), "ep1", cause, failStages)
	if pb != nil || !errors.Is(err, cause) {
		t.Fatalf("pb=%v err=%v, want nil + original cause", pb, err)
	}
	if strings.Join(order, ",") != "alt,frida" {
		t.Fatalf("order = %v, want both stages tried", order)
	}
}

// 阶段组装按锚点去重：本地空发放已试 unidbg，只补 alt+frida；
// 本地全 ByteVC2 未试 unidbg，补 alt+unidbg+frida；frida 锚点
// 不重复 frida，补 alt+unidbg。
func TestPlaybackRescueStageAssembly(t *testing.T) {
	names := func(stages []playbackRescueStage) string {
		var out []string
		for _, s := range stages {
			out = append(out, s.name)
		}
		return strings.Join(out, ",")
	}
	c := &Client{clock: time.Now}
	c.autoRotate.Store(true)
	c.signMode.Store(SigningModeLocal)
	if got := names(c.playbackRescueStages(context.Background(), "ep1", PlaybackOptions{}, ErrAnonymousLimited, false, true, false)); got != "alt-identity,frida" {
		t.Fatalf("local empty stages = %q, want alt-identity,frida", got)
	}
	if got := names(c.playbackRescueStages(context.Background(), "ep1", PlaybackOptions{}, ErrNoPlayableStream, true, false, false)); got != "unidbg,frida" {
		t.Fatalf("local bvc2 stages = %q, want unidbg,frida (alt already tried)", got)
	}
	c.signMode.Store(SigningModeUnidbg)
	if got := names(c.playbackRescueStages(context.Background(), "ep1", PlaybackOptions{}, ErrAnonymousLimited, false, true, false)); got != "alt-identity,frida" {
		t.Fatalf("unidbg anchor stages = %q, want alt-identity,frida", got)
	}
	// 自动轮换关闭：空发放不自动注册备用候选，只补 frida。
	c.autoRotate.Store(false)
	c.signMode.Store(SigningModeLocal)
	if got := names(c.playbackRescueStages(context.Background(), "ep1", PlaybackOptions{}, ErrAnonymousLimited, false, true, false)); got != "frida" {
		t.Fatalf("auto-rotate off stages = %q, want frida only", got)
	}
	c.autoRotate.Store(true)
	c.signMode.Store(SigningModeFrida)
	if got := names(c.playbackRescueStages(context.Background(), "ep1", PlaybackOptions{}, ErrAnonymousLimited, false, false, false)); got != "alt-identity,unidbg" {
		t.Fatalf("frida anchor stages = %q, want alt-identity,unidbg", got)
	}
}

// 诊断日志错误文本必须脱敏：流地址/签名 query 不进日志。
func TestSafePlaybackErrorForLog(t *testing.T) {
	err := fmt.Errorf("GET https://cdn.invalid/v.mp4?sign=secret123 failed\nsecond line")
	got := safePlaybackErrorForLog(err)
	if strings.Contains(got, "secret123") || strings.Contains(got, "cdn.invalid") || strings.Contains(got, "\n") {
		t.Fatalf("log error not sanitized: %q", got)
	}
	if kind := playbackErrorKind(ErrAnonymousLimited); kind != "empty" {
		t.Fatalf("kind = %q, want empty", kind)
	}
	if kind := playbackErrorKind(ErrNoPlayableStream); kind != "bytevc2-only" {
		t.Fatalf("kind = %q, want bytevc2-only", kind)
	}
}

// 救援成功路径短期记忆：同代际有效，过期/换代际清记。
func TestRescuePreferenceMemory(t *testing.T) {
	now := time.Now()
	c := &Client{clock: func() time.Time { return now }}
	c.noteRescuePreference("frida")
	if got := c.rescuePreference(); got != rescuePrefFrida {
		t.Fatalf("pref = %d, want frida", got)
	}
	now = now.Add(rescuePrefTTL + time.Second)
	if got := c.rescuePreference(); got != rescuePrefNone {
		t.Fatalf("expired pref = %d, want none", got)
	}
	now = time.Now()
	c.noteRescuePreference("alt-identity")
	c.identityGen.Add(1)
	if got := c.rescuePreference(); got != rescuePrefNone {
		t.Fatalf("stale-gen pref = %d, want none", got)
	}
}
