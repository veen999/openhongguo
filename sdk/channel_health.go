package sdk

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// 本地取址通道的健康跟踪。平台逐通道开关播放发放，且官方客户端的
// 发放通道在 POST 与 GET 之间换过（2026-11-16 起 v5 POST 发放、旧
// 通道全空；2026-11-20 又出现 v5 全天空返而 tab 多集 GET 在发放的
// 时段）。取址链若每次都从链首逐个试，死通道的空请求与随之而来的
// 通道失败若误判成身份问题会让每次取址都白付一遍。这里按通道记最近成败：
// 空发放的通道标 down 一段时间，链首选最近成功的通道、跳过 down
// 的通道；全部 down 时不跳过（相位随时翻转，必须整链重探）。

// channelDownDuration 是一条通道空发放后被跳过的时长。取得短：相位
// 翻转以分钟计，45 秒足够让排队中的取址先用活通道，过期后自动重探。
const channelDownDuration = 45 * time.Second

// preferredTTL 是首选通道的记忆有效期：成功记录后 10 分钟内下一轮
// 取址仍排最前（成功的一定排最前）；超过则视为过期、落回 AB 配置/
// 注册形状序重新发现活通道——发放是逐通道间歇相位，十分钟前的成功
// 不再证明该通道此刻发放，抱着旧首选每集先白打一发。每次成功刷新
// （recordSuccess 更新 lastSuccess），TTL 以首选通道的 lastSuccess
// 为准，已随健康表持久化，重启后按真实年龄判断；无 lastSuccess 的
// 存量首选（旧档案）按过期处理。
const preferredTTL = 10 * time.Minute

// 本地取址通道名，与取址链中的尝试一一对应；channelV5Batch 是批量
// 解析的 v5 POST，与单集 v5 同端点但独立记账（批量退化与单集链的
// 健康互不牵连）。
const (
	channelDocV5         = "docv5"
	channelVideoModelV5  = "videomodelv5"
	channelV5            = "v5"
	channelPlayerV1      = "playerv1"
	channelTabMulti      = "tabmulti"
	channelPlayer        = "player"
	channelPlayerDL4     = "playerdl4"
	channelMultiV2       = "multiv2"
	channelMulti         = "multi"
	channelTab           = "tab"
	channelMobileSparse  = "mobilesparse"
	channelLegacyPreload = "legacypreload"
	channelLegacyDefault = "legacydefault"
	channelLegacyDetail  = "legacydetail"
	channelV5Batch       = "v5batch"
)

// resolveChannelOrder 是单集取址链里通道的经典顺序（健康计划的基准
// 序与全 down 时的回退序）。
var resolveChannelOrder = []string{
	channelDocV5, channelVideoModelV5, channelPlayerV1, channelTabMulti, channelPlayer, channelPlayerDL4, channelMobileSparse,
	channelLegacyPreload, channelMultiV2, channelMulti, channelTab, channelLegacyDefault, channelLegacyDetail,
}

type channelState struct {
	lastSuccess time.Time
	downUntil   time.Time
	consecEmpty int
}

// channelHealth 是 Client 上的通道健康表。零值可直接用；全部状态由
// mu 保护，下载并发取址可安全共用。状态随身份持久化，冷启动
// 直接复用，不再靠启动齐射重新发现活通道。
type channelHealth struct {
	mu        sync.Mutex
	states    map[string]*channelState
	preferred string
	// preferredConfig 是记录首选时的 AB 配置播放路径标签；
	// 配置在此后变化时，AB 置前重新生效一轮（见 resolveChainOrder）。
	// 空 = 无配置时记录或旧档案存量。
	preferredConfig string
}

func (h *channelHealth) stateLocked(name string) *channelState {
	if h.states == nil {
		h.states = make(map[string]*channelState)
	}
	st := h.states[name]
	if st == nil {
		st = &channelState{}
		h.states[name] = st
	}
	return st
}

