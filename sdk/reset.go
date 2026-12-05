package sdk

import (
	"context"
	"errors"
	"sync"
	"time"
)

// defaultDeviceResets 是 Options.DeviceResets 为 nil 时，一次调用最多换几台新设备。
const defaultDeviceResets = 2

// deviceResetter 让并发调用在同一台设备失效时只注册一台新设备。
type deviceResetter struct {
	mu sync.Mutex
	// gen 在每次换设备后加一。调用开始前记下它，失败后若它已经变了，
	// 说明别的调用刚换过设备，直接用新设备重试即可。
	gen uint64
	// futileStreak / brakeUntil 是自动换设备的全局刹车：换了新设备
	// 重试仍以设备类错误失败 = 这次换机白费。连续白费达到上限，
	// 说明拒绝不绑设备本身（绑 IP/会话时换多少台都没用），继续
	// 注册只会把注册接口也拖进限流——2026-12-05 用户手机实报的
	// 滚雪球：110001 满天飞 → 每次翻页换 2 台 → 注册被限 → 手动
	// 重置也失败、全局瘫痪。换机后成功（或换成别的错误）即清零；
	// 单次调用内部的多次注册（播放链多身份）不受影响。手动
	// ResetDevice 清除刹车。
	futileStreak int
	brakeUntil   time.Time
}

func (r *deviceResetter) generation() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.gen
}

// freshDeviceKey 标记已经在自动换设备的调用里，内层的公开方法不再重复换设备。
type freshDeviceKey struct{}

// noAutoResetKey 标记会话绑定的调用：请求里带着旧设备签发的会话
// 状态（如首页 cell/change 的续页游标），换设备重试必然再失败，
// 还白白消耗注册次数。这类调用失败应原样上抛，由调用方丢弃
// 会话状态重来（App 首页翻页失败即丢游标重拉第一页）。
type noAutoResetKey struct{}

// withFreshDevice 执行 call；call 因设备失效失败时，换一台新的匿名设备重新执行，
// 最多 c.deviceResets 次。设备被拒（ErrDeviceRejected）在任何读取上都换设备；
// 空结果（ErrAnonymousLimited）只在 playback 为 true 时换设备，
// 因为只有播放接口确定会对用过的设备返回空结果（2026-10-29 起），
// 其他读取返回空结果可能只是没有内容。
func withFreshDevice[T any](ctx context.Context, c *Client, playback bool, call func(context.Context) (T, error)) (T, error) {
	if c.deviceResets <= 0 || ctx.Value(freshDeviceKey{}) != nil || ctx.Value(noAutoResetKey{}) != nil {
		return call(ctx)
	}
	ctx = context.WithValue(ctx, freshDeviceKey{}, true)
	rotated := false
	for i := 0; ; i++ {
		gen := c.resetter.generation()
		v, err := call(ctx)
		if i >= c.deviceResets || !needsFreshDevice(err, playback) {
			if rotated {
				// 本次调用换过设备：最终仍是设备类错误 = 换机白费，
				// 记入刹车连击；否则说明换机有用，清零。
				c.noteRotationOutcome(needsFreshDevice(err, playback))
			}
			return v, err
		}
		if resetErr := c.resetFrom(ctx, gen, err); resetErr != nil {
			return v, err
		}
		rotated = true
	}
}

// noteRotationOutcome 记录一次自动换设备的成败并维护全局刹车。
func (c *Client) noteRotationOutcome(futile bool) {
	c.resetter.mu.Lock()
	defer c.resetter.mu.Unlock()
	if !futile {
		c.resetter.futileStreak = 0
		return
	}
	c.resetter.futileStreak++
	if c.resetter.futileStreak >= futileResetMax {
		c.resetter.brakeUntil = c.clock().Add(futileResetBrake)
		if c.logger != nil {
			c.logger.Printf("automatic device reset brake engaged: %d consecutive futile resets; pausing rotations for %s", c.resetter.futileStreak, futileResetBrake)
		}
		c.resetter.futileStreak = 0
	}
}

func needsFreshDevice(err error, playback bool) bool {
	if errors.Is(err, ErrDeviceRejected) {
		return true
	}
	return playback && errors.Is(err, ErrAnonymousLimited)
}

// futileResetMax / futileResetBrake 是全局刹车参数：连续这么多次
// 自动换设备都白费后，暂停自动换机这么久（原错误照常上抛）。
const (
	futileResetMax   = 3
	futileResetBrake = 10 * time.Minute
)

// resetFrom 在设备仍是第 gen 代时换一台新设备；已经换过就什么都不做。
// 全局刹车生效中则拒绝换机，让原错误上抛。
func (c *Client) resetFrom(ctx context.Context, gen uint64, cause error) error {
	c.resetter.mu.Lock()
	defer c.resetter.mu.Unlock()
	if c.resetter.gen != gen {
		return nil
	}
	if c.clock().Before(c.resetter.brakeUntil) {
		return errors.New("openhongguo: automatic device resets paused after repeated futile rotations")
	}
	if c.logger != nil {
		c.logger.Printf("anonymous device unusable (%v); registering a new one", cause)
	}
	if err := c.resetDevice(ctx); err != nil {
		if c.logger != nil {
			c.logger.Printf("registering a new anonymous device failed: %v", err)
		}
		return err
	}
	c.resetter.gen++
	return nil
}

// ResetDevice 丢弃当前匿名设备，并注册一台新设备。
// Options.DeviceResets 开启时（默认），客户端遇到设备被拒或播放返回空结果会自己调用它，
// 调用方通常不需要再手动调用。
func (c *Client) ResetDevice(ctx context.Context) error {
	c.resetter.mu.Lock()
	defer c.resetter.mu.Unlock()
	if err := c.resetDevice(ctx); err != nil {
		return err
	}
	c.resetter.gen++
	// 手动重置是用户明确的恢复动作：同时解除自动换机的全局刹车。
	c.resetter.futileStreak = 0
	c.resetter.brakeUntil = time.Time{}
	return nil
}

func (c *Client) resetDevice(ctx context.Context) error {
	if c.profileStore == nil {
		return ErrInvalidOptions
	}
	if err := c.profileStore.Reset(ctx); err != nil {
		return err
	}
	_, err := c.ensureGuest(ctx)
	return err
}
