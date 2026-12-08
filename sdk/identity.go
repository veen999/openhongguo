package sdk

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
)

// 匿名身份只有一台：目录、评论、详情与播放共用同一组
// device_id/install_id/cdid/cookie/device_token，并持久化复用。
// 用户规则（2026-12-09）是硬边界：除首次无身份注册、以及用户在
// 「我的」明确手动重置外，任何失败都不得自动换身份。失败只能
// 同身份重试、换路由、冷却，或在达到阈值后提示用户手动重置。

const (
	registrationLegacyCatalog   = "legacy-catalog"
	registrationUnifiedEnriched = "unified-enriched"

	identityStateSchema = 1

	// 自动注册只发生在首次安装或上一次首次注册未完成时。小时
	// 上限与失败退避防止注册接口被反复撞；用户手动重置不被这
	// 套预算阻挡（只记账），避免惩罚性冷却违背用户明确选择。
	registrationHourlyCap = 3
	registrationWindow    = time.Hour

	// 身份异常提示阈值：确定设备拒绝一次即提示；已证实端点的
	// 110001 与整轮播放全空需要连续两轮。提示本身冷却 6 小时，
	// 非关键接口失败不计数、不提示。
	identityFailureThreshold  = 2
	manualResetPromptCooldown = 6 * time.Hour
	identityFailureDecay      = 30 * time.Minute
)

// ErrManualResetRecommended 表示当前匿名身份很可能已不可用，
// 应提示用户到「我的」手动重置。它包装原始错误，调用方仍可用
// errors.Is 匹配原始哨兵。SDK 不会因此自动注册新身份。
var ErrManualResetRecommended = errors.New("openhongguo: anonymous identity may be unusable; manual reset recommended")

// ErrRegistrationBackoff 表示自动注册正处于失败退避或小时预算
// 冷却中。用户手动重置不受此错误阻挡。
var ErrRegistrationBackoff = errors.New("openhongguo: anonymous registration is backing off")

type manualResetRecommendedError struct{ err error }

func (e *manualResetRecommendedError) Error() string {
	if e == nil || e.err == nil {
		return ErrManualResetRecommended.Error()
	}
	return ErrManualResetRecommended.Error() + ": " + e.err.Error()
}

func (e *manualResetRecommendedError) Unwrap() error { return e.err }

func (e *manualResetRecommendedError) Is(target error) bool {
	return target == ErrManualResetRecommended
}

type registrationBackoffError struct {
	retryAt time.Time
	err     error
}

func (e *registrationBackoffError) Error() string {
	if e == nil {
		return ErrRegistrationBackoff.Error()
	}
	msg := ErrRegistrationBackoff.Error()
	if !e.retryAt.IsZero() {
		msg += "; retry after " + e.retryAt.UTC().Format(time.RFC3339)
	}
	if e.err != nil {
		msg += ": " + e.err.Error()
	}
	return msg
}

func (e *registrationBackoffError) Unwrap() error { return e.err }

func (e *registrationBackoffError) Is(target error) bool {
	return target == ErrRegistrationBackoff
}

// RetryAt 返回自动注册最早可再尝试的时刻；err 不是注册退避时
// 返回零值。
func RegistrationRetryAt(err error) time.Time {
	var backoff *registrationBackoffError
	if errors.As(err, &backoff) {
		return backoff.retryAt
	}
	return time.Time{}
}

func identityKey(p *DeviceProfile) string {
	if p == nil {
		return ""
	}
	return p.DeviceID + "/" + p.InstallID + "/" + p.CDID
}

// ensureIdentityState 给旧档案补状态。ready 的旧身份只标记为
// legacy-catalog 并原地复用；未完成注册的档案没有服务端身份，
// 后续按统一富注册完成首次注册。返回状态是否被修改。
func ensureIdentityState(p *DeviceProfile, now time.Time) bool {
	if p == nil {
		return false
	}
	changed := false
	if p.State == nil {
		p.State = &IdentityState{}
		changed = true
	}
	st := p.State
	if st.Schema != identityStateSchema {
		st.Schema = identityStateSchema
		changed = true
	}
	if st.Registration == "" {
		if guestReady(p) {
			st.Registration = registrationLegacyCatalog
			if st.RegisteredAt == 0 && !p.CreatedAt.IsZero() {
				st.RegisteredAt = p.CreatedAt.UnixMilli()
			}
		} else {
			st.Registration = registrationUnifiedEnriched
		}
		changed = true
	}
	if guestReady(p) && st.RegisteredAt == 0 {
		if !p.CreatedAt.IsZero() {
			st.RegisteredAt = p.CreatedAt.UnixMilli()
		} else {
			st.RegisteredAt = now.UnixMilli()
		}
		changed = true
	}
	return changed
}