// recordSuccess 记一次通道发放成功（拿到模型，随 ErrDRMProtected
// 返回的也算）：清掉 down 状态，并立即把该通道设为首选——下
// 一轮取址它排最前面（成功的一定排最前）。configPath 是记录
// 时刻的 AB 配置播放路径，用于识别配置后续变化。批量通道
// （v5batch）不在单集链内，只清 down、不抢首选。PLAYER 是
// 单次发放通道（同身份恰好发一次后恒空）：只清 down、永不
// 成为首选——否则每集链首都先白打一发已耗尽的 PLAYER，且旧
// 逻辑还会据此预轮换身份（每集轮换+toast，2026-12-16 用户
// 裁定身份复用如 hongguoTV）。只有可多次发放的通道能当首选；
// PLAYER 成功也不撤销已有首选。并发成功由 mu 串行化，最后
// 成功者胜。
func (h *channelHealth) recordSuccess(name string, now time.Time, configPath string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	st := h.stateLocked(name)
	st.lastSuccess = now
	st.downUntil = time.Time{}
	st.consecEmpty = 0
	if name == channelPlayer || name == channelPlayerDL4 {
		// 存量首选若是 PLAYER（旧版本记录）一并撤销。
		if h.preferred == channelPlayer || h.preferred == channelPlayerDL4 {
			h.preferred = ""
			h.preferredConfig = ""
		}
		return
	}
	for _, n := range resolveChannelOrder {
		if n == name {
			h.preferred = name
			h.preferredConfig = configPath
			break
		}
	}
}

// recordEmpty 记一次空发放：通道标 down channelDownDuration。
// 若空发放的正是首选，立即撤销首选（动态降级）：本轮链继续
// 向下走、新成功者接任首选；不留死首选跨集占链首。down 只
// 影响常规位置跳过，整轮全灭时补试仍会试它一次。
func (h *channelHealth) recordEmpty(name string, now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	st := h.stateLocked(name)
	st.consecEmpty++
	st.downUntil = now.Add(channelDownDuration)
	if h.preferred == name {
		h.preferred = ""
		h.preferredConfig = ""
	}
}

// dropPersonaPreferred 撤销画像不一致的存量首选：目录形状身份
// 的首选若是 videoModelV5（统一前记录），它硬编码 Redmi 画像、
// 对目录身份长期空返，绝不置前；直接清除，等下一次成功重新
// 记录。返回是否清除。
func (h *channelHealth) dropPersonaPreferred(registration string) bool {
	if !catalogShapeRegistration(registration) {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.preferred != channelVideoModelV5 {
		return false
	}
	h.preferred = ""
	h.preferredConfig = ""
	return true
}

// reset 清空健康表（用户手动重置身份时调用）。
func (h *channelHealth) reset() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.states = nil
	h.preferred = ""
	h.preferredConfig = ""
}

// restore 从持久化状态恢复健康表。存量首选若是 PLAYER（单次
// 发放通道，旧版本记录）直接丢弃：它永不该占链首。
func (h *channelHealth) restore(preferred, preferredConfig string, states map[string]ChannelHealthState) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if preferred == channelPlayer || preferred == channelPlayerDL4 {
		preferred, preferredConfig = "", ""
	}
	h.preferred = preferred
	h.preferredConfig = preferredConfig
	h.states = make(map[string]*channelState, len(states))
	for name, st := range states {
		copied := &channelState{consecEmpty: st.ConsecEmpty}
		if st.LastSuccess > 0 {
			copied.lastSuccess = time.UnixMilli(st.LastSuccess)
		}
		if st.DownUntil > 0 {
			copied.downUntil = time.UnixMilli(st.DownUntil)
		}
		h.states[name] = copied
	}
}

