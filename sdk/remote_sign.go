package sdk

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// 播放取址的计算方式（签名来源）。本地计算是默认与根基；两种远程计算
// 是公开客户端内置的第三方签名服务，本包按其公开协议接入：
// unidbg 服务只算签名、身份仍是本机身份——接入形态与上游 openhongguo
// v0.4.0 的 SignerURL 机制一致：本地链照常构造播放请求，发出前由传输
// 层把签名头整体换成服务算出的签名（见 resign_transport.go）；
// frida 服务自带一台真机身份，身份与签名都由服务提供，走 video_tab
// 单集取址（见 resolvePlaybackViaFrida）。
const (
	SigningModeLocal  = 0
	SigningModeUnidbg = 1
	SigningModeFrida  = 2
)

// 内置远程入口统一走主服务 HTTPS 转发（2026-12-20 实测：旧
// taihe 直连端口 8028/8056 已空回复下线；新入口 unidbg/ready 与
// frida/info 均 200）。转发路径与旧直连一致：unidbg 追加
// /feature-hash，frida 追加 /info、/sign，请求/响应格式不变。
const (
	unidbgSignerEndpoint = "https://hg.678120.cn:8888/api/v1/signers/unidbg"
	fridaSignerEndpoint  = "https://hg.678120.cn:8888/api/v1/signers/frida"
)

// signatureHeaderNames 是签名服务必须返回的六个签名头（小写名）。
var signatureHeaderNames = []string{
	"x-gorgon", "x-khronos", "x-argus", "x-ladon", "x-medusa", "x-helios",
}

// SetSigningMode 切换播放取址的计算方式："local"（默认）/ "unidbg" /
// "frida"；未知取值按本地计算处理。只影响播放取址（单集与批量），
// 目录、搜索、评论等读取不变。重复下发同一选择时直接返回——设置流
// 每次发状态都会调用本方法，无变化时不得重置策略层的自动切换状态。
func (c *Client) SetSigningMode(mode string) {
	var next int32 = SigningModeLocal
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "unidbg":
		next = SigningModeUnidbg
	case "frida":
		next = SigningModeFrida
	}
	if c.signMode.Load() == next {
		return
	}
	c.signMode.Store(next)
	c.effSignMode.Store(next)
	c.localFailCount.Store(0)
	if next == SigningModeLocal {
		// 用户刚改选本地：旧判定作废，后台顺序复核出新判定——播放
		// 时直接按判定走，不在播放路径上现测。冷启动同步同值时
		// 已在上方早退，不会触发探测。
		c.clearLocalVerdict()
		c.confirmLocalOrFlipAsyncForce()
	}
}

func (c *Client) signingMode() int32 { return c.signMode.Load() }

// signingModeName 是诊断日志里的计算方式短名。
func signingModeName(mode int32) string {
	switch mode {
	case SigningModeUnidbg:
		return "unidbg"
	case SigningModeFrida:
		return "frida"
	}
	return "local"
}

// UserConfirmSigningMode 是设置弹层「确认」的专用入口：用户亲手确认
// 的计算方式立即成为生效方式。与 SetSigningMode 的区别是不做同值
// 早退——用户重选当前已选方式是明确的操作意图：如本地已被自动切到
// unidbg 生效时，用户在弹层再次确认本地，必须让本地重新生效并作废
// 旧判定（同值早退会把这个动作吞成空操作，正是 2026-11-29「选本地
// 选不回去」的成因之一）。同时推进 userActionEpoch：在本确认之前启
// 动、尚未写回的后台复核结论一律作废，不许它们在本确认之后把生效
// 方式再摁回去；确认之后另起的复核按新纪元排队，仍可给出新判定。
func (c *Client) UserConfirmSigningMode(mode string) {
	var next int32 = SigningModeLocal
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "unidbg":
		next = SigningModeUnidbg
	case "frida":
		next = SigningModeFrida
	}
	c.userActionEpoch.Add(1)
	c.signMode.Store(next)
	c.effSignMode.Store(next)
	c.localFailCount.Store(0)
	if next == SigningModeLocal {
		c.clearLocalVerdict()
		c.confirmLocalOrFlipAsyncForce()
	}
}

func (c *Client) effectiveSigningMode() int32 { return c.effSignMode.Load() }

// EffectiveSigningMode 返回算法策略层当前实际生效的计算方式
// （"local" / "unidbg" / "frida"）。它可能与用户在设置里选的不同：
// 本地连续取址失败会自动切到 unidbg，本地恢复后会自动切回。
func (c *Client) EffectiveSigningMode() string {
	switch c.effectiveSigningMode() {
	case SigningModeUnidbg:
		return "unidbg"
	case SigningModeFrida:
		return "frida"
	}
	return "local"
}