// hydrateIdentityStateLocked 把持久化的通道健康与本地判定装回
// 内存。调用方必须持有 guestMu；同一身份只装一次，避免覆盖本
// 进程内更新的健康状态。
func (c *Client) hydrateIdentityStateLocked(p *DeviceProfile) {
	if !guestReady(p) || p.State == nil {
		return
	}
	key := identityKey(p)
	if c.identityLoadedKey == key {
		return
	}
	c.identityLoadedKey = key
	c.channels.restore(p.State.ChannelPreferred, p.State.Channels)
	c.localVerdict.Store(p.State.LocalVerdict)
	c.localVerdictAtMs.Store(p.State.LocalVerdictAt)
	c.localVerdictTTLMs.Store(p.State.LocalVerdictTTL)
	c.lastLocalProbeAtMs.Store(p.State.LastLocalProbeAt)
	c.identityFailureStreak.Store(int32(p.State.IdentityFailureStreak))
	if c.signingMode() == SigningModeLocal {
		if verdict, fresh := c.localVerdictFresh(); fresh {
			if verdict == localVerdictAlive {
				c.effSignMode.Store(SigningModeLocal)
			} else if verdict == localVerdictDown {
				c.effSignMode.Store(SigningModeUnidbg)
			}
		}
	}
}

// persistIdentityRuntimeState 把内存中的通道健康、本地判定与
// 探测时刻合并回档案文件。它只合并运行状态，不触碰身份字段、
// 注册预算或提示计数；身份已变化时放弃写入，避免旧状态串到新
// 身份上。
func (c *Client) persistIdentityRuntimeState(ctx context.Context) error {
	if c.profileStore == nil {
		return nil
	}
	c.guestMu.Lock()
	defer c.guestMu.Unlock()
	p, err := c.profileStore.Load(ctx)
	if err != nil {
		if errors.Is(err, ErrProfileNotFound) {
			return nil
		}
		return err
	}
	if !guestReady(p) {
		return nil
	}
	if c.identityLoadedKey != "" && c.identityLoadedKey != identityKey(p) {
		return nil
	}
	ensureIdentityState(p, c.clock())
	preferred, channels := c.channels.snapshot()
	p.State.ChannelPreferred = preferred
	p.State.Channels = channels
	p.State.LocalVerdict = c.localVerdict.Load()
	p.State.LocalVerdictAt = c.localVerdictAtMs.Load()
	p.State.LocalVerdictTTL = c.localVerdictTTLMs.Load()
	p.State.LastLocalProbeAt = c.lastLocalProbeAtMs.Load()
	return c.profileStore.Save(ctx, p)
}

// schedulePersistIdentityState 防抖保存运行状态：播放链一次会记
// 多条通道结果，不逐条写文件；1 秒内合并成一次。
func (c *Client) schedulePersistIdentityState() {
	if c.profileStore == nil {
		return
	}
	c.statePersistMu.Lock()
	defer c.statePersistMu.Unlock()
	if c.statePersistTimer != nil {
		c.statePersistTimer.Stop()
	}
	c.statePersistTimer = time.AfterFunc(time.Second, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = c.persistIdentityRuntimeState(ctx)
	})
}

// flushIdentityState 立即保存运行状态，供手动重置与测试使用。
func (c *Client) flushIdentityState(ctx context.Context) error {
	c.statePersistMu.Lock()
	if c.statePersistTimer != nil {
		c.statePersistTimer.Stop()
		c.statePersistTimer = nil
	}
	c.statePersistMu.Unlock()
	return c.persistIdentityRuntimeState(ctx)
}

func pruneRegistrationAttempts(st *IdentityState, now time.Time) {
	if st == nil || len(st.RegistrationAttempts) == 0 {
		return
	}
	cutoff := now.Add(-registrationWindow).UnixMilli()
	kept := st.RegistrationAttempts[:0]
	for _, at := range st.RegistrationAttempts {
		if at > cutoff {
			kept = append(kept, at)
		}
	}
	st.RegistrationAttempts = kept
}