// snapshot 导出可持久化的健康状态。首选已过 TTL 时一并清除，
// 不把过期首选写回档案。
func (h *channelHealth) snapshot(now time.Time) (string, string, map[string]ChannelHealthState) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expirePreferredLocked(now)
	out := make(map[string]ChannelHealthState, len(h.states))
	for name, st := range h.states {
		saved := ChannelHealthState{ConsecEmpty: st.consecEmpty}
		if !st.lastSuccess.IsZero() {
			saved.LastSuccess = st.lastSuccess.UnixMilli()
		}
		if !st.downUntil.IsZero() {
			saved.DownUntil = st.downUntil.UnixMilli()
		}
		out[name] = saved
	}
	return h.preferred, h.preferredConfig, out
}

// expirePreferredLocked 在首选超过 preferredTTL（或无成功记录）
// 时清除首选。调用方须持 mu。
func (h *channelHealth) expirePreferredLocked(now time.Time) {
	if h.preferred == channelPlayer || h.preferred == channelPlayerDL4 {
		// PLAYER 单次发放永不首选（任何来源的存量一律撤销）。
		h.preferred = ""
		h.preferredConfig = ""
		return
	}
	if h.preferred == "" {
		return
	}
	st := h.states[h.preferred]
	if st != nil && !st.lastSuccess.IsZero() && now.Sub(st.lastSuccess) <= preferredTTL {
		return
	}
	h.preferred = ""
	h.preferredConfig = ""
}

// preferredChannel 返回当前首选通道与其记录时配置（可能为空）；
// 过 TTL 的首选视为不存在并清除，调用方落回 AB/形状序。
func (h *channelHealth) preferredChannel(now time.Time) (string, string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expirePreferredLocked(now)
	return h.preferred, h.preferredConfig
}

// isDown 报告通道当前是否处于 down 窗口内。
func (h *channelHealth) isDown(name string, now time.Time) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	st := h.states[name]
	return st != nil && now.Before(st.downUntil)
}

// chainPlan 是取址链开始时按健康状态定下的本轮尝试计划（快照）：
// 本轮内新记的 down 不改变本轮计划，整轮按同一身份走完既定
// 路由，不因单通道空返中途换身份或截断。
type chainPlan struct {
	down            map[string]bool
	allDown         bool
	preferred       string
	preferredConfig string
}

// plan 按当前健康状态生成一轮取址计划：首选是最近成功且未 down 的
// 通道；全部通道都 down 时 allDown 为真，计划不跳过任何通道（按
// 经典顺序整链重探，相位翻转靠这轮重新发现）。
func (h *channelHealth) plan(now time.Time) chainPlan {
	h.mu.Lock()
	defer h.mu.Unlock()
	p := chainPlan{down: make(map[string]bool, len(resolveChannelOrder))}
	downCount := 0
	for _, name := range resolveChannelOrder {
		if st := h.states[name]; st != nil && now.Before(st.downUntil) {
			p.down[name] = true
			downCount++
		}
	}
	p.allDown = downCount == len(resolveChannelOrder)
	h.expirePreferredLocked(now)
	if pref := h.preferred; pref != "" {
		known := false
		for _, name := range resolveChannelOrder {
			if name == pref {
				known = true
				break
			}
		}
		if known && !p.down[pref] {
			p.preferred = pref
			p.preferredConfig = h.preferredConfig
		}
	}
	return p
}

// attempt 报告本轮计划是否应尝试该通道的常规位置。全部 down 时恒
// 为真（整链重探）。
func (p chainPlan) attempt(name string) bool {
	return p.allDown || !p.down[name]
}