// SetSigningModeAuto 是设置同步专用入口：App 把策略层自动切换的结果
// 回写为持久化设置后，用本方法把实际生效方式镜像回 SDK（如重启后
// 恢复）。与 SetSigningMode 的区别是它不改动用户选择锚点、不清零
// 失败计数——锚点仍是用户显式选的方式，本地恢复探测因此继续工作。
// 锚点不是本地方式时（用户已手动改选）直接忽略。
func (c *Client) SetSigningModeAuto(mode string) {
	if c.signingMode() != SigningModeLocal {
		return
	}
	var next int32 = SigningModeLocal
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "unidbg":
		next = SigningModeUnidbg
	case "frida":
		next = SigningModeFrida
	}
	if next == SigningModeFrida {
		return // 自动切换只在本地与 unidbg 之间发生
	}
	c.effSignMode.Store(next)
}

// 本地可用性判定缓存（2026-11-25 播放时检测重设计，取代旧的播放
// 路径内联复核）：判定只由后台流程与真实取址结果维护——后台顺序
// 复核（confirmLocalOrFlipAsync，含试用期同身份复探）、远程期间
// 的恢复探测、设置弹层的链路级检测、以及播放本身的成败。判定
// 与通道健康随统一身份持久化，冷启动直接复用，不做启动探测。
// 播放路径只读判定：判定「不可用」且未过期 → 本次直接走 unidbg，
// 本地零等待；判定「可用」→ 本地全链；判定未知 → 本地限时一试，
// 失败先隔几秒重试本地一次、仍失败才 unidbg 兜底并触发后台复
// 核，绝不在播放路径上等复核。
// 用户规则（2026-11-23）「先探测完本地多个通道、都不可用再换远程」
// 不变，只是复核搬到后台：只有完整复核（或链路级检测）能下「确认
// 不可用」判定（有效期 180 秒）；播放单次失败只记 45 秒的临时判
// 定，等后台复核覆盖。
const (
	localVerdictUnknown = 0
	localVerdictAlive   = 1
	localVerdictDown    = 2
)

const (
	localVerdictTTL         = 180 * time.Second
	localProvisionalDownTTL = 45 * time.Second
	localPlayAttemptTimeout = 20 * time.Second
)

// localRetryDelay 是本地取址失败后重试本地前的等待：抖动与短限
// 发窗口大多几秒内过去，隔一拍再试比立刻换远程（同身份）更省
// 请求。变量而非常量供测试缩短。
var localRetryDelay = 3 * time.Second

// localVerdictFresh 返回当前判定与它是否仍在有效期内。
func (c *Client) localVerdictFresh() (int32, bool) {
	v := c.localVerdict.Load()
	if v == localVerdictUnknown {
		return v, false
	}
	at := c.localVerdictAtMs.Load()
	ttl := c.localVerdictTTLMs.Load()
	if at == 0 || ttl == 0 {
		return v, false
	}
	return v, c.clock().UnixMilli()-at <= ttl
}

// recordLocalVerdict 记录一次确认判定并同步生效方式：锚点是本地
// 时，可用 → 生效本地，不可用 → 生效 unidbg。锚点不是本地时只记
// 判定，不动生效方式（生效方式跟随用户选择）。
func (c *Client) recordLocalVerdict(alive bool) {
	c.recordLocalVerdictGen(alive, c.identityGeneration())
}

// recordLocalVerdictGen 同 recordLocalVerdict，但结论绑身份代际：
// 探测/取址开始后身份已换时结论作废，不记到新身份上。
func (c *Client) recordLocalVerdictGen(alive bool, gen uint64) {
	if gen != c.identityGeneration() {
		return
	}
	if alive {
		c.localVerdict.Store(localVerdictAlive)
	} else {
		c.localVerdict.Store(localVerdictDown)
		c.localFailCount.Store(0)
	}
	c.localVerdictAtMs.Store(c.clock().UnixMilli())
	c.localVerdictTTLMs.Store(localVerdictTTL.Milliseconds())
	if c.signingMode() == SigningModeLocal {
		if alive {
			c.effSignMode.Store(SigningModeLocal)
		} else {
			c.effSignMode.Store(SigningModeUnidbg)
		}
	}
	c.schedulePersistIdentityState()
}

// clearLocalVerdict 作废本地判定并持久化（用户改选/确认本地时）。
func (c *Client) clearLocalVerdict() {
	c.localVerdict.Store(localVerdictUnknown)
	c.localVerdictAtMs.Store(0)
	c.localVerdictTTLMs.Store(0)
	c.schedulePersistIdentityState()
}

// recordLocalProvisionalDown 记录播放单次失败的临时判定：短有效期
// 内后续播放直接走远程，后台完整复核随后给出确认判定覆盖它。
func (c *Client) recordLocalProvisionalDown() {
	c.recordLocalProvisionalDownGen(c.identityGeneration())
}