// registrationBackoffUntil 返回自动注册当前应冷却到的时刻；
// 零值表示可以尝试。manual=true 时永远放行。
func registrationBackoffUntil(st *IdentityState, now time.Time, manual bool) time.Time {
	if manual || st == nil {
		return time.Time{}
	}
	pruneRegistrationAttempts(st, now)
	var until time.Time
	if st.RegistrationRetryAt > now.UnixMilli() {
		until = time.UnixMilli(st.RegistrationRetryAt)
	}
	if len(st.RegistrationAttempts) >= registrationHourlyCap {
		capUntil := time.UnixMilli(st.RegistrationAttempts[0]).Add(registrationWindow)
		if capUntil.After(until) {
			until = capUntil
		}
	}
	if until.After(now) {
		return until
	}
	return time.Time{}
}

func registrationFailureBackoff(failures int) time.Duration {
	if failures <= 0 {
		return 0
	}
	backoff := 30 * time.Second
	for i := 1; i < failures && backoff < 5*time.Minute; i++ {
		backoff *= 2
	}
	if backoff > 5*time.Minute {
		backoff = 5 * time.Minute
	}
	return backoff
}

// registerUnifiedLocked 注册 p 这台统一身份。调用方必须持有
// guestMu。manual 表示用户明确手动重置：绕过自动预算/退避，
// 但仍记录尝试。注册请求只发一次，不走通用重试——响应丢失时
// 原样重发可能在服务端多注册一台身份。
func (c *Client) registerUnifiedLocked(ctx context.Context, p *DeviceProfile, manual bool) error {
	now := c.clock()
	ensureIdentityState(p, now)
	st := p.State
	if until := registrationBackoffUntil(st, now, manual); !until.IsZero() {
		_ = c.profileStore.Save(ctx, p)
		return &registrationBackoffError{retryAt: until}
	}
	pruneRegistrationAttempts(st, now)
	st.RegistrationAttempts = append(st.RegistrationAttempts, now.UnixMilli())
	st.Registration = registrationUnifiedEnriched
	if err := c.profileStore.Save(ctx, p); err != nil {
		return err
	}

	dev := c.deviceOf(p)
	body, err := protocol.BuildPlaybackRegisterBody(protocol.RegisterIdentity{
		CDID: p.CDID, OpenUDID: p.OpenUDID, ClientUDID: p.ClientUDID, OAID: p.OAID, ReqID: p.ReqID,
		Device: dev,
	}, now)
	if err != nil {
		return c.noteRegistrationFailureLocked(ctx, p, err)
	}
	if len(body) < 6 || body[0] != 0x74 || body[1] != 0x63 {
		return c.noteRegistrationFailureLocked(ctx, p, ErrSignerUnavailable)
	}
	q := url.Values{}
	q.Set("tt_data", "a")
	q.Set("cronet_version", "8d40f833_2026-03-03")
	q.Set("ttnet_version", "4.2.243.31-douyin")
	q.Set("use_store_region_cookie", "1")
	headers := map[string]string{
		"User-Agent":                fmt.Sprintf("%s/72232 (Linux; U; Android %s; zh_CN; %s; Build/%s)", protocol.Package, dev.OSVersion, dev.Model, dev.Build),
		"Accept":                    "application/json",
		"Content-Type":              "application/octet-stream;tt-data=a",
		"log-encode-type":           "gzip",
		"x-ss-dp":                   protocol.AID,
		"x-ss-req-ticket":           strconv.FormatInt(now.UnixMilli(), 10),
		"x-vc-bdturing-sdk-version": "4.0.3.cn",
		"lc":                        "101",
		"sdk-version":               "2",
		"passport-sdk-version":      "5051452",
		"x-neptune":                 "-8|50:51:59:30:40:47:49:39",
		"X-SS-STUB":                 protocol.ContentMD5(body),
	}
	raw, cookies, err := c.doOnce(ctx, "POST", c.unifiedRegisterOrigin()+protocol.PathRegister+"?"+q.Encode(), headers, body, 0)
	if err != nil {
		return c.noteRegistrationFailureLocked(ctx, p, err)
	}
	registered, err := protocol.ParseRegister(raw)
	if err != nil {
		return c.noteRegistrationFailureLocked(ctx, p, err)
	}
	p.DeviceID = registered.DeviceID
	p.InstallID = registered.InstallID
	p.DeviceToken = registered.DeviceToken
	applyGuestCookies(p, cookies)
	st.RegisteredAt = c.clock().UnixMilli()
	st.ManualResetPending = false
	st.RegistrationFailures = 0
	st.RegistrationRetryAt = 0
	st.IdentityFailureStreak = 0
	st.LastIdentityFailureAt = 0
	st.LastIdentityFailureKind = ""
	st.LastManualResetPromptAt = 0
	if err := c.profileStore.Save(ctx, p); err != nil {
		return err
	}
	c.identityLoadedKey = ""
	c.hydrateIdentityStateLocked(p)
	return nil
}

