package sdk

import (
	"context"
	"errors"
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
	registrationCatalog         = "catalog"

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
		} else {
			st.Registration = registrationCatalog
		}
		changed = true
	}
	if guestReady(p) && st.RegisteredAt == 0 {
		// 存量身份无续期时刻：以现在为基准，6 小时后才续期，
		// 不在升级首启立刻重注册。
		st.RegisteredAt = now.UnixMilli()
		changed = true
	}
	// apk_first_install_time 播种：存量档案用创建时间（无则注册
	// 时刻/现在）固定下来，此后跨注册不变。
	if st.ApkFirstInstallTime == 0 {
		switch {
		case !p.CreatedAt.IsZero():
			st.ApkFirstInstallTime = p.CreatedAt.UnixMilli()
		case st.RegisteredAt != 0:
			st.ApkFirstInstallTime = st.RegisteredAt
		default:
			st.ApkFirstInstallTime = now.UnixMilli()
		}
		changed = true
	}
	// 存量已注册身份至少查过一次 OAID：query_times 播种为 1，
	// 下一次注册递增为 2；未注册档案从 0 起、首注册为 1。
	if guestReady(p) && st.OAIDQueryTimes == 0 {
		st.OAIDQueryTimes = 1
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
	c.channels.restore(p.State.ChannelPreferred, p.State.ChannelPreferredConfig, p.State.Channels)
	c.localVerdict.Store(p.State.LocalVerdict)
	c.localVerdictAtMs.Store(p.State.LocalVerdictAt)
	c.localVerdictTTLMs.Store(p.State.LocalVerdictTTL)
	c.lastLocalProbeAtMs.Store(p.State.LastLocalProbeAt)
	c.identityFailureStreak.Store(int32(p.State.IdentityFailureStreak))
	// quota_spent 存量标记不再装载：配额预轮换已废除（身份
	// 复用，轮换只由整链全空触发），旧档案带 true 也不轮换。
	c.quotaSpent.Store(false)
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
	preferred, preferredConfig, channels := c.channels.snapshot(c.clock())
	p.State.ChannelPreferred = preferred
	p.State.ChannelPreferredConfig = preferredConfig
	p.State.Channels = channels
	p.State.LocalVerdict = c.localVerdict.Load()
	p.State.LocalVerdictAt = c.localVerdictAtMs.Load()
	p.State.LocalVerdictTTL = c.localVerdictTTLMs.Load()
	p.State.LastLocalProbeAt = c.lastLocalProbeAtMs.Load()
	// quota_spent 只为档案兼容保留，恒写 false（见上）。
	p.State.QuotaSpent = false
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

// registerIdentityLocked 注册 p 这台单身份。调用方必须持有
// guestMu。manual 表示用户明确手动重置：绕过自动预算/退避，
// 但仍记录尝试。注册请求只发一次，不走通用重试——响应丢失时
// 原样重发可能在服务端多注册一台身份。
func (c *Client) registerIdentityLocked(ctx context.Context, p *DeviceProfile, manual bool) error {
	now := c.clock()
	ensureIdentityState(p, now)
	st := p.State
	if until := registrationBackoffUntil(st, now, manual); !until.IsZero() {
		_ = c.profileStore.Save(ctx, p)
		return &registrationBackoffError{retryAt: until}
	}
	pruneRegistrationAttempts(st, now)
	st.RegistrationAttempts = append(st.RegistrationAttempts, now.UnixMilli())
	st.Registration = registrationCatalog
	// 注册自洽（slice 1）：apk_first_install_time 已由
	// ensureIdentityState 播种并持久化，跨注册不变；OAID 值
	// 保持不变，query_times 本次注册 +1 并先落盘（注册失败
	// 也算查过一次）；OAID 对象 req_id 每次现生成、与 OAID
	// 值及 header req_id 相互独立，不再复用。
	if p.OAID == "" {
		p.OAID = randomUUID()
	}
	st.OAIDQueryTimes++
	oaidReqID := randomUUID()
	if err := c.profileStore.Save(ctx, p); err != nil {
		return err
	}

	// 注册体走 TV 74332 头 + 官方字段集（OAID 对象、custom
	// 四键、apk_first_install_time、sdk_version rc.33 老栈
	// 覆写，见 BuildTVRegisterBody），host/query 走老栈
	// applog 形状（log.snssdk.com、tt_data=a，见
	// performRegistration）。doc builder（BuildRegisterBody）
	// 保留未用，作回滚/探针对照。只影响首次注册与用户手动
	// 重置/自动轮换后的新身份。
	registered, cookies, err := c.performRegistration(ctx, p, now, oaidReqID)
	if err != nil {
		return c.noteRegistrationFailureLocked(ctx, p, err)
	}
	p.DeviceID = registered.DeviceID
	p.InstallID = registered.InstallID
	p.DeviceToken = registered.DeviceToken
	if registered.KlinkEgdi != "" {
		p.KlinkEgdi = registered.KlinkEgdi
	}
	applyGuestCookies(p, cookies)
	st.RegisteredAt = c.clock().UnixMilli()
	st.ManualResetPending = false
	st.RegistrationFailures = 0
	st.RegistrationRetryAt = 0
	st.IdentityFailureStreak = 0
	st.LastIdentityFailureAt = 0
	st.LastIdentityFailureKind = ""
	st.LastManualResetPromptAt = 0
	st.QuotaSpent = false
	if err := c.profileStore.Save(ctx, p); err != nil {
		return err
	}
	// 非敏感诊断：只报 cookie/token 是否捕获与 store-region
	// 值（区域码非凭据），绝不打印 ttreq/device_token 本身。
	// 供盒验/真机 logcat 确认注册响应捕获完整性。
	if c.logger != nil {
		c.logger.Printf("anonymous registration ok host=%s ticket_present=%v token_present=%v klink_present=%v store_region=%q",
			c.registerOrigin, p.TTReq != "", p.DeviceToken != "", p.KlinkEgdi != "", p.StoreRegion)
	}
	// 注册后拉取 log_settings（官方激活时序）：best-effort，
	// 节流/失败只记退避不影响注册结果。
	c.fetchLogSettingsLocked(ctx, p)
	c.maybeAppAlertCheckLocked(ctx, p, true)
	c.maybeAppLogLocked(ctx, p, "launch", true)
	c.identityLoadedKey = ""
	c.hydrateIdentityStateLocked(p)
	return nil
}

// fetchLogSettingsLocked 注册后 POST /service/2/log_settings/
// 拉取日志配置（官方 AppLog 激活类调用）。节流处理：成功记
// LogSettingsAt，6 小时内不重复拉；429/节流响应或传输失败
// 记 LogSettingsRetryAt 退避 1 小时，绝不阻断注册/播放。
func (c *Client) fetchLogSettingsLocked(ctx context.Context, p *DeviceProfile) {
	now := c.clock()
	st := p.State
	if st.LogSettingsAt > 0 && now.UnixMilli()-st.LogSettingsAt < int64(6*time.Hour/time.Millisecond) {
		return
	}
	if st.LogSettingsRetryAt > now.UnixMilli() {
		return
	}
	// 官方形状 POST ss_app_log 信封（ttEncrypt+gzip），
	// query 带身份参；节流响应/失败退避 1 小时。
	body := c.applogEnvelope(p, nil)
	raw, _, err := c.doOnce(ctx, "POST", c.registerOrigin+protocol.PathLogSettings+"?tt_data=a&"+c.applogQuery(p), c.applogHeaders(p, body), body, 0)
	if err != nil || len(raw) == 0 {
		st.LogSettingsRetryAt = now.Add(time.Hour).UnixMilli()
		_ = c.profileStore.Save(ctx, p)
		if c.logger != nil {
			c.logger.Printf("log_settings fetch throttled/failed, retry after 1h")
		}
		return
	}
	st.LogSettingsAt = now.UnixMilli()
	st.LogSettingsRetryAt = 0
	_ = c.profileStore.Save(ctx, p)
}

// performRegistration 发一次 TV 形状注册请求并解析结果，不落盘、
// 不记预算：主身份注册（registerIdentityLocked，带预算/退避/持久化）
// 线上形状。成功只返回服务端分配的 id/token 与 cookie，由调用方
// 决定是否持久化。注册请求只发一次，不走通用重试。
func (c *Client) performRegistration(ctx context.Context, p *DeviceProfile, now time.Time, oaidReqID string) (*protocol.RegisterResult, map[string]string, error) {
	dev := c.device
	p.Device = &dev
	apkFirstInstall := int64(0)
	oaidQueryTimes := 0
	if p.State != nil {
		apkFirstInstall = p.State.ApkFirstInstallTime
		oaidQueryTimes = p.State.OAIDQueryTimes
	}
	body, err := protocol.BuildTVRegisterBody(protocol.RegisterIdentity{
		CDID: p.CDID, OpenUDID: p.OpenUDID, ClientUDID: p.ClientUDID, OAID: p.OAID,
		OAIDReqID: oaidReqID, OAIDQueryTimes: oaidQueryTimes, ReqID: p.ReqID,
		ApkFirstInstallTime: apkFirstInstall,
		Device:              dev,
	}, now)
	if err != nil {
		return nil, nil, err
	}
	if len(body) < 6 || body[0] != 0x74 || body[1] != 0x63 {
		return nil, nil, ErrSignerUnavailable
	}
	// 默认 origin 即老栈 applog 官方主机 log.snssdk.com
	// （defaultRegisterOrigin，725 反编译）；调用方显式配置
	// RegisterOrigin（测试/自部署）时原样使用。query 只带
	// tt_data=a：cronet/ttnet/use_store_region_cookie 是 TV
	// 形状的 TTNet 附加参（且版本串为 2026 代际，与 74332
	// 头自相矛盾），不在 applog dex 内，老栈形状不带。
	registerOrigin := c.registerOrigin
	query := "tt_data=a"
	headers := map[string]string{
		"User-Agent":                protocol.UserAgentFor(dev, protocol.TabVersionCode),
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
	// applog 头出示上次注册下发的 klink_egdi（续期/重注册时
	// 服务端据此认同一台设备；首次注册无值不带）。
	if p.KlinkEgdi != "" {
		headers["klink_egdi"] = p.KlinkEgdi
	}
	raw, cookies, err := c.doOnce(ctx, "POST", registerOrigin+protocol.PathRegister+"?"+query, headers, body, 0)
	if err != nil {
		return nil, nil, err
	}
	registered, err := protocol.ParseRegister(raw)
	if err != nil {
		return nil, nil, err
	}
	return &registered, cookies, nil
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
// video_detail 详情/选集与播放共用同一身份，用
// withNoncriticalIdentityGuard：详情成败不累计主身份异常。

func withNoncriticalIdentityGuard[T any](ctx context.Context, c *Client, call func(context.Context) (T, error)) (T, error) {
	return withIdentityPolicy(ctx, c, identityPolicyNoncritical, call)
}

func withIdentityPolicy[T any](ctx context.Context, c *Client, policy identityPolicy, call func(context.Context) (T, error)) (T, error) {
	if ctx.Value(identityGuardKey{}) != nil || ctx.Value(noAutoResetKey{}) != nil {
		return call(ctx)
	}
	ctx = context.WithValue(ctx, identityGuardKey{}, true)
	ctx = c.withIdentityGeneration(ctx)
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
		errors.Is(err, ErrManualResetRecommended) || errors.Is(err, ErrRegistrationBackoff) ||
		errors.Is(err, ErrContentLocked) {
		// ErrContentLocked 是内容键绑定失效（自愈后仍 Invalid），
		// 不是设备被拒证据：不累计身份异常、不提示重置、不轮换。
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
	if !c.identityGenCurrent(ctx) {
		return // 旧身份的成功不清新身份的异常连击
	}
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
	if !c.identityGenCurrent(ctx) {
		return false // 旧身份的失败不累计到新身份
	}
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
// 是否应提示手动重置。它不包含 device_id 等身份标识；
// TTReqPresent/DeviceTokenPresent 只报注册响应捕获是否完整
// （布尔，不含值），StoreRegion 是区域码非凭据。
type IdentityHealth struct {
	Registration           string `json:"registration"`
	RegisteredAt           int64  `json:"registeredAt"`
	FailureStreak          int    `json:"failureStreak"`
	LastFailureKind        string `json:"lastFailureKind,omitempty"`
	ManualResetRecommended bool   `json:"manualResetRecommended"`
	TTReqPresent           bool   `json:"ttreqPresent"`
	DeviceTokenPresent     bool   `json:"deviceTokenPresent"`
	StoreRegion            string `json:"storeRegion,omitempty"`
	// AutoRotatedAt 是最近一次自动轮换的时刻（Unix 毫秒，0 =
	// 从未自动轮换），AutoRotations 是进程内累计自动轮换次数；
	// 界面据此提示「本地身份已自动轮换」。
	AutoRotatedAt     int64 `json:"autoRotatedAt,omitempty"`
	AutoRotations     int   `json:"autoRotations,omitempty"`
	AutoRotateEnabled bool  `json:"autoRotateEnabled"`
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
		TTReqPresent:           p.TTReq != "",
		DeviceTokenPresent:     p.DeviceToken != "",
		StoreRegion:            p.StoreRegion,
		AutoRotatedAt:          c.lastAutoRotationAtMs.Load(),
		AutoRotations:          c.autoRotationCount(),
		AutoRotateEnabled:      c.autoRotate.Load(),
	}, nil
}