func (c *Client) recordLocalProvisionalDownGen(gen uint64) {
	if gen != c.identityGeneration() {
		return
	}
	c.localVerdict.Store(localVerdictDown)
	c.localVerdictAtMs.Store(c.clock().UnixMilli())
	c.localVerdictTTLMs.Store(localProvisionalDownTTL.Milliseconds())
	if c.signingMode() == SigningModeLocal {
		c.effSignMode.Store(SigningModeUnidbg)
	}
	c.schedulePersistIdentityState()
}

type localConfirmKey struct{}

// withLocalConfirm 标记「已在本地复核流程内」：复核内部的顺序
// 探测全灭时不再重复触发后台复核（confirmLocalOrFlipAsync）。
func withLocalConfirm(ctx context.Context) context.Context {
	return context.WithValue(ctx, localConfirmKey{}, true)
}

func inLocalConfirm(ctx context.Context) bool {
	v, _ := ctx.Value(localConfirmKey{}).(bool)
	return v
}

// 试用期参数：新统一身份在平台试用期内整片空返，通道随身份存活时
// 长逐个解封（实测约一分钟）。身份年龄不足 probationTargetAge 时，
// 一轮全灭说明不了本地不可用，必须在同一身份上间隔复探、等它养过
// 试用期再下结论。做成变量以便测试调小。
var (
	probationTargetAge       = 75 * time.Second
	probationReprobeInterval = 10 * time.Second
)

// probeLocalChannels 在单身份上顺序单发完整取址链通道
// （与真实取址链完全同序：AB 配置播放路径置前、注册形状序、
// 健康首选置前），任一拿到模型即本地可用。
// 顺序单发是实测最可靠的确认方式：并发齐射本身会把身份打空。
// 这是后台复核/恢复路径：下「本地不可用」结论前必须整链探完，
// 只探头部会把尾部独活的时段误判为本地全灭、长期切远程。
func (c *Client) probeLocalChannels(ctx context.Context, p *DeviceProfile, episodeID string) bool {
	for _, name := range c.fullProbeChannelOrder(registrationOf(p)) {
		if c.probeOneChannel(ctx, p, name, episodeID) {
			return true
		}
	}
	return false
}

// localChannelsAlive 顺序复核本地是否还有可用通道：同一统一
// 身份上单发完整链通道（头部+尾部）；身份尚在试用期时全灭不可信，
// 间隔复探同一身份到年龄达标。绝不并发齐射，绝不丢弃/重注册
// 身份——全灭只记本地不可用判定并切远程路由，身份原样保留，
// 是否重置由用户决定。探测全程绕过传输层重签，测本地签名本身。
func (c *Client) localChannelsAlive(ctx context.Context, episodeID string) bool {
	budget := 30 * time.Second
	if age := c.playbackIdentityAge(); age >= 0 && age < c.probationWindow {
		if need := c.probationWindow - age + 45*time.Second; need > budget {
			budget = need
		}
	}
	probeCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	probeCtx = withResignBypass(probeCtx)
	probeCtx = withLocalConfirm(probeCtx)
	probeCtx = c.withIdentityGeneration(probeCtx)
	// 探活不换身份（身份复用）：全空只记本地不可用判定，
	// 轮换只由前台取址连续多轮全空触发。
	pb, err := c.playbackIdentity(probeCtx)
	if err != nil {
		return false
	}
	if c.probeLocalChannels(probeCtx, pb, episodeID) {
		return true
	}
	for {
		age := c.playbackIdentityAge()
		if age < 0 || age >= c.probationWindow {
			break
		}
		select {
		case <-probeCtx.Done():
			return false
		case <-time.After(probationReprobeInterval):
		}
		if c.probeLocalChannels(probeCtx, pb, episodeID) {
			return true
		}
	}
	return false
}

// localProbeCooldown 限制后台本地探测频率：判定已持久化，远程
// 期间每集成功都扫一遍本地只会给身份加压；长播进入限发时段后
// 后台整链复核本身就是压力源，冷却拉长到 5 分钟让身份喘息，
// 恢复探测晚几分钟切回本地无实际损失。用户亲手确认本地时
// force 绕过冷却。
const localProbeCooldown = 5 * time.Minute

// launchLocalProbe 是后台本地探测的统一入口（单飞 + 排队重跑）：
// confirm=true 跑顺序复核并记录确认判定；confirm=false 是远程期间
// 的恢复探测，只在探到可用时记录「可用」判定。探测在跑时新到的请
// 求不丢弃——置排队标记，当前探测结束后补跑；非 force 请求受
// localProbeCooldown 限制。
func (c *Client) launchLocalProbe(episodeID string, confirm bool) {
	c.launchLocalProbeForce(episodeID, confirm, false)
}