func (c *Client) noteRegistrationFailureLocked(ctx context.Context, p *DeviceProfile, cause error) error {
	now := c.clock()
	st := p.State
	st.RegistrationFailures++
	retryAt := now.Add(registrationFailureBackoff(st.RegistrationFailures))
	st.RegistrationRetryAt = retryAt.UnixMilli()
	_ = c.profileStore.Save(ctx, p)
	if c.logger != nil {
		c.logger.Printf("anonymous registration failed (%d consecutive): %v", st.RegistrationFailures, cause)
	}
	return &registrationBackoffError{retryAt: retryAt, err: cause}
}

type identityPolicy int

const (
	identityPolicyCore identityPolicy = iota
	identityPolicyNoncritical
	identityPolicyPlayback
	identityPolicyVideoDetail
)

type identityGuardKey struct{}

// withIdentityGuard 执行一次调用并记录身份健康。它绝不换身份、
// 绝不重调 call：核心接口的确定设备拒绝、已证实端点的 110001
// 或整轮播放全空累计到阈值后，只把错误包装成
// ErrManualResetRecommended，提示用户手动重置。
func withIdentityGuard[T any](ctx context.Context, c *Client, playback bool, call func(context.Context) (T, error)) (T, error) {
	policy := identityPolicyCore
	if playback {
		policy = identityPolicyPlayback
	}
	return withIdentityPolicy(ctx, c, policy, call)
}

// withNoncriticalIdentityGuard 用于猜你喜欢、相关作品、评论、
// 配置等非关键调用：失败原样上抛给调用方降级，不累计身份异常、
// 不提示重置，更不换身份。
// withVideoDetailIdentityGuard 用于 video_detail 详情/选集：只有
// 这条已证实端点自身的成功才能清除 video_detail_110001 连击，
// 搜索/季表/猜你喜欢成功不能掩盖详情持续被拒。
func withVideoDetailIdentityGuard[T any](ctx context.Context, c *Client, call func(context.Context) (T, error)) (T, error) {
	return withIdentityPolicy(ctx, c, identityPolicyVideoDetail, call)
}

func withNoncriticalIdentityGuard[T any](ctx context.Context, c *Client, call func(context.Context) (T, error)) (T, error) {
	return withIdentityPolicy(ctx, c, identityPolicyNoncritical, call)
}

func withIdentityPolicy[T any](ctx context.Context, c *Client, policy identityPolicy, call func(context.Context) (T, error)) (T, error) {
	if ctx.Value(identityGuardKey{}) != nil || ctx.Value(noAutoResetKey{}) != nil {
		return call(ctx)
	}
	ctx = context.WithValue(ctx, identityGuardKey{}, true)
	v, err := call(ctx)
	if err == nil || errors.Is(err, ErrDRMProtected) {
		switch policy {
		case identityPolicyPlayback:
			c.noteIdentitySuccess(ctx, "playback_empty", "device_rejected")
		case identityPolicyVideoDetail:
			c.noteIdentitySuccess(ctx, "video_detail_110001", "device_rejected")
		case identityPolicyCore:
			c.noteIdentitySuccess(ctx, "device_rejected")
		case identityPolicyNoncritical:
			// 非关键成功不证明核心端点恢复，不清连击。
		}
		return v, err
	}
	if policy == identityPolicyNoncritical {
		return v, err
	}
	kind, definitive, counts := classifyIdentityFailure(err, policy)
	if !counts {
		return v, err
	}
	if c.noteIdentityFailure(ctx, kind, definitive) {
		return v, &manualResetRecommendedError{err: err}
	}
	return v, err
}

func classifyIdentityFailure(err error, policy identityPolicy) (kind string, definitive bool, counts bool) {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, ErrManualResetRecommended) || errors.Is(err, ErrRegistrationBackoff) {
		return "", false, false
	}
	var codeErr *CodeError
	if errors.As(err, &codeErr) && codeErr.Code == 110001 {
		// 110001 只在 video_detail 上被实证为身份拒绝；其它端点
		// 已在 readAnonymous 降级为未知错误，这里再守一道。
		if codeErr.Path == protocol.PathSeries {
			return "video_detail_110001", false, true
		}
		return "", false, false
	}
	if errors.Is(err, ErrDeviceRejected) {
		return "device_rejected", true, true
	}
	if policy == identityPolicyPlayback && errors.Is(err, ErrAnonymousLimited) {
		return "playback_empty", false, true
	}
	return "", false, false
}