// isEmptyIssuanceError 报告一次通道失败是否为空发放：服务端回了
// 响应、却没有给这集的模型。空发放的实际形态（逐通道实现核对）：
//   - 200 空响应体，readAnonymous 映射为 ErrAnonymousLimited；
//   - 200 有响应体但无模型：finishMobileV5Playback 的「has no
//     entry/model for episode」、parseMultiPlayback 的「has no
//     model for episode」、protocol.ParsePlayback 的「playback
//     model missing…/unavailable」（video_model 直打与 tab/player
//     通道）。
//
// 其余失败都不证明通道不发放：传输错误（ErrTransport）、HTTP
// 状态（APIError）、业务码（CodeError：内容下架/限流/参数/验证/
// 设备被拒）、签名被拒、JSON 解析错误、上下文取消。把它们标
// down 会让一次网络抖动或一集下架内容毒化通道 45 秒，整链
// 完整性反而变差。
func isEmptyIssuanceError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrAnonymousLimited) {
		return true
	}
	// 已分类的错误（传输/HTTP/业务码/哨兵）都不是空发放；
	// 空发放只剩上面列出的无模型解析形态，按其固定文案识别。
	var apiErr *APIError
	var codeErr *CodeError
	if errors.As(err, &apiErr) || errors.As(err, &codeErr) ||
		errors.Is(err, ErrTransport) || errors.Is(err, ErrDeviceRejected) ||
		errors.Is(err, ErrRateLimited) || errors.Is(err, ErrAuthenticationRequired) ||
		errors.Is(err, ErrSignatureRejected) || errors.Is(err, ErrContentUnavailable) ||
		errors.Is(err, ErrParamInvalid) || errors.Is(err, ErrChallengeRequired) ||
		errors.Is(err, ErrNoPlayableStream) ||
		errors.Is(err, ErrSignerUnavailable) || errors.Is(err, ErrEndOfList) {
		return false
	}
	msg := err.Error()
	for _, shape := range []string{
		"has no entry for episode",
		"has no model for episode",
		"playback model missing",
		"playback model unavailable",
	} {
		if strings.Contains(msg, shape) {
			return true
		}
	}
	return false
}

// probeNoPoisonKey 标记检测（ProbeSigningMode）的通道尝试：
// 检测隔离（hongguoTV 口径）——成功与空返都不记健康表、不动
// 首选、不持久化；正式状态由真实播放路径维护。后台复核不带
// 此标记，照常记账维护判定。
type probeNoPoisonKey struct{}

func withProbeNoPoison(ctx context.Context) context.Context {
	return context.WithValue(ctx, probeNoPoisonKey{}, true)
}

// probeFastKey 标记快速检测：链首（首选/AB）命中即返回（正式链
// 本就如此），整链全空不做零等待重扫、轮换至多 1 次——检测
// 回答「现在能不能取到流」，不该跑满播放的深度重试（2026-12-16
// 用户实报本地检测太慢，此前 <1s）。
type probeFastKey struct{}

func withProbeFast(ctx context.Context) context.Context {
	return context.WithValue(ctx, probeFastKey{}, true)
}

func isProbeFast(ctx context.Context) bool {
	return ctx.Value(probeFastKey{}) != nil
}

// noteChannelOutcome 把一次通道尝试的结果记进健康跟踪：拿到模型是
// 成功；只有空发放（isEmptyIssuanceError）标 down。上下文取消、
// 设备被拒、传输/内容/解析类失败都不归咎于通道、不记录——通道
// 是否发放无从由这类失败判断，标 down 只会误跳活通道。
func (c *Client) noteChannelOutcome(ctx context.Context, name string, playback *model.Playback, err error) {
	if ctx.Value(probeNoPoisonKey{}) != nil {
		return
	}
	// 代际栅栏：尝试开始后身份已换（轮换/手动重置），旧身份的
	// 成败不记进新身份的健康表/首选。
	if !c.identityGenCurrent(ctx) {
		return
	}
	if playback != nil {
		// 成功只记健康：PLAYER 单次发放也不标记配额、不预
		// 轮换（身份复用，轮换只由整链全空一轮触发，见
		// rotation.go）；PLAYER 永不成为首选（recordSuccess）。
		c.channels.recordSuccess(name, c.clock(), c.configPlaybackPath())
		c.schedulePersistIdentityState()
		return
	}
	if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return
	}
	if !isEmptyIssuanceError(err) {
		return
	}
	c.channels.recordEmpty(name, c.clock())
	c.schedulePersistIdentityState()
}