func (c *Client) launchLocalProbeForce(episodeID string, confirm, force bool) {
	if !force {
		if last := c.lastLocalProbeAtMs.Load(); last > 0 && c.clock().UnixMilli()-last < localProbeCooldown.Milliseconds() {
			return
		}
	}
	if !c.localProbeRunning.CompareAndSwap(false, true) {
		// 已有探测在跑：按种类排队，当前探测结束后补跑——确认与
		// 恢复口径不同（探针集不同、恢复带真实剧集），不可顶替。
		if confirm {
			c.localProbeAgainConfirm.Store(true)
		} else {
			c.localProbeAgainEpisode.Store(episodeID)
			c.localProbeAgain.Store(true)
		}
		return
	}
	go func() {
		defer func() {
			c.localProbeRunning.Store(false)
			if c.localProbeAgainConfirm.Load() {
				c.launchLocalProbeForce(probeEpisodeID, true, true)
			} else if c.localProbeAgain.Load() {
				ep, _ := c.localProbeAgainEpisode.Load().(string)
				c.launchLocalProbeForce(ep, false, true)
			}
		}()
		jobConfirm, jobEpisode := confirm, episodeID
		for {
			jobEpoch := c.userActionEpoch.Load()
			jobGen := c.identityGeneration()
			c.lastLocalProbeAtMs.Store(c.clock().UnixMilli())
			c.schedulePersistIdentityState()
			if c.signingMode() == SigningModeLocal {
				if jobConfirm {
					ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
					ctx = withResignBypass(ctx)
					alive := c.localChannelsAlive(ctx, probeEpisodeID)
					cancel()
					// 用户在复核途中亲手确认过计算方式：本轮测的是
					// 确认之前的旧世界，结论作废，不许覆盖用户确认
					// 后的生效方式；新纪元的复核已由确认入口排队，
					// 会在下面的排队补跑里按新纪元给出新判定。
					if c.userActionEpoch.Load() == jobEpoch {
						c.recordLocalVerdictGen(alive, jobGen)
					}
				} else {
					ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
					// 探活测的是本地签名：绕过传输层重签，否则远程
					// 签名会把探活请求也签成远程的，本地没恢复也会
					// 误判为已恢复。
					ctx = withResignBypass(ctx)
					if c.localChannelsAlive(ctx, jobEpisode) &&
						c.userActionEpoch.Load() == jobEpoch && jobGen == c.identityGeneration() {
						c.recordLocalVerdictGen(true, jobGen)
						c.localFailCount.Store(0)
					}
					cancel()
				}
			}
			// 排队请求补跑：恢复优先（能直接记可用判定），其次确认。
			if c.localProbeAgain.Load() {
				c.localProbeAgain.Store(false)
				jobConfirm = false
				jobEpisode, _ = c.localProbeAgainEpisode.Load().(string)
				continue
			}
			if c.localProbeAgainConfirm.Load() {
				c.localProbeAgainConfirm.Store(false)
				jobConfirm = true
				continue
			}
			return
		}
	}()
}

// confirmLocalOrFlipAsync 后台顺序复核本地通道并记录确认判定
// （recordLocalVerdict，有效期 180 秒，生效方式随之同步）：播放
// 本地失败时触发，受探测冷却限制。复核只在同一身份上顺序单发
// 完整链通道（含试用期同身份复探），不齐射、不换身份。
func (c *Client) confirmLocalOrFlipAsync() {
	c.launchLocalProbe(probeEpisodeID, true)
}

// confirmLocalOrFlipAsyncForce 是用户亲手改选/确认本地时的复核：
// 绕过探测冷却，立即顺序复核。
func (c *Client) confirmLocalOrFlipAsyncForce() {
	c.launchLocalProbeForce(probeEpisodeID, true, true)
}

// noteResolveSuccess 处理一次取址成功后的策略动作：本地成功记
// 「可用」判定并清零失败计数；远程成功则后台探测本地是否已恢复，
// 恢复则切回本地（下一次取址生效）。
func (c *Client) noteResolveSuccess(mode int32, episodeID string) {
	c.noteResolveSuccessGen(mode, episodeID, c.identityGeneration())
}

// noteResolveSuccessGen 同 noteResolveSuccess，结论绑身份代际：
// 取址途中身份已换时，旧身份的成功不记新身份的可用判定，
// 也不为新身份触发恢复探测。
func (c *Client) noteResolveSuccessGen(mode int32, episodeID string, gen uint64) {
	if gen != c.identityGeneration() {
		return
	}
	if mode == SigningModeLocal {
		c.localFailCount.Store(0)
		c.recordLocalVerdictGen(true, gen)
		return
	}
	// 只有生效方式真的在远程（已翻转）才需要恢复探测；单次抖动
	// 远程静默顶上、生效仍是本地时探活纯属给身份加压。
	if c.effectiveSigningMode() != SigningModeLocal {
		c.probeLocalAsync(episodeID)
	}
}

