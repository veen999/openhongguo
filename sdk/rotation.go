package sdk

import (
	"context"
	"errors"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// 自动身份轮换（身份复用，2026-12-16 用户裁定）：一台匿名
// 身份默认长期复用、跨集不换——参照 hongguoTV（单身份复用，
// 整链全空多轮后才被动轮换）与 Veyra（单身份长复用、全空
// 只冷却不轮换）。发放成功永不触发轮换：PLAYER 是单次发放
// 通道（同身份恰好发一次后恒空，docV5 等可多次连发），旧
// 逻辑 PLAYER 成功即标记配额已花、下一集预轮换，且 PLAYER
// 被记为首选占链首，造成每集轮换+提示——已废除（PLAYER 永
// 不首选见 channel_health.go，quota_spent 仅档案兼容恒
// false）。轮换唯一触发：前台本地取址连续 >=2 轮整链纯空
// 发放（每轮为一遍完整取址链，链内已含零等待重扫；第一轮
// 全空先同身份再跑一轮，相位翻转常在第二轮命中），之后才
// 静默轮换新身份（TV 注册形状）立即重试整链，新身份同样要
// 连续 2 轮全空才再轮换。明确错误（身份拒绝/传输/业务码）
// 不轮换：换身份救不了，还给注册面加压；明确错误仍隔
// localRetryDelay 同身份重试一次。投机取址（预加载/预热，
// PlaybackOptions.Speculative）单遍即返、永不轮换，失败等
// 用户真正播放时前台再走完整编排。单次请求至多轮换
// maxRotationsPerRequest 次；全局冷却轮换成功 30 秒、轮换后
// 仍全空 5 秒，但冷却不许把同请求内的轮换挡超过
// maxRotationCooldownWaitInRequest（同请求内累计等待上限）
// ——等满即照常轮换。轮换保留通道健康/动态首选与策略状态
// （与身份无关，见 reset.go）。设置可关
// （SetAutoRotateIdentity，默认开）。
const (
	maxRotationsPerRequest = 1
	// allEmptyRoundsBeforeRotation 是轮换门槛：同一身份连续
	// 整链纯空达到此轮数才被动轮换（hongguoTV 口径），单轮
	// 全空只同身份重试，绝不每集/单轮即换。
	allEmptyRoundsBeforeRotation = 2
)

var (
	rotationCooldownAfterSuccess = 30 * time.Second
	rotationCooldownAfterFailure = 5 * time.Second
	// maxRotationCooldownWaitInRequest 是同请求内为全局冷却累计
	// 最多等待的时长：成功冷却 30 秒不许把本次轮换挡满 30 秒，
	// 多次轮换也不逐次各等 5 秒拖死取址。
	maxRotationCooldownWaitInRequest = 5 * time.Second
)

// SetAutoRotateIdentity 开关自动身份轮换（设置页「自动轮换身份」，
// 默认开，2026-12-16 用户批准）。关掉后全空只同身份重试/远程
// 兜底，持续失败提示手动重置。
func (c *Client) SetAutoRotateIdentity(enabled bool) {
	c.autoRotate.Store(enabled)
}

// AutoRotateIdentity 报告自动轮换当前是否开启。
func (c *Client) AutoRotateIdentity() bool {
	return c.autoRotate.Load()
}

// noteChainAllEmpty 累计一轮整链纯空发放，返回累计连续轮数。
// 连击绑身份代际：换过身份后旧连击不带进新身份（并发请求在
// 旧身份上攒的轮数不能成为轮换新身份的理由）。
func (c *Client) noteChainAllEmpty() int {
	gen := c.identityGeneration()
	c.rotationMu.Lock()
	defer c.rotationMu.Unlock()
	if c.rotationStreakGen != gen {
		c.rotationStreakGen = gen
		c.rotationAllEmptyStreak = 0
	}
	c.rotationAllEmptyStreak++
	return c.rotationAllEmptyStreak
}

// clearAllEmptyStreak 在取址成功或明确错误时清零连续全空计数：
// 成功说明身份活着；明确错误不是发放相位，不该累计成轮换理由。
func (c *Client) clearAllEmptyStreak() {
	c.rotationMu.Lock()
	c.rotationAllEmptyStreak = 0
	c.rotationMu.Unlock()
}

// rotationCooldownWait 返回全局轮换冷却的剩余等待（已过为 0）。
func (c *Client) rotationCooldownWait() time.Duration {
	c.rotationMu.Lock()
	defer c.rotationMu.Unlock()
	if wait := c.rotationCooldownUntil.Sub(c.clock()); wait > 0 {
		return wait
	}
	return 0
}

// noteRotationOutcome 记录一次轮换的结局并设定全局冷却：轮换后
// 取到流冷却 30 秒（新身份活着，别再换）；轮换后仍全空冷却
// 5 秒（下一次请求还能再掷，但不连环注册）。
func (c *Client) noteRotationOutcome(success bool) {
	c.rotationMu.Lock()
	defer c.rotationMu.Unlock()
	cooldown := rotationCooldownAfterFailure
	if success {
		cooldown = rotationCooldownAfterSuccess
		c.rotationAllEmptyStreak = 0
	}
	c.rotationCooldownUntil = c.clock().Add(cooldown)
}

// rotateIdentity 执行一次自动轮换：与手动重置同一条注册路径
// （TV 形状、清通道健康/首选/判定），只差触发方与
// 日志。调用方不得持有 guestMu/resetter.mu。全局冷却在此等待，
// 但同请求内最多等 maxRotationCooldownWaitInRequest，等满即
// 照常轮换——冷却防的是连环注册，不是把本次取址拖死。
func (c *Client) rotateIdentity(ctx context.Context) error {
	budget := maxRotationCooldownWaitInRequest
	_, err := c.rotateIdentityBudget(ctx, &budget, c.identityGeneration())
	return err
}

// rotateIdentityBudget 同 rotateIdentity，冷却等待从同请求共享
// 的 budget 里扣：budget 耗尽后轮换不再等待。expectedGen 是本
// 请求攒全空连击时的身份代际：轮换单飞——并发另一路已换过
// 身份（代际已变）时不再重复注册，返回 rotated=false，调用方
// 改在新身份上重试整链。
func (c *Client) rotateIdentityBudget(ctx context.Context, budget *time.Duration, expectedGen uint64) (bool, error) {
	if wait := c.rotationCooldownWait(); wait > 0 && *budget > 0 {
		if wait > *budget {
			wait = *budget
		}
		if err := sleepContext(ctx, wait); err != nil {
			return false, err
		}
		*budget -= wait
	}
	did, err := c.resetDeviceGen(ctx, false, &expectedGen)
	if err != nil {
		if c.logger != nil {
			c.logger.Printf("anonymous identity auto-rotation failed: %v", err)
		}
		return false, err
	}
	if !did {
		return false, nil
	}
	c.rotationMu.Lock()
	c.rotationCount++
	count := c.rotationCount
	c.rotationAllEmptyStreak = 0
	c.rotationMu.Unlock()
	c.lastAutoRotationAtMs.Store(c.clock().UnixMilli())
	if c.logger != nil {
		c.logger.Printf("anonymous identity auto-rotated (rotation %d)", count)
	}
	return true, nil
}

// chainAttemptFunc 跑一遍本地取址链，返回模型、错误与本轮是否
// 整链纯空发放。调用方负责 ctx 超时/重签绕过等口径。
type chainAttemptFunc func() (*model.Playback, error, bool)

// resolveLocalWithRotation 是本地锚点取址的轮换编排（身份复用）：
// 第一遍整链 → 整链纯空先同身份再跑一轮，连续
// allEmptyRoundsBeforeRotation 轮纯空才轮换身份立即重试整链，
// 新身份同门槛，至多 maxRotationsPerRequest 次轮换。发放成功
// （含 PLAYER 单次通道）不预轮换、下一集同身份复用。明确错误
// 隔 localRetryDelay 同身份重试一次；身份拒绝不重试不轮换。
// allowRotation=false（投机取址：预加载/预热）只跑单遍整链、
// 失败即返，永不轮换也不累计全空连击——预加载失败不该换掉
// 正在播的身份，用户切过去时前台再走完整编排。轮换注册失败
// 返回原全空错误（不把注册错误冒充取址结论）。返回 rotated
// 报告本次请求内是否发生过轮换（检测/UI 如实展示）。
func (c *Client) resolveLocalWithRotation(ctx context.Context, attempt chainAttemptFunc, allowRotation bool) (playback *model.Playback, err error, rotated bool) {
	attemptGen := c.identityGeneration()
	playback, err, allEmpty := attempt()
	if playback != nil {
		c.clearAllEmptyStreak()
		return playback, err, false
	}
	if !allowRotation {
		return nil, err, false
	}
	if errors.Is(err, ErrDeviceRejected) || ctx.Err() != nil {
		c.clearAllEmptyStreak()
		return nil, err, false
	}
	rotations := 0
	otherIdentityRetries := 0
	waitBudget := maxRotationCooldownWaitInRequest
	// 单次播放请求至多轮换一次（hongguoTV 口径）：轮换后仍
	// 全空就把失败交回策略层（远程兜底/下一次请求再评估），
	// 不在同一次请求里连环注册重掷。
	rotationCap := maxRotationsPerRequest
	consecutiveAllEmpty := 0
	explicitRetried := false
	for {
		if !allEmpty {
			// 明确错误不是发放相位：清连击，隔几秒同身份
			// 重试一次（抖动/短限发口径）；重试仍明确错误
			// 即返回，转全空则进全空计数。轮换后出现明确
			// 错误直接返回（新身份明确失败，换身份救不了）。
			c.clearAllEmptyStreak()
			consecutiveAllEmpty = 0
			// 全 ByteVC2 是身份+集编码分桶，同身份重试编码桶
			// 不变，不白跑一轮整链，直接交上层备用身份救援。
			if errors.Is(err, ErrNoPlayableStream) {
				return nil, err, rotated
			}
			if explicitRetried || rotated || errors.Is(err, ErrDeviceRejected) || ctx.Err() != nil {
				if rotated {
					c.noteRotationOutcome(false)
				}
				return nil, err, rotated
			}
			explicitRetried = true
			if waitErr := sleepContext(ctx, localRetryDelay); waitErr != nil {
				return nil, err, rotated
			}
		} else {
			consecutiveAllEmpty++
			c.noteChainAllEmpty()
			if consecutiveAllEmpty >= allEmptyRoundsBeforeRotation {
				if !c.autoRotate.Load() || rotations >= rotationCap || ctx.Err() != nil {
					if rotated {
						c.noteRotationOutcome(false)
					}
					return nil, err, rotated
				}
				didRotate, rotErr := c.rotateIdentityBudget(ctx, &waitBudget, attemptGen)
				if rotErr != nil {
					if rotated {
						c.noteRotationOutcome(false)
					}
					return nil, err, rotated
				}
				if !didRotate {
					// 并发另一路已换过身份（单飞）：不在新身份上
					// 再注册一台，改用新身份重试整链；只容忍一次，
					// 身份被反复更换时诚实返回原全空错误。
					otherIdentityRetries++
					if otherIdentityRetries > 1 {
						return nil, err, rotated
					}
					attemptGen = c.identityGeneration()
					consecutiveAllEmpty = 0
					playback, err, allEmpty = attempt()
					if playback != nil {
						c.clearAllEmptyStreak()
						return playback, err, rotated
					}
					if errors.Is(err, ErrDeviceRejected) || ctx.Err() != nil {
						c.clearAllEmptyStreak()
						return nil, err, rotated
					}
					continue
				}
				rotated = true
				rotations++
				attemptGen = c.identityGeneration()
				consecutiveAllEmpty = 0
				// 新身份立即重试整链，不等重试间隔——发放
				// 窗口在注册后开头（t0）。
			}
			// 未达门槛：同身份立即再跑一轮整链（链内已有
			// 零等待重扫，第二轮常命中刚翻转的活通道）。
		}
		playback, err, allEmpty = attempt()
		if playback != nil {
			if rotated {
				c.noteRotationOutcome(true)
			} else {
				c.clearAllEmptyStreak()
			}
			return playback, err, rotated
		}
		if errors.Is(err, ErrDeviceRejected) || ctx.Err() != nil {
			c.clearAllEmptyStreak()
			if rotated {
				c.noteRotationOutcome(false)
			}
			return nil, err, rotated
		}
	}
}

// autoRotationCount 返回进程内累计自动轮换次数。
func (c *Client) autoRotationCount() int {
	c.rotationMu.Lock()
	defer c.rotationMu.Unlock()
	return c.rotationCount
}