// noteIdentitySuccess 只清除 kinds 指定的异常连击：无关端点成功
// 不能掩盖 video_detail/播放持续失败。没有连击时不做文件 IO。
func (c *Client) noteIdentitySuccess(ctx context.Context, kinds ...string) {
	if c.profileStore == nil || c.identityFailureStreak.Load() == 0 {
		return
	}
	c.guestMu.Lock()
	defer c.guestMu.Unlock()
	p, err := c.profileStore.Load(ctx)
	if err != nil || !guestReady(p) {
		return
	}
	ensureIdentityState(p, c.clock())
	if p.State.IdentityFailureStreak == 0 {
		c.identityFailureStreak.Store(0)
		return
	}
	matched := false
	for _, kind := range kinds {
		if p.State.LastIdentityFailureKind == kind {
			matched = true
			break
		}
	}
	if !matched {
		return
	}
	p.State.IdentityFailureStreak = 0
	p.State.LastIdentityFailureAt = 0
	p.State.LastIdentityFailureKind = ""
	if err := c.profileStore.Save(ctx, p); err == nil {
		c.identityFailureStreak.Store(0)
	}
}

// noteIdentityFailure 累计一次身份异常并报告是否应提示用户手动
// 重置。提示有冷却；冷却内只累计、不重复打扰。
func (c *Client) noteIdentityFailure(ctx context.Context, kind string, definitive bool) bool {
	if c.profileStore == nil {
		return false
	}
	c.guestMu.Lock()
	defer c.guestMu.Unlock()
	p, err := c.profileStore.Load(ctx)
	if err != nil || !guestReady(p) {
		return false
	}
	now := c.clock()
	ensureIdentityState(p, now)
	st := p.State
	if st.LastIdentityFailureAt > 0 && now.UnixMilli()-st.LastIdentityFailureAt > identityFailureDecay.Milliseconds() {
		st.IdentityFailureStreak = 0
	}
	st.IdentityFailureStreak++
	st.LastIdentityFailureAt = now.UnixMilli()
	st.LastIdentityFailureKind = kind
	threshold := identityFailureThreshold
	if definitive {
		threshold = 1
	}
	prompt := st.IdentityFailureStreak >= threshold &&
		(st.LastManualResetPromptAt == 0 || now.UnixMilli()-st.LastManualResetPromptAt >= manualResetPromptCooldown.Milliseconds())
	if prompt {
		st.LastManualResetPromptAt = now.UnixMilli()
	}
	if err := c.profileStore.Save(ctx, p); err != nil {
		return false
	}
	c.identityFailureStreak.Store(int32(st.IdentityFailureStreak))
	if prompt && c.logger != nil {
		c.logger.Printf("anonymous identity may be unusable (%s, streak %d); manual reset recommended, not rotating automatically", kind, st.IdentityFailureStreak)
	}
	return prompt
}

// IdentityHealth 是当前匿名身份的健康摘要，供绑定层/界面展示
// 是否应提示手动重置。它不包含 device_id 等身份标识。
type IdentityHealth struct {
	Registration           string `json:"registration"`
	RegisteredAt           int64  `json:"registeredAt"`
	FailureStreak          int    `json:"failureStreak"`
	LastFailureKind        string `json:"lastFailureKind,omitempty"`
	ManualResetRecommended bool   `json:"manualResetRecommended"`
}

// IdentityHealth 返回持久化的身份健康状态；尚无身份时返回零值。
func (c *Client) IdentityHealth(ctx context.Context) (IdentityHealth, error) {
	if c.profileStore == nil {
		return IdentityHealth{}, ErrInvalidOptions
	}
	c.guestMu.Lock()
	defer c.guestMu.Unlock()
	p, err := c.profileStore.Load(ctx)
	if err != nil {
		if errors.Is(err, ErrProfileNotFound) {
			return IdentityHealth{}, nil
		}
		return IdentityHealth{}, err
	}
	if !guestReady(p) {
		return IdentityHealth{}, nil
	}
	ensureIdentityState(p, c.clock())
	st := p.State
	return IdentityHealth{
		Registration:           st.Registration,
		RegisteredAt:           st.RegisteredAt,
		FailureStreak:          st.IdentityFailureStreak,
		LastFailureKind:        st.LastIdentityFailureKind,
		ManualResetRecommended: st.IdentityFailureStreak >= identityFailureThreshold || st.LastIdentityFailureKind == "device_rejected",
	}, nil
}