// probeLocalAsync 远程生效期间后台复探本地是否恢复：同一统一
// 身份上顺序单发完整链通道，任一恢复即切回本地。只探
// 不取，结果不用于本次播放；单飞运行并受探测冷却限制；失败
// 不影响正在使用的身份，更不会换身份。
func (c *Client) probeLocalAsync(episodeID string) {
	c.launchLocalProbe(episodeID, false)
}

// resolvePlaybackViaRemote 按用户所选计算方式走远程签名取址；本地方式或
// 远程未取到模型时返回 (nil, nil)，错误只在远程链路本身失败时返回，
// 供 ResolvePlayback 在本地链也失败时把远程失败原因报给用户。
func (c *Client) resolvePlaybackViaRemote(ctx context.Context, episodeID string) (*model.Playback, error) {
	return c.resolvePlaybackViaRemoteMode(ctx, episodeID, c.signingMode())
}

// resolvePlaybackViaRemoteMode 按给定计算方式走远程签名取址（策略层
// 自动切换时用它按实际生效方式取址）。只有 frida 在这一层分流；
// unidbg 由传输层重签本链请求（resign_transport.go），不经这里。
func (c *Client) resolvePlaybackViaRemoteMode(ctx context.Context, episodeID string, mode int32) (*model.Playback, error) {
	if mode == SigningModeFrida {
		return c.resolvePlaybackViaFrida(ctx, episodeID)
	}
	return nil, nil
}

// parseTabPlayback 解析 video_tab 单集响应（与本地 tab 通道同一信封）。
func parseTabPlayback(raw []byte, episodeID string) (*model.Playback, error) {
	playback, err := protocol.ParsePlayback(raw, episodeID)
	if err != nil {
		return nil, err
	}
	if playback.Protected {
		return playback, ErrDRMProtected
	}
	return playback, nil
}

// fridaServiceProfile 是 frida 服务自带的设备档案（GET /info）。
type fridaServiceProfile struct {
	params              map[string]string
	userAgent           string
	supportsBodySigning bool
}

// fridaIdentityKeys 是服务方客户端从 /info 档案里采纳的身份字段全集，
// 与其 IDENTITY_KEYS 一致：档案里的其他字段不进查询串。
var fridaIdentityKeys = []string{
	"device_id", "iid", "cdid", "klink_egdi", "openudid", "ac", "channel", "aid", "app_name",
	"version_code", "version_name", "manifest_version_code", "update_version_code",
	"pv_player", "device_platform", "os", "os_api", "os_version", "ssmix",
	"device_type", "device_brand", "language", "resolution", "dpi", "host_abi",
	"dragon_device_type", "user_is_login", "compliance_status",
	"need_personal_recommend", "player_so_load", "is_android_pad_screen",
}

// fridaProfileCached 拉取并缓存 frida 服务的设备档案（60 秒）。
func (c *Client) fridaProfileCached(ctx context.Context) (*fridaServiceProfile, error) {
	c.fridaMu.Lock()
	defer c.fridaMu.Unlock()
	if c.fridaProfile != nil && time.Since(c.fridaAt) < 60*time.Second {
		return c.fridaProfile, nil
	}
	root, err := c.signerServiceJSON(ctx, "GET", fridaSignerEndpoint+"/info", nil, "远程计算-frida")
	if err != nil {
		return nil, err
	}
	dp, ok := root["deviceProfile"].(map[string]any)
	if !ok {
		return nil, errors.New("远程计算-frida 未提供设备资料")
	}
	paramsObj, ok := dp["params"].(map[string]any)
	if !ok {
		return nil, errors.New("远程计算-frida 的设备资料不完整")
	}
	params := make(map[string]string, len(paramsObj))
	for k, v := range paramsObj {
		if s, ok := v.(string); ok && s != "" {
			params[k] = s
		}
	}
	ua, _ := dp["user_agent"].(string)
	if ua == "" {
		ua, _ = dp["userAgent"].(string)
	}
	if params["device_id"] == "" || params["iid"] == "" || params["cdid"] == "" || ua == "" {
		return nil, errors.New("远程计算-frida 中的设备尚未就绪")
	}
	prof := &fridaServiceProfile{params: params, userAgent: ua}
	prof.supportsBodySigning, _ = root["supportsBodySigning"].(bool)
	c.fridaProfile = prof
	c.fridaAt = time.Now()
	return prof, nil
}

// fridaTabHosts 是 frida 取址的主机顺序，与服务方客户端一致：B 主机
// 优先，其次 reading.snssdk.com。A 主机（apiOrigin）对 video_tab 单集
// 固定回 ILLEGAL_ACCESS(110)——2026-11-23 在沙箱、盒子与用户手机
// （frida 真签名）三处一致——旧实现只打 A 主机是 frida 一直报错的根源。
func (c *Client) fridaTabHosts() []string {
	first := c.multiOrigin()
	hosts := []string{first}
	if first != "https://reading.snssdk.com" {
		hosts = append(hosts, "https://reading.snssdk.com")
	}
	return hosts
}

// resolvePlaybackViaFrida：身份与签名都来自 frida 服务。取址顺序与
// 服务方客户端一致：video_tab 单集（双主机轮换）优先，再退 video_tab
// 多集；2026-11-24 起两条 video_tab GET 路由被服务端关死（真机签名
// 也回空体），服务方客户端改走服务签名的 POST /novel/player/
// video_model/v1/ 兜底（b482761），本实现同样在 GET 全灭后补这一发
// （需服务支持 body 签名）。查询串的合并规则同样对齐：业务参数在
// 前，服务档案的身份字段覆盖同名键（档案之外的字段不进查询串），
// 最后追加 ts 与 _rticket；签好的六头与服务档案的 UA 一起发出。
// 单个主机的空响应或错误码只跳过该主机，签名服务本身的错误立即上抛。
func (c *Client) resolvePlaybackViaFrida(ctx context.Context, episodeID string) (*model.Playback, error) {
	prof, err := c.fridaProfileCached(ctx)
	if err != nil {
		return nil, err
	}
	single := [][2]string{
		{"video_id", episodeID},
		{"device_level", "1"},
		{"source", "0"},
		{"need_all_video_definition", "true"},
	}
	var lastErr error
	for _, origin := range c.fridaTabHosts() {
		raw, signFailed, err := c.fridaTabGET(ctx, prof, origin+protocol.PathVideoTabModel, single)
		if signFailed {
			// 签名服务错误与主机无关，直接上抛。
			return nil, err
		}
		if err != nil {
			lastErr = err
			continue
		}
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		playback, perr := parseTabPlayback(raw, episodeID)
		if playback != nil && playback.HasPlayableStream() {
			return playback, perr
		}
		if playback != nil {
			// 全 ByteVC2 模型丢弃前捕获 fallback_api：远程锚点
			// 的编码梯队靠它进（见 media.go 远程锚点救援）。
			captureBvc2Model(ctx, playback)
			perr = ErrNoPlayableStream
		}
		lastErr = perr
	}
	multi := [][2]string{
		{"video_id", episodeID},
		{"video_id_type", "0"},
		{"device_level", "1"},
		{"need_all_video_definition", "1"},
		{"need_mp4_align", "0"},
		{"use_os_player", "0"},
		{"video_platform", "1024"},
		{"source", "0"},
		{"from_video_id", ""},
	}
	for _, origin := range c.fridaTabHosts() {
		raw, signFailed, err := c.fridaTabGET(ctx, prof, origin+protocol.PathVideoTabMulti, multi)
		if signFailed {
			return nil, err
		}
		if err != nil {
			lastErr = err
			continue
		}
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		playback, perr := finishMultiPlayback(raw, episodeID)
		if playback != nil && playback.HasPlayableStream() {
			return playback, perr
		}
		if playback != nil {
			// 全 ByteVC2 模型丢弃前捕获 fallback_api：远程锚点
			// 的编码梯队靠它进（见 media.go 远程锚点救援）。
			captureBvc2Model(ctx, playback)
			perr = ErrNoPlayableStream
		}
		lastErr = perr
	}
	// video_tab 两条 GET 全灭后的兜底：服务签名的 POST 播放路由
	// （/novel/player/video_model/v1/）。带 body 的请求只有服务声明
	// 支持 body 签名时才能签；不支持就维持原来的全灭结论。
	if prof.supportsBodySigning {
		for _, origin := range c.fridaTabHosts() {
			raw, signFailed, err := c.fridaPlayerPOST(ctx, prof, origin, episodeID)
			if signFailed {
				return nil, err
			}
			if err != nil {
				lastErr = err
				continue
			}
			if len(bytes.TrimSpace(raw)) == 0 {
				continue
			}
			playback, perr := parseTabPlayback(raw, episodeID)
			if playback != nil && playback.HasPlayableStream() {
				return playback, perr
			}
			if playback != nil {
				captureBvc2Model(ctx, playback)
				perr = ErrNoPlayableStream
			}
			lastErr = perr
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, ErrAnonymousLimited
}

// fridaPlayerPOST 组装并发出一次 frida 签名的 POST 播放请求
// （/novel/player/video_model/v1/，带 body 签名）。查询串只带服务
// 档案的身份字段（业务数据在 body 里），合并口径与 fridaTabGET
// 一致；body 先用本地播放通道同形的 PlaybackBody（biz_param 三
// 字段），空响应时再换官方 GetVideoBizParam 的完整 12 字段形状
// 重试一次（服务方客户端 2026-11-24 对齐的保险形状）。
func (c *Client) fridaPlayerPOST(ctx context.Context, prof *fridaServiceProfile, origin, episodeID string) (raw []byte, signFailed bool, err error) {
	bodies := make([][]byte, 0, 2)
	if b, berr := protocol.PlaybackBody(episodeID); berr == nil {
		bodies = append(bodies, b)
	}
	if b, berr := fridaFullBizBody(episodeID); berr == nil {
		bodies = append(bodies, b)
	}
	for i, body := range bodies {
		raw, signFailed, err = c.fridaPlayerPOSTOnce(ctx, prof, origin, episodeID, body)
		if signFailed || err != nil {
			return raw, signFailed, err
		}
		if len(bytes.TrimSpace(raw)) > 0 || i == len(bodies)-1 {
			return raw, false, nil
		}
	}
	return nil, false, nil
}

func (c *Client) fridaPlayerPOSTOnce(ctx context.Context, prof *fridaServiceProfile, origin, episodeID string, body []byte) (raw []byte, signFailed bool, err error) {
	ticket := c.clock().UnixMilli()
	pairs := make([][2]string, 0, len(fridaIdentityKeys)+2)
	for _, k := range fridaIdentityKeys {
		if v, ok := prof.params[k]; ok {
			pairs = append(pairs, [2]string{k, v})
		}
	}
	pairs = append(pairs,
		[2]string{"ts", strconv.FormatInt(ticket/1000, 10)},
		[2]string{"_rticket", strconv.FormatInt(ticket, 10)})
	fullURL := origin + protocol.PathPlayback + "?" + encodeRemoteQuery(pairs)
	sigs, err := c.fridaSignBody(ctx, fullURL, body)
	if err != nil {
		return nil, true, err
	}
	headers := map[string]string{
		"Accept":                    "application/json; charset=utf-8,application/x-protobuf",
		"Content-Type":              "application/json; charset=utf-8",
		"User-Agent":                prof.userAgent,
		"x-xs-from-web":             "0",
		"x-ss-req-ticket":           strconv.FormatInt(ticket, 10),
		"x-tt-request-tag":          "t=0;n=0",
		"sdk-version":               "2",
		"passport-sdk-version":      "50561",
		"x-vc-bdturing-sdk-version": "3.7.2.cn",
	}
	for k, v := range sigs {
		headers[k] = v
	}
	raw, _, err = c.doRaw(ctx, "POST", fullURL, headers, body)
	if err != nil {
		return nil, false, err
	}
	return raw, false, nil
}

// fridaFullBizBody 是官方 GetVideoBizParam 的完整形状（服务方客户端
// 2026-11-24 从反编译对齐）：POST 播放路由的 biz_param 共 12 字段，
// video_platform 取 3（GET 路由取 1024），明文 JSON 不压缩。
func fridaFullBizBody(episodeID string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"video_id": episodeID,
		"biz_param": map[string]any{
			"detail_page_version":       0,
			"device_level":              1,
			"disable_digg_stat":         false,
			"disable_video_relate_book": false,
			"from_video_id":             "",
			"need_all_video_definition": true,
			"need_mp4_align":            false,
			"use_os_player":             false,
			"use_server_dns":            false,
			"video_id_type":             0,
			"video_platform":            3,
			"source":                    0,
		},
	})
}

// fridaTabGET 组装并发出一次 frida 签名的 video_tab GET。signFailed
// 为真表示签名服务本身出错（与主机无关，调用方应立即上抛）；其余
// err 是该主机的传输失败，调用方换下一主机继续。
func (c *Client) fridaTabGET(ctx context.Context, prof *fridaServiceProfile, fullBase string, business [][2]string) (raw []byte, signFailed bool, err error) {
	ticket := c.clock().UnixMilli()
	pairs := make([][2]string, 0, len(business)+len(fridaIdentityKeys)+2)
	pairs = append(pairs, business...)
	for _, k := range fridaIdentityKeys {
		v, ok := prof.params[k]
		if !ok {
			continue
		}
		replaced := false
		for i := range pairs {
			if pairs[i][0] == k {
				pairs[i][1] = v
				replaced = true
				break
			}
		}
		if !replaced {
			pairs = append(pairs, [2]string{k, v})
		}
	}
	pairs = append(pairs,
		[2]string{"ts", strconv.FormatInt(ticket/1000, 10)},
		[2]string{"_rticket", strconv.FormatInt(ticket, 10)})
	fullURL := fullBase + "?" + encodeRemoteQuery(pairs)
	sigs, err := c.fridaSign(ctx, fullURL)
	if err != nil {
		return nil, true, err
	}
	headers := map[string]string{
		"Accept":                    "application/json; charset=utf-8,application/x-protobuf",
		"User-Agent":                prof.userAgent,
		"x-xs-from-web":             "0",
		"x-ss-req-ticket":           strconv.FormatInt(ticket, 10),
		"x-tt-request-tag":          "t=0;n=0",
		"sdk-version":               "2",
		"passport-sdk-version":      "50561",
		"x-vc-bdturing-sdk-version": "3.7.2.cn",
	}
	for k, v := range sigs {
		headers[k] = v
	}
	raw, _, err = c.doRaw(ctx, "GET", fullURL, headers, nil)
	if err != nil {
		return nil, false, err
	}
	return raw, false, nil
}

// fridaSign 调用 frida 服务的 POST /sign：请求 {"url": 完整待签 URL}，
// 六个签名头平铺在响应顶层返回。
func (c *Client) fridaSign(ctx context.Context, fullURL string) (map[string]string, error) {
	payload, _ := json.Marshal(map[string]string{"url": fullURL})
	root, err := c.signerServiceJSON(ctx, "POST", fridaSignerEndpoint+"/sign", payload, "远程计算-frida")
	if err != nil {
		return nil, err
	}
	return extractSignatureHeaders(root, "远程计算-frida")
}

// fridaSignBody 是 fridaSign 的带 body 版：请求多带
// {"body_base64": 请求体的 base64}，供 POST 播放路由签名（服务需在
// /info 里声明 supportsBodySigning，调用方已把关）。
func (c *Client) fridaSignBody(ctx context.Context, fullURL string, body []byte) (map[string]string, error) {
	payload, _ := json.Marshal(map[string]string{
		"url":         fullURL,
		"body_base64": base64.StdEncoding.EncodeToString(body),
	})
	root, err := c.signerServiceJSON(ctx, "POST", fridaSignerEndpoint+"/sign", payload, "远程计算-frida")
	if err != nil {
		return nil, err
	}
	return extractSignatureHeaders(root, "远程计算-frida")
}

// signerServiceJSON 与签名服务做一次 JSON 往返（45 秒超时，独立于
// 平台请求的重试逻辑）。错误文案带方式名，用户可据此切换计算方式。
func (c *Client) signerServiceJSON(ctx context.Context, method, url string, payload []byte, label string) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	headers := map[string]string{"Accept": "application/json"}
	if payload != nil {
		headers["Content-Type"] = "application/json; charset=utf-8"
	}
	resp, err := c.transport.Do(ctx, &Request{Method: method, URL: url, Headers: headers, Body: payload})
	if err != nil {
		return nil, fmt.Errorf("%s服务未连接", label)
	}
	body, err := decodeBody(resp)
	if err != nil {
		return nil, fmt.Errorf("%s服务返回异常", label)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var m map[string]any
		if json.Unmarshal(body, &m) == nil {
			if e, _ := m["error"].(string); e != "" {
				return nil, fmt.Errorf("%s服务返回错误：%s", label, e)
			}
		}
		return nil, fmt.Errorf("%s服务不可用（HTTP %d）", label, resp.StatusCode)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, fmt.Errorf("%s服务返回空响应", label)
	}
	var root map[string]any
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, fmt.Errorf("%s服务返回格式异常", label)
	}
	return root, nil
}

// extractSignatureHeaders 从服务响应里摘出六个签名头（键名大小写
// 不敏感）；缺任何一个都算失败——半套签名发出去只会换来空响应。
func extractSignatureHeaders(obj map[string]any, label string) (map[string]string, error) {
	out := make(map[string]string, len(signatureHeaderNames))
	for k, v := range obj {
		name := strings.ToLower(k)
		for _, want := range signatureHeaderNames {
			if name == want {
				if s, ok := v.(string); ok && s != "" {
					out[name] = s
				}
			}
		}
	}
	for _, want := range signatureHeaderNames {
		if out[want] == "" {
			return nil, fmt.Errorf("%s未返回完整签名", label)
		}
	}
	return out, nil
}

// encodeRemoteQuery 把参数对编码成查询串，编码口径与本地签名包的
// encodeQuery 一致（同一组不转义字符），保证远程签名的 URL 与本地
// 通道发出的 URL 逐字同形。
func encodeRemoteQuery(pairs [][2]string) string {
	parts := make([]string, len(pairs))
	for i, pair := range pairs {
		parts[i] = encodeRemoteComponent(pair[0]) + "=" + encodeRemoteComponent(pair[1])
	}
	return strings.Join(parts, "&")
}

func encodeRemoteComponent(s string) string {
	const unreserved = "-_.!~*'()"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			strings.ContainsRune(unreserved, rune(c)) {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}
