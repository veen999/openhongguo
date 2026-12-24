package sdk

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/beilunyang/openhongguo/internal/drm"
	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/internal/protocol/sign"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// PlaybackOptions 预留给码流规格或接口的选择。
// 第二阶段按服务端下发的原样解析模型，由调用方挑选流。
type PlaybackOptions struct {
	// ForDownload 表示这次取址是为下载传输拿链接：与播放
	// 同动态序（首选最前、AB 定链首）。
	// videomodelv5 等 overlay 通道对目录身份长期空返且发放
	// 链接 CDN 配额更紧；player 按目录画像呈现、链接等级
	// 与身份一致。有效首选仍最前。
	ForDownload bool `json:"for_download,omitempty"`
	// Speculative 表示投机取址（预加载后续集/详情页预热/
	// 下一季预热）：只跑单遍取址链、失败即返，永不轮换身份、
	// 不重试、不远程兜底、不累计身份异常。预加载失败不该换
	// 掉正在播的身份或烧注册；用户真正切到该集时前台取址
	// （Speculative=false）再走完整编排（连续多轮全空才
	// 被动轮换）。
	Speculative bool `json:"speculative,omitempty"`
	// RefreshModel 绕过 SDK 播放模型缓存（media_batch.go）强制
	// 现场取址，并以新模型替换缓存：流地址已失效/被 CDN 拒绝时
	// 的重取址必须带它，否则会拿回同一份坏地址。普通前台取址
	// 不带：批量预取（current+next）与投机取址写入的未过期模型
	// 直接复用，切集零请求；单集现场取址本身不写缓存，检测/
	// 轮换/手动重置后的取址语义不变。
	RefreshModel bool `json:"refresh_model,omitempty"`
}

// ResolvePlayback 加载一集的播放模型：各清晰度的地址、编码和码率。
//
// 请求就是官方客户端发出的、带签名的 video_model 调用。
// 响应是客户端的 TTVideoEngine 模型。受保护的模型会和 ErrDRMProtected
// 一起返回；把它传给 ContentKey 取得密钥。
// 模型携带的是包装后的密钥材料（Playback.KeyMaterial），从不包含内容密钥本身、
// 分片校验数据或解密后的媒体。
func (c *Client) ResolvePlayback(ctx context.Context, episodeID string, opts PlaybackOptions) (*model.Playback, error) {
	// 模型缓存只收批量预取与投机取址的模型（见 media_batch.go）：
	// 预取窗口（current+next）一次 multi 拿回多集，切到后续集时
	// 这里直接命中、零请求；过期（ExpiresAt 前留余量）即淘汰
	// 现场重取。RefreshModel 强制绕过并替换。
	if !opts.RefreshModel {
		if cached := c.cachedPlaybackModel(episodeID); cached != nil {
			// 密钥推导失败的缓存模型不当命中：入缓存后每次
			// prepare 必败、重试/重置都不解（ep131 形态）。
			// 淘汰后现场整链重取。
			if cached.Protected {
				if _, keyErr := ContentKey(cached); keyErr != nil {
					c.evictPlaybackModel(episodeID)
				} else {
					return cached, playbackModelErr(cached)
				}
			} else {
				return cached, playbackModelErr(cached)
			}
		}
	} else {
		c.evictPlaybackModel(episodeID)
	}
	ctx = c.withIdentityGeneration(ctx)
	ctx, bvc2Capture := withBvc2Capture(ctx)
	// bvc2 分桶记忆直达：本身份近期确认全 ByteVC2 且 dl=4 救援
	// 成功过（官方靠自带软解零翻桶，我们靠记住桶直走 dl=4），
	// 取址第一发就是 PLAYER dl=4，跳过串行空通道与 bvc2 确认
	// （盒实测整链 1.8s → 一发 0.31–0.58s）。失败即清记并落回
	// 正常链，最坏多付一发。检测/隔离链不走（probeProfile）。
	if c.signingMode() == SigningModeLocal && probeProfile(ctx) == nil && !isProbeFast(ctx) {
		if pb, err, tried := c.tryBvc2BucketDL4(ctx, episodeID); tried && pb != nil {
			if opts.Speculative || opts.RefreshModel {
				if c.identityGenCurrent(ctx) {
					c.storePlaybackModel(episodeID, pb)
				}
			}
			c.noteIdentitySuccess(ctx, "playback_empty", "device_rejected")
			return pb, err
		}
	}
	// 近期救援成功路径直达（10 分钟、同身份代际）：主身份
	// 空发放通常连续多集，下载批量/连播逐集重跑整链+救援
	// 既慢又加压。直达失败清记落回完整编排，同请求救援
	// 阶段不再重复该路径。投机/检测不直达。
	prefAltTried, prefFridaTried := false, false
	if !opts.Speculative && probeProfile(ctx) == nil && !isProbeFast(ctx) {
		prefPB, prefErr, prefStage := c.tryRescuePreference(ctx, episodeID, opts)
		prefAltTried = prefStage == "alt-identity"
		prefFridaTried = prefStage == "frida"
		if prefPB != nil {
			if opts.RefreshModel && c.identityGenCurrent(ctx) {
				c.storePlaybackModel(episodeID, prefPB)
			}
			c.noteIdentitySuccess(ctx, "playback_empty", "device_rejected")
			return prefPB, prefErr
		}
	}
	playback, err := c.resolvePlaybackOnce(ctx, episodeID, opts)
	// 救援阶段去重标记：同一路径本请求只打一次。本地锚点
	// 非全 ByteVC2 时主链已含 unidbg 同身份兜底；全 ByteVC2
	// 时主链故意跳过 unidbg（同身份编码桶不变），但 unidbg
	// 链现含 playerdl4 常规通道，救援阶段补试仍有机会。
	// unidbg 锚点主链即 unidbg；frida 锚点主链含 frida+本地。
	altTried := prefAltTried
	unidbgTried := c.signingMode() == SigningModeUnidbg ||
		(c.signingMode() == SigningModeLocal && !errors.Is(err, ErrNoPlayableStream))
	// 全 ByteVC2 快速路径（2026-12-23 深挖实测）：同主身份
	// PLAYER device_level=4 一发翻 bytevc1（0.31–0.58s）→
	// 仍失败用模型 fallback_api 改 codec_type=3 取 bytevc1
	// 明文 → 最后才备用身份救援（5s+，见 playback_alt.go）。
	// 同身份无注册成本，投机预加载同样触发，切集不等待；
	// 备用身份仍只限前台。
	if playback == nil && errors.Is(err, ErrNoPlayableStream) &&
		c.signingMode() == SigningModeLocal {
		if fastPB, fastErr := c.resolveBvc2FastPath(ctx, episodeID, bvc2Capture.fallbackAPI()); fastPB != nil {
			playback, err = fastPB, fastErr
		} else if !opts.Speculative {
			altTried = true
			if altPB, altErr := c.resolveViaPlaybackAlt(ctx, episodeID, opts, err); altPB != nil {
				playback, err = altPB, altErr
			}
		}
		// 短路补跑：首轮链在确认全 ByteVC2 后跳过了剩余通道
		// （延迟优化，假设剩余大概率空发放）。快速路径与备用
		// 身份都失败时，被跳过的通道可能是此刻唯一发放可播流
		// 的（逐通道相位独立，multi 家族曾与 PLAYER 编码不同），
		// 禁用短路补跑一遍完整链作最后兜底——只在全救援失败
		// 时付出整链成本，成功路径零影响。ep131 实报形态：
		// 操作失败重试，沙盒/盒身份 PLAYER bytevc1 正常，手机
		// 身份救援全失败时无任何补试机会。
		if playback == nil && bvc2Capture.wasShortCircuited() && ctx.Err() == nil {
			if c.logger != nil {
				c.logger.Printf("playback bvc2 short-circuit fallback full chain")
			}
			if fullPB, fullErr := c.resolvePlaybackOnce(withBvc2ShortCircuitDisabled(ctx), episodeID, opts); fullPB != nil && fullPB.HasPlayableStream() {
				playback, err = fullPB, fullErr
			}
		}
	}
	// 前台通用救援（ep131/147 手机实报）：旧编排空发放只在
	// 主身份轮换一次 + 同身份 unidbg 重签，手机出口把两台
	// 身份都判空时到此为止；备用身份只救全 ByteVC2、frida
	// 异身份从不自动补。现主链完整失败后按序补试未试过的
	// alt → unidbg → frida（见 playback_rescue.go），播放与
	// 下载（ForDownload 非投机）同口径；投机预加载永不进
	// 救援，用户真正播放/下载时再救。检测隔离链不进救援，
	// 检测结论必须只反映被测方式本身。
	if playback == nil && !opts.Speculative && probeProfile(ctx) == nil &&
		!isProbeFast(ctx) && ctx.Err() == nil && playbackRescueEligible(err) {
		stages := c.playbackRescueStages(ctx, episodeID, opts, err, altTried, unidbgTried, prefFridaTried)
		if len(stages) > 0 {
			if c.logger != nil {
				c.logger.Printf("playback rescue start episode=%s anchor=%s cause=%s stages=%d",
					episodeID, signingModeName(c.signingMode()), playbackErrorKind(err), len(stages))
			}
			playback, err = c.runPlaybackRescueStages(ctx, episodeID, err, stages)
		}
	}
	// 远程锚点全 ByteVC2 的 fallback 梯队：快速路径只挂本地
	// 锚点（dl=4 同身份本地签名），unidbg/frida 锚点整链
	// 拿到全 bvc2 模型后只剩 ErrNoPlayableStream，模型自带
	// 的 fallback_api 从没被打过——ep131/147 远程两算法都
	// 「操作失败」正是这个形态（hongguoTV 无可播档即走
	// fallback 梯队，不分锚点）。本地锚点已在快速路径打过
	// 梯队，不重复。投机/检测不进。
	if playback == nil && errors.Is(err, ErrNoPlayableStream) &&
		c.signingMode() != SigningModeLocal && !opts.Speculative &&
		probeProfile(ctx) == nil && !isProbeFast(ctx) && ctx.Err() == nil &&
		bvc2Capture.fallbackAPI() != "" {
		if c.logger != nil {
			c.logger.Printf("playback remote-anchor bvc2 fallback ladder episode=%s anchor=%s",
				episodeID, signingModeName(c.signingMode()))
		}
		if fbPB, fbErr := c.resolvePlaybackViaFallbackAPI(ctx, episodeID, bvc2Capture.fallbackAPI()); fbPB != nil && fbPB.HasPlayableStream() {
			playback, err = fbPB, fbErr
		}
	}
	if playback != nil && !playback.HasPlayableStream() {
		// 兜底守卫：任何路径漏回的全 bvc2 模型都不当成功返回、
		// 不写模型缓存、不记身份成功。
		playback, err = nil, ErrNoPlayableStream
	}
	if playback != nil {
		if opts.Speculative || opts.RefreshModel {
			// 代际已变（途中换身份）时不写模型缓存：分不清模型
			// 出自新旧哪台身份，保守不缓存，下次实测。
			if c.identityGenCurrent(ctx) {
				c.storePlaybackModel(episodeID, playback)
			}
		}
		c.noteIdentitySuccess(ctx, "playback_empty", "device_rejected")
		return playback, err
	}
	// 整轮播放全空累计身份异常；自动轮换已在本地取址编排内
	// 处理（rotation.go），走到这里仍失败才按阈值提示手动重
	// 置。frida 方式用的是服务方身份，其失败不归咎于本机身
	// 份。投机取址失败不累计：预加载单遍全空不证明身份坏，
	// 更不该触发手动重置提示。
	// 取址最终失败：淘汰该集模型缓存（SDK 层）。失败期间并发
	// 预取可能写入一份同集模型，下次重试若命中它等于没重试；
	// 与 App 层 resultCache 失败失效配对，两层都不留坏模型。
	c.evictPlaybackModel(episodeID)
	if !opts.Speculative && c.signingMode() != SigningModeFrida {
		if kind, definitive, counts := classifyIdentityFailure(err, identityPolicyPlayback); counts {
			if c.noteIdentityFailure(ctx, kind, definitive) {
				return nil, &manualResetRecommendedError{err: err}
			}
		}
	}
	return playback, err
}

func (c *Client) resolvePlaybackOnce(ctx context.Context, episodeID string, opts PlaybackOptions) (*model.Playback, error) {
	startGen := c.identityGeneration()
	// successGen 给出成功结论应绑的代际：本请求内轮换过则成功
	// 出自新身份（当前代际）；未轮换则绑开始代际，途中被并发
	// 重置时结论作废。
	successGen := func(rotated bool) uint64 {
		if rotated {
			return c.identityGeneration()
		}
		return startGen
	}
	// 投机取址（预加载/预热）：单遍取址链、失败即返。永不轮换
	// 身份、不重试、不远程兜底——预加载全空换掉正在播的身份
	// 正是每集轮换的来源之一；切集时前台取址再走完整编排。
	// 本地锚点且判定未确认不可用时单遍本地链（绕过重签、判定
	// 未确认时限时，与前台同口径）；判定确认不可用或远程锚点
	// 时按生效方式单遍。
	if opts.Speculative {
		if c.signingMode() == SigningModeLocal {
			if verdict, fresh := c.localVerdictFresh(); !fresh || verdict != localVerdictDown {
				playCtx := withResignBypass(ctx)
				var cancel context.CancelFunc
				if !fresh || verdict != localVerdictAlive {
					playCtx, cancel = context.WithTimeout(playCtx, localPlayAttemptTimeout)
					defer cancel()
				}
				playback, err, rotated := c.resolveLocalWithRotation(ctx, func() (*model.Playback, error, bool) {
					return c.resolvePlaybackChainOutcome(playCtx, episodeID, SigningModeLocal, opts)
				}, false)
				if playback != nil {
					c.noteResolveSuccessGen(SigningModeLocal, episodeID, successGen(rotated))
				}
				return playback, err
			}
		}
		mode := c.effectiveSigningMode()
		playback, err := c.resolvePlaybackChain(ctx, episodeID, mode, opts)
		if playback != nil && mode == SigningModeLocal {
			c.noteResolveSuccessGen(mode, episodeID, startGen)
		}
		return playback, err
	}
	// 锚点不是本地（用户选了远程）：按生效方式直跑全链，无策略层。
	// 失败隔几秒重试一次（与本地锚点同口径）：发放是逐通道间歇
	// 相位，单遍全空不等于方式不可用（2026-12-15 用户实报远程
	// 锚点播放看不到重试）。身份被确定拒绝不重试——unidbg 与
	// 本地共用同一身份，换签名救不了；frida 异身份拒绝同理不
	// 靠重试解决。
	if c.signingMode() != SigningModeLocal {
		mode := c.effectiveSigningMode()
		playback, err := c.resolvePlaybackChain(ctx, episodeID, mode, opts)
		if playback != nil {
			c.noteResolveSuccessGen(mode, episodeID, startGen)
			return playback, err
		}
		if errors.Is(err, ErrDeviceRejected) || ctx.Err() != nil {
			return playback, err
		}
		if waitErr := sleepContext(ctx, localRetryDelay); waitErr != nil {
			return playback, err
		}
		playback, err = c.resolvePlaybackChain(ctx, episodeID, mode, opts)
		if playback != nil {
			c.noteResolveSuccessGen(mode, episodeID, startGen)
		}
		return playback, err
	}
	// 锚点本地 + 判定「确认不可用」未过期：本地零等待，本次直接走
	// unidbg（生效方式已由 recordLocalVerdict 同步为 unidbg，传输层
	// 据此重签）。unidbg 也失败时判定可能已失真，限时补试本地一遍。
	if verdict, fresh := c.localVerdictFresh(); fresh && verdict == localVerdictDown {
		playback, err := c.resolvePlaybackChain(ctx, episodeID, SigningModeUnidbg, opts)
		if playback != nil {
			c.noteResolveSuccessGen(SigningModeUnidbg, episodeID, startGen)
			return playback, err
		}
		if errors.Is(err, ErrNoPlayableStream) {
			// unidbg 与本地同身份，编码桶已确认全 ByteVC2：
			// 不再补跑本地整链，直接交 dl=4 快速路径。
			return nil, err
		}
		// 本地重试必须绕过传输层重签：生效方式此刻是 unidbg，不
		// 绕过的话「本地」请求会被远程签名顶替，测的根本不是本地。
		// 补试失败隔几秒再重试本地一次（与本地锚点同口径）：判定
		// Down 期间发放相位可能已翻转，单遍补试全空不等于本地
		// 仍不可用。身份被确定拒绝不重试。
		tryLocal := func() (*model.Playback, error, bool) {
			boxCtx, cancel := context.WithTimeout(withResignBypass(ctx), localPlayAttemptTimeout)
			defer cancel()
			return c.resolvePlaybackChainOutcome(boxCtx, episodeID, SigningModeLocal, opts)
		}
		// 补试走轮换编排：连续多轮全空才被动轮换（身份复用），
		// 判定 Down 不再是死等。
		var rotated bool
		playback, err, rotated = c.resolveLocalWithRotation(ctx, tryLocal, true)
		if playback != nil {
			c.noteResolveSuccessGen(SigningModeLocal, episodeID, successGen(rotated))
		}
		return playback, err
	}
	// 判定「可用」：本地全链（不限时，可用判定下通道应快速发放）。
	// 判定未知/过期：本地限时一试——死时段全链长尾被 20 秒封顶。
	// 本地编排（resolveLocalWithRotation）：整链 → 纯空同身份
	// 再跑一轮，连续 >=2 轮纯空才被动轮换（至多 5 次，身份
	// 复用）；明确错误隔几秒重试一次、身份拒绝不轮换。仍失败才 unidbg
	// 兜底（本地重试优先、远程只兜底，2026-12-13 用户裁定；临时
	// 判定翻转带迟滞，见下方）。
	verdict, fresh := c.localVerdictFresh()
	attemptLocal := func() (*model.Playback, error, bool) {
		// 本地链必须绕过传输层重签：生效方式可能已被策略层翻到
		// unidbg（判定过期但生效未切回），不绕过的话「本地」请求
		// 会被远程签名顶替，轮换判定也测的不是本地。
		playCtx := withResignBypass(ctx)
		var cancel context.CancelFunc
		if !fresh || verdict != localVerdictAlive {
			playCtx, cancel = context.WithTimeout(playCtx, localPlayAttemptTimeout)
			defer cancel()
		}
		return c.resolvePlaybackChainOutcome(playCtx, episodeID, SigningModeLocal, opts)
	}
	playback, err, rotated := c.resolveLocalWithRotation(ctx, attemptLocal, true)
	if playback != nil {
		c.noteResolveSuccessGen(SigningModeLocal, episodeID, successGen(rotated))
		return playback, err
	}
	if errors.Is(err, ErrDeviceRejected) {
		return nil, err
	}
	localErr := err
	if ctx.Err() != nil {
		return nil, localErr
	}
	// 本地确认全 ByteVC2：unidbg 是同身份重签，编码桶不变，
	// 不白跑远程整链（沙盒/弱网下还可能长尾超时把救援拖死），
	// 直接交 ResolvePlayback 的备用身份救援。
	if errors.Is(localErr, ErrNoPlayableStream) {
		return nil, localErr
	}
	// 远程兜底只对本请求强制重签（ctx force，见
	// resolvePlaybackChainOutcome 按 mode 归一化）：绝不 swap
	// 全局 effSignMode——并发的本地取址会被连带重签，恢复时的
	// Store 还会覆盖并发的判定/用户改选。
	fallbackGen := c.identityGeneration()
	playback, err = c.resolvePlaybackChain(ctx, episodeID, SigningModeUnidbg, opts)
	if playback != nil {
		if fallbackGen == c.identityGeneration() && c.localFailCount.Add(1) >= 2 {
			c.recordLocalProvisionalDownGen(fallbackGen)
			c.confirmLocalOrFlipAsync()
		} else if fallbackGen == c.identityGeneration() {
			// 试用期身份本地空返是常态：后台复核间隔复探等它养过
			// 试用期记可用判定，这条不算抖动误报，照常触发。
			if age := c.playbackIdentityAge(); age >= 0 && age < c.probationWindow {
				c.confirmLocalOrFlipAsync()
			}
		}
		c.noteResolveSuccessGen(SigningModeUnidbg, episodeID, fallbackGen)
		return playback, err
	}
	c.confirmLocalOrFlipAsync()
	// 编码分桶信号优先：本地或 unidbg 任一侧确认全 ByteVC2，
	// 收口就报 ErrNoPlayableStream 供备用身份救援，不被另一侧
	// 的空发放覆盖。
	if errors.Is(localErr, ErrNoPlayableStream) || errors.Is(err, ErrNoPlayableStream) {
		return nil, ErrNoPlayableStream
	}
	// 空发放信号次优先：本地整链空发放、unidbg 却传输失败时，
	// 旧收口报传输错误，备用身份救援与身份异常计数都把空发放
	// 丢了（ep131 手机形态之一）。任一侧确认空发放就以空
	// 发放收口，救援阶段据此走 alt → frida。
	if isEmptyIssuanceError(localErr) {
		return nil, localErr
	}
	if isEmptyIssuanceError(err) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return nil, localErr
}

// resolvePlaybackChain 按给定计算方式跑一遍完整取址链：远程方式先行
// 远程签名取址、本地全链兜底；本地方式只跑本地全链。单遍链
// 共用同一台持久化统一身份：通道全空只换路由/记健康；是否
// 轮换身份由策略层决定（连续 >=2 轮纯空才轮换，rotation.go）。
func (c *Client) resolvePlaybackChain(ctx context.Context, episodeID string, mode int32, opts PlaybackOptions) (*model.Playback, error) {
	playback, err, _ := c.resolvePlaybackChainOutcome(ctx, episodeID, mode, opts)
	return playback, err
}

// resolvePlaybackChainOutcome 同 resolvePlaybackChain，额外报告
// 本轮是否整链纯空发放（自动轮换的触发判据，见 rotation.go）。
func (c *Client) resolvePlaybackChainOutcome(ctx context.Context, episodeID string, mode int32, opts PlaybackOptions) (*model.Playback, error, bool) {
	// 本轮链的通道健康记账绑当前身份代际（见 noteChannelOutcome）。
	ctx = c.withIdentityGeneration(ctx)
	// 重签口径按本轮 mode 走 ctx，不看全局 effSignMode：unidbg
	// 链强制重签、本地/frida 链绕过。全局生效方式只决定策略层
	// 选哪条链，不该在链内被并发请求改掉或连带污染。
	if mode == SigningModeUnidbg {
		ctx = withResignForce(ctx)
	} else {
		ctx = withResignBypass(ctx)
	}
	if !validID(episodeID) {
		return nil, fmt.Errorf("invalid episode ID"), false
	}
	// frida 方式（服务自带身份）先走远程签名取址（见 remote_sign.go）：
	// 取到模型即返回；远程失败先记下原因，本地链照常兜底，本地也
	// 失败时把远程的失败原因报给用户（他选的方式出了什么问题）。
	// unidbg 方式不在这里分流：它由传输层对本链的播放请求统一重签
	// （见 resign_transport.go），链本身与本地完全一致。
	var remoteErr error
	if mode == SigningModeFrida {
		if playback, err := c.resolvePlaybackViaRemoteMode(ctx, episodeID, mode); playback != nil && playback.HasPlayableStream() {
			return playback, err, false
		} else if err != nil {
			remoteErr = err
		} else if playback != nil {
			remoteErr = ErrNoPlayableStream
		}
	}
	// 本轮计划按通道健康定（见 channel_health.go）：首选通道在它
	// 所在的结构段内置前，down 中的通道跳过其常规位置；全部通道
	// 都 down 时不跳过、按经典顺序整链重探。计划是链首快照。
	// 第一轮按计划走；整轮无模型时，再按同一顺序补试本轮被健康
	// 计划跳过的通道（同身份、顺序单发、任一发放即停）——down
	// 只是 45 秒前的空发放记录，相位可能已翻转，被跳过的通道
	// 可能是此刻唯一发放的。补试只发生在整轮已失败时，成功路径
	// 零额外请求。
	plan := c.channels.plan(c.clock())
	// 统一身份只取一次；取不到时身份通道整段跳过，player/tab
	// 自行取身份的通道照常尝试（与旧链行为一致）。
	pb, pbErr := c.playbackIdentity(ctx)
	// 链序按注册形状定（见 resolveChainOrder）：目录形状身份
	// 一致形状通道置前、videoModelV5 降尾部；首选通道（最近
	// 成功）对所有通道生效置前。
	c.channels.dropPersonaPreferred(registrationOf(pb))
	order := resolveChainOrder(registrationOf(pb), plan.preferred, plan.preferredConfig, c.configPlaybackPath(), opts.ForDownload)
	attempts := map[string]func() (*model.Playback, error){
		channelDocV5: func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return c.resolvePlaybackViaDocV5(ctx, pb, episodeID)
		},
		channelVideoModelV5: func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return c.resolvePlaybackViaVideoModelV5(ctx, pb, episodeID)
		},
		channelPlayerV1: func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return c.resolvePlaybackViaPlayerV1(ctx, pb, episodeID)
		},
		channelTabMulti: func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return c.resolvePlaybackViaTabMulti(ctx, pb, episodeID)
		},
		channelPlayer: func() (*model.Playback, error) {
			return c.resolvePlaybackViaPlayer(ctx, episodeID)
		},
		// dl4 flat video_model 常规靠前通道：紧跟 PLAYER dl=1。
		// PLAYER 空发放/全 ByteVC2 时下一发即 dl=4（不同编码/
		// 发放桶，ep131/147 手机身份 dl=1 空、dl=4 可发形态），
		// 不再等整链走完才触发快速路径；成功永不首选（同 PLAYER
		// 单次发放口径），空发放标 down 跳过常规位、整轮补试。
		channelPlayerDL4: func() (*model.Playback, error) {
			return c.resolvePlaybackViaPlayerLevel(ctx, episodeID, 4)
		},
		channelMultiV2: func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return c.resolvePlaybackViaMultiPlayerV2(ctx, pb, episodeID)
		},
		channelMulti: func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return c.resolvePlaybackViaMultiPlayer(ctx, pb, episodeID)
		},
		channelTab: func() (*model.Playback, error) {
			return c.resolvePlaybackViaTab(ctx, episodeID)
		},
		channelMobileSparse: func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return c.resolvePlaybackViaMobileSparse(ctx, pb, episodeID)
		},
		channelLegacyPreload: func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return c.resolvePlaybackViaLegacyScene(ctx, pb, episodeID, "preload")
		},
		channelLegacyDefault: func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return c.resolvePlaybackViaLegacyScene(ctx, pb, episodeID, "default")
		},
		channelLegacyDetail: func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return c.resolvePlaybackViaLegacyScene(ctx, pb, episodeID, "detail")
		},
	}
	chain := make([]playbackChainAttempt, 0, len(order))
	for _, name := range order {
		chain = append(chain, playbackChainAttempt{name, attempts[name]})
	}
	attempt := func(a playbackChainAttempt) (*model.Playback, error) {
		start := c.clock()
		playback, err := c.attemptPlaybackChannel(ctx, a.name, a.fn)
		if c.logger != nil {
			result := "empty"
			switch {
			case playback != nil:
				result = "playable"
			case errors.Is(err, ErrNoPlayableStream):
				result = "bytevc2-only"
			case err != nil && !isEmptyIssuanceError(err):
				result = "error"
			}
			c.logger.Printf("playback chain episode=%s mode=%s channel=%s result=%s kind=%s cost_ms=%d err=%q",
				episodeID, signingModeName(mode), a.name, result, playbackErrorKind(err),
				c.clock().Sub(start).Milliseconds(), safePlaybackErrorForLog(err))
		}
		return playback, err
	}
	// 本地锚点确认全 ByteVC2 后立即停链交 dl=4 快速路径，不再
	// 串行跑剩余大概率空发放的通道（旧路径整链 5s+ 才触发
	// 快速路径）。首选通道语义不变：首选未尝试前不短路，
	// 首选可播仍优先返回；检测/备用身份隔离链不短路。
	playback, err, state, shortCircuited := runPlaybackChainAttempts(
		ctx, chain, plan, remoteErr, c.bvc2ShortCircuitEnabled(ctx, mode), attempt)
	if playback != nil {
		return playback, err, false
	}
	if shortCircuited {
		markBvc2ShortCircuited(ctx)
		if c.logger != nil {
			c.logger.Printf("playback bvc2 short-circuit channel=%s skipped=%d",
				state.lastAttempted, len(chain)-len(state.attempted))
		}
		return nil, ErrNoPlayableStream, false
	}
	pureEmpty := state.allEmpty && state.attemptCount > 0 && remoteErr == nil
	if state.sawNoPlayable {
		return nil, ErrNoPlayableStream, false
	}
	if remoteErr != nil {
		return nil, remoteErr, false
	}
	if state.lastErr != nil {
		return nil, state.lastErr, pureEmpty
	}
	return nil, ErrAnonymousLimited, pureEmpty
}

type playbackChainAttempt struct {
	name string
	fn   func() (*model.Playback, error)
}

// playbackChainState 记录一轮链尝试的收口判据：纯空发放
// （重扫/轮换）、全 ByteVC2 信号（优先于空发放收口）、
// 末次错误与实际尝试集合。
type playbackChainState struct {
	attempted     map[string]bool
	attemptCount  int
	allEmpty      bool
	sawNoPlayable bool
	lastErr       error
	lastAttempted string
}

// bvc2ShortCircuitEnabled 报告本轮链确认全 ByteVC2 后能否
// 立即停链交 dl=4 快速路径：只限本地锚点（快速路径同身份
// 本地签名；判定 Down 时 unidbg 链同身份同样适用）。frida
// 异身份、算法检测与备用身份隔离链保持整链语义。
func (c *Client) bvc2ShortCircuitEnabled(ctx context.Context, mode int32) bool {
	return c.signingMode() == SigningModeLocal && mode != SigningModeFrida &&
		!isProbeFast(ctx) && probeProfile(ctx) == nil &&
		!bvc2ShortCircuitDisabled(ctx)
}

type bvc2ShortCircuitDisabledKey struct{}

// withBvc2ShortCircuitDisabled 标记补跑轮：确认全 ByteVC2
// 也不停链，被短路跳过的通道逐个补试。
func withBvc2ShortCircuitDisabled(ctx context.Context) context.Context {
	return context.WithValue(ctx, bvc2ShortCircuitDisabledKey{}, true)
}

func bvc2ShortCircuitDisabled(ctx context.Context) bool {
	disabled, _ := ctx.Value(bvc2ShortCircuitDisabledKey{}).(bool)
	return disabled
}

// runPlaybackChainAttempts 执行一轮取址链：计划内通道 →
// 补试健康计划跳过的通道 → 整链纯空时零等待重扫一遍。
// shortCircuitBvc2 时，确认全 ByteVC2 且首选通道已尝试
// （或无首选）即停链，剩余通道不再串行空跑；首选未尝试
// 前继续到首选，首选可播仍优先于 dl=4 快速路径返回。
func runPlaybackChainAttempts(ctx context.Context, chain []playbackChainAttempt,
	plan chainPlan, remoteErr error, shortCircuitBvc2 bool,
	attempt func(playbackChainAttempt) (*model.Playback, error),
) (*model.Playback, error, *playbackChainState, bool) {
	state := &playbackChainState{attempted: map[string]bool{}, allEmpty: true}
	preferredPending := false
	if plan.preferred != "" && plan.attempt(plan.preferred) {
		for _, a := range chain {
			if a.name == plan.preferred {
				preferredPending = true
				break
			}
		}
	}
	doAttempt := func(a playbackChainAttempt) (*model.Playback, error, bool) {
		state.attempted[a.name] = true
		state.lastAttempted = a.name
		playback, err := attempt(a)
		if a.name == plan.preferred {
			preferredPending = false
		}
		if playback == nil {
			state.attemptCount++
			if !isEmptyIssuanceError(err) {
				state.allEmpty = false
			}
			if errors.Is(err, ErrNoPlayableStream) {
				state.sawNoPlayable = true
			}
			if err != nil {
				state.lastErr = err
			}
			if shortCircuitBvc2 && state.sawNoPlayable && !preferredPending {
				return nil, ErrNoPlayableStream, true
			}
		}
		return playback, err, false
	}
	for _, a := range chain {
		if !plan.attempt(a.name) {
			continue
		}
		if playback, err, short := doAttempt(a); playback != nil || short {
			return playback, err, state, short
		}
	}
	// 补试被健康计划跳过的通道；上下文已结束时不再发请求。
	if ctx.Err() == nil && !isProbeFast(ctx) {
		for _, a := range chain {
			if state.attempted[a.name] {
				continue
			}
			if playback, err, short := doAttempt(a); playback != nil || short {
				return playback, err, state, short
			}
		}
	}
	// 整链纯空发放：立刻零等待按同一顺序重扫一遍（只此一次，
	// 之后才进策略层的 3 秒重试/远程兜底）。frida 远程已明确
	// 失败时不重扫本地链。
	if state.allEmpty && state.attemptCount > 0 && remoteErr == nil &&
		ctx.Err() == nil && !isProbeFast(ctx) {
		for _, a := range chain {
			if playback, err, short := doAttempt(a); playback != nil || short {
				return playback, err, state, short
			}
		}
	}
	return nil, nil, state, false
}

// registrationOf 返回身份的注册形状（无身份/无状态时为空）。
func registrationOf(p *DeviceProfile) string {
	if p == nil || p.State == nil {
		return ""
	}
	return p.State.Registration
}

// catalogShapeRegistration 报告注册形状是否为目录形状（当前全部
// 注册路径都是目录形状；空值按目录形状处理，与 ensureIdentityState
// 的补标记口径一致）。unified-enriched 是已废弃的富形状存量。
func catalogShapeRegistration(registration string) bool {
	return registration != registrationUnifiedEnriched
}

// resolveChainOrder 定一轮取址的通道顺序（动态，无写死链首）：
//  1. 有效首选（最近成功、健康度）排最前面，压过 AB 与形状序。
//  2. 无有效首选或 AB 配置在首选记录后变化：AB 通道居链首
//     （V1 无场景段=multi；V2·dr_scene 场景段=docV5，与
//     playerV1 同路径 multi_video_model/player/v1，选 docV5
//     复合形状作 AB 通道）。配置变化轮成功者按新配置重记首选。
//  3. 其余按形状基础序；健康计划另行跳过 down 通道、全 down
//     整链重探（channel_health.go plan）。下载同序。
//
// 首选空发放立即撤销并标 down，新成功接任。
func resolveChainOrder(registration, preferred, preferredConfig, configPath string, forDownload bool) []string {
	var order []string
	if catalogShapeRegistration(registration) {
		order = []string{channelPlayer, channelPlayerDL4, channelPlayerV1, channelDocV5, channelTabMulti, channelMobileSparse, channelLegacyPreload, channelMultiV2, channelMulti, channelTab, channelLegacyDefault, channelLegacyDetail, channelVideoModelV5}
	} else {
		order = []string{channelVideoModelV5, channelPlayer, channelPlayerDL4, channelPlayerV1, channelDocV5, channelTabMulti, channelMobileSparse, channelLegacyPreload, channelMultiV2, channelMulti, channelTab, channelLegacyDefault, channelLegacyDetail}
	}
	moveToFront := func(name string) {
		for i, n := range order {
			if n == name && i > 0 {
				rest := append(order[:i:i], order[i+1:]...)
				order = append([]string{name}, rest...)
			}
		}
	}
	// PLAYER 单次发放永不首选（存量首选也不置前）；videoModelV5
	// 画像不一致的目录身份同理。
	preferredValid := preferred != "" && preferred != channelPlayer && preferred != channelPlayerDL4 &&
		!(catalogShapeRegistration(registration) && preferred == channelVideoModelV5)
	if preferredValid {
		known := false
		for _, n := range order {
			if n == preferred {
				known = true
				break
			}
		}
		preferredValid = known
	}
	configChanged := configPath != "" && preferredConfig != "" && configPath != preferredConfig
	if preferredValid && !configChanged {
		moveToFront(preferred)
		return order
	}
	switch configPath {
	case "V1":
		moveToFront(channelMulti)
	case "V2 · dr_scene":
		moveToFront(channelDocV5)
	}
	return order
}

// attemptPlaybackChannel 执行一次通道尝试并把结果记进通道健康跟踪。
func (c *Client) attemptPlaybackChannel(ctx context.Context, name string, attempt func() (*model.Playback, error)) (*model.Playback, error) {
	playback, err := attempt()
	if playback != nil && !playback.HasPlayableStream() {
		// 全 bvc2 模型本身丢弃，但其 fallback_api 是快速路径
		// 第二路的入口，先捕获再转 ErrNoPlayableStream。
		captureBvc2Model(ctx, playback)
		// 全 ByteVC2 模型等于没取到可播流：不记成功（不当首选）、
		// 不记空发放（通道对别的集正常，不标 down），以
		// ErrNoPlayableStream 收口。本地锚点由链运行器在首选
		// 尝试后立即短路交 dl=4 快速路径；检测/备用身份/远程
		// 链继续换通道。永不触发身份轮换（换身份救不了编码）。
		return nil, ErrNoPlayableStream
	}
	c.noteChannelOutcome(ctx, name, playback, err)
	return playback, err
}

// bvc2Capture 捕获本轮取址链里全 ByteVC2 模型的 fallback_api：
// 链内模型被转 ErrNoPlayableStream 丢弃，快速路径第二路需要
// 这个地址。只留最近一个带地址的模型。
type bvc2Capture struct {
	mu             sync.Mutex
	fallback       string
	shortCircuited bool
}

type bvc2CaptureKey struct{}

func withBvc2Capture(ctx context.Context) (context.Context, *bvc2Capture) {
	capture := &bvc2Capture{}
	return context.WithValue(ctx, bvc2CaptureKey{}, capture), capture
}

func captureBvc2Model(ctx context.Context, pb *model.Playback) {
	capture, _ := ctx.Value(bvc2CaptureKey{}).(*bvc2Capture)
	if capture == nil || pb == nil || strings.TrimSpace(pb.FallbackAPI) == "" {
		return
	}
	capture.mu.Lock()
	capture.fallback = pb.FallbackAPI
	capture.mu.Unlock()
}

// markBvc2ShortCircuited 记录本轮链曾短路跳过剩余通道，
// 供救援全失败后决定是否补跑完整链。
func markBvc2ShortCircuited(ctx context.Context) {
	capture, _ := ctx.Value(bvc2CaptureKey{}).(*bvc2Capture)
	if capture == nil {
		return
	}
	capture.mu.Lock()
	capture.shortCircuited = true
	capture.mu.Unlock()
}

func (capture *bvc2Capture) wasShortCircuited() bool {
	if capture == nil {
		return false
	}
	capture.mu.Lock()
	defer capture.mu.Unlock()
	return capture.shortCircuited
}

func (capture *bvc2Capture) fallbackAPI() string {
	if capture == nil {
		return ""
	}
	capture.mu.Lock()
	defer capture.mu.Unlock()
	return capture.fallback
}

// bvc2FastTimeout 封顶快速路径两发（实测各 ~0.35s）：投机
// 预加载触发时不许长尾拖住预取窗口。
const bvc2FastTimeout = 10 * time.Second

type bvc2FastFetch func(ctx context.Context) (*model.Playback, error)

// resolveBvc2FastPath 全 ByteVC2 同身份快速重取：PLAYER
// device_level=4 一发 → fallback_api codec_type=3 一发。
// 任一拿到可播模型即返回；都失败返回 (nil, ErrNoPlayableStream)
// 交备用身份救援。fallback 地址优先用 dl=4 响应自带的，
// 其次用链内捕获的原模型地址。
func (c *Client) resolveBvc2FastPath(ctx context.Context, episodeID, capturedFallback string) (*model.Playback, error) {
	if c.logger != nil {
		c.logger.Printf("playback bvc2 fast path start")
	}
	fastCtx, cancel := context.WithTimeout(withResignBypass(ctx), bvc2FastTimeout)
	defer cancel()
	return runBvc2FastPath(fastCtx, capturedFallback,
		func(fetchCtx context.Context) (*model.Playback, error) {
			return c.resolvePlaybackViaPlayerLevel(fetchCtx, episodeID, 4)
		},
		func(fetchCtx context.Context, fallbackAPI string) (*model.Playback, error) {
			return c.resolvePlaybackViaFallbackAPI(fetchCtx, episodeID, fallbackAPI)
		},
		func(stage string) {
			if stage == "player-dl4" {
				c.noteBvc2Bucket(ctx)
			}
			if c.logger != nil {
				c.logger.Printf("playback bvc2 fast path rescued stage=%s", stage)
			}
		})
}

// bvc2BucketTTL 是分桶记忆有效期：编码桶按身份+集确定性分桶
// （探针实证相邻集同桶），30 分钟足够覆盖一轮连播；过期后
// 下一集走正常链重新确认，避免身份相位翻转后长期直走 dl=4
// 烧 PLAYER 发放。
const bvc2BucketTTL = 30 * time.Minute

// noteBvc2Bucket 记录本身份落入全 ByteVC2 桶（dl=4 救援成功
// 才记，fallback-api 成功不证明 dl=4 可用不记）。
func (c *Client) noteBvc2Bucket(ctx context.Context) {
	if !c.identityGenCurrent(ctx) {
		return
	}
	c.bvc2BucketGen.Store(c.identityGeneration())
	c.bvc2BucketUntilMs.Store(c.clock().Add(bvc2BucketTTL).UnixMilli())
}

// tryBvc2BucketDL4 分桶记忆有效时直走 PLAYER dl=4 一发。
// tried=false 表示无记忆/已过期/代际不符，未发请求；tried=true
// 且 pb=nil 表示 dl=4 本发失败（已清记），调用方落回正常链。
func (c *Client) tryBvc2BucketDL4(ctx context.Context, episodeID string) (*model.Playback, error, bool) {
	if c.bvc2BucketGen.Load() != c.identityGeneration() ||
		c.clock().UnixMilli() >= c.bvc2BucketUntilMs.Load() {
		return nil, nil, false
	}
	fastCtx, cancel := context.WithTimeout(withResignBypass(ctx), bvc2FastTimeout)
	defer cancel()
	start := c.clock()
	pb, err := c.resolvePlaybackViaPlayerLevel(fastCtx, episodeID, 4)
	if pb != nil && pb.HasPlayableStream() {
		c.noteBvc2Bucket(ctx)
		if c.logger != nil {
			c.logger.Printf("playback bvc2 bucket dl4 hit cost_ms=%d",
				c.clock().Sub(start).Milliseconds())
		}
		return pb, err, true
	}
	c.bvc2BucketUntilMs.Store(0)
	if c.logger != nil {
		c.logger.Printf("playback bvc2 bucket dl4 miss, fall back to chain")
	}
	return nil, err, true
}

// runBvc2FastPath 是快速路径的顺序编排（可单测）：dl=4 先，
// fallback 次之，顺序不可换——dl=4 拿到的是完整五档加密
// 模型，fallback 是明文兜底。
func runBvc2FastPath(ctx context.Context, capturedFallback string,
	fetchDL4 bvc2FastFetch,
	fetchFallback func(ctx context.Context, fallbackAPI string) (*model.Playback, error),
	onRescue func(stage string)) (*model.Playback, error) {
	fallbackAPI := strings.TrimSpace(capturedFallback)
	if pb, err := fetchDL4(ctx); pb != nil {
		if pb.HasPlayableStream() {
			if onRescue != nil {
				onRescue("player-dl4")
			}
			return pb, err
		}
		if strings.TrimSpace(pb.FallbackAPI) != "" {
			fallbackAPI = pb.FallbackAPI
		}
	}
	if fallbackAPI == "" || ctx.Err() != nil {
		return nil, ErrNoPlayableStream
	}
	if pb, err := fetchFallback(ctx, fallbackAPI); pb != nil && pb.HasPlayableStream() {
		if onRescue != nil {
			onRescue("fallback-api")
		}
		return pb, err
	}
	return nil, ErrNoPlayableStream
}

// fallbackCodecLadder 是 fallback_api 的编码梯队：
// codec_type=1 明文 H265 → =3 ByteVC1 → =0+force_codec=h264
// （原样 =4 下发 ByteVC2 无解码器；只删 codec_type 声明时
// 服务端仍按原编码桶下发，显式 force 才是真换梯队——
// hongguoTV 同口径，ep131/147 远程两算法全灭后补齐）。
// 逐级只在上一级无可播流时才打，任一可播即停。
type fallbackCodecStep struct {
	codecType  string
	forceCodec string
}

var fallbackCodecLadder = []fallbackCodecStep{
	{codecType: "1"},
	{codecType: "3"},
	{codecType: "0", forceCodec: "h264"},
}

// runFallbackCodecLadder 按梯队逐级取 fallback 模型（可单测）。
func runFallbackCodecLadder(ctx context.Context,
	fetch func(ctx context.Context, step fallbackCodecStep) (*model.Playback, error),
) (*model.Playback, error) {
	var lastErr error
	for _, step := range fallbackCodecLadder {
		if ctx.Err() != nil {
			break
		}
		pb, err := fetch(ctx, step)
		if pb != nil && pb.HasPlayableStream() {
			return pb, err
		}
		if err != nil {
			lastErr = err
		}
	}
	if lastErr != nil && !errors.Is(lastErr, ErrDRMProtected) {
		return nil, lastErr
	}
	return nil, ErrNoPlayableStream
}

// resolvePlaybackViaFallbackAPI 用模型 fallback_api 按编码
// 梯队 1→3→h264 取可播流：地址自带签名，只改编码声明
// 参数（=1 明文 h265、=3 bytevc1，2026-12-23 ffprobe
// 实证 hvc1+AAC；去声明走 h264 默认梯队兜底）。
func (c *Client) resolvePlaybackViaFallbackAPI(ctx context.Context, episodeID, fallbackAPI string) (*model.Playback, error) {
	base, err := url.Parse(strings.TrimSpace(fallbackAPI))
	if err != nil || (base.Scheme != "https" && base.Scheme != "http") || base.Host == "" {
		return nil, ErrNoPlayableStream
	}
	return runFallbackCodecLadder(ctx, func(fetchCtx context.Context, step fallbackCodecStep) (*model.Playback, error) {
		u := *base
		q := u.Query()
		q.Set("codec_type", step.codecType)
		if step.forceCodec != "" {
			q.Set("force_codec", step.forceCodec)
		} else {
			q.Del("force_codec")
		}
		u.RawQuery = q.Encode()
		h := map[string]string{
			"User-Agent": protocol.PlaybackUserAgent(c.deviceOf(nil)),
			"Accept":     "application/json",
		}
		raw, _, err := c.doRaw(fetchCtx, "GET", u.String(), h, nil)
		if err != nil {
			return nil, err
		}
		playback, err := protocol.ParseFallbackPlayback(raw, episodeID)
		if err != nil {
			return nil, err
		}
		if playback.Protected {
			return playback, ErrDRMProtected
		}
		return playback, nil
	})
}

// tryPlaybackChannel 是 attemptPlaybackChannel 的健康计划版：通道在
// 本轮计划里被跳过时不发请求、直接落空继续（返回 nil, nil）。
func (c *Client) tryPlaybackChannel(ctx context.Context, plan chainPlan, name string, attempt func() (*model.Playback, error)) (*model.Playback, error) {
	if !plan.attempt(name) {
		return nil, nil
	}
	return c.attemptPlaybackChannel(ctx, name, attempt)
}

// videoModelV5Hosts 是稀疏变体通道的主机轮换序：B 主机为该实现
// 的默认首选，hl/lf 为同池备选，C 主机为另一实证来源用过的主机，
// 殿后。只对传输错误换下一台，空发放/业务码错误不换（与主机无关）。
var videoModelV5Hosts = []string{
	"https://api5-normal-sinfonlineb.fqnovel.com",
	"https://api5-normal-hl.fqnovel.com",
	"https://api5-normal-lf.fqnovel.com",
	"https://api5-normal-sinfonlinec.fqnovel.com",
}

// videoModelV5HostsForClient 返回稀疏通道主机序。调用方配置了
// 自定义 API origin（测试/自部署）时只打该 origin，不外打生产
// 主机；生产默认才轮换同池主机。
func (c *Client) videoModelV5HostsForClient() []string {
	if c.apiOrigin != defaultAPIOrigin {
		return []string{c.apiOrigin}
	}
	return videoModelV5Hosts
}

// resolvePlaybackViaVideoModelV5 fetches the playback model through
// the sparse v04.10.03 variant (hongguoTV's PlaybackV5Signer shape):
// POST /novel/player/video_model/v1/ with a gzipped biz body, the
// fixed 20-pair 7.4.5.32 query template (no ts pair), and the sparse
// medusa (field 21 = 312, sparse device block, fixed {1,1,1,1}
// counters). Live-verified 2026-11-25 from a datacenter egress —
// code=0 with the full 5-tier ladder on episodes where every dense-
// variant channel answers empty — so it heads the local chain. The
// response is the flat layout: data.video_model, parsed by
// protocol.ParsePlayback directly.
func (c *Client) resolvePlaybackViaVideoModelV5(ctx context.Context, p *DeviceProfile, episodeID string) (*model.Playback, error) {
	ct := c.episodeContentType(episodeID)
	playback, err := c.videoModelV5Attempt(ctx, p, episodeID, int(ct))
	if isContentGoneCode(err) && ct != model.ContentPUGC {
		// 登记缺失或不准时的兜底：PUGC(1001) 要求 content_type 与单集
		// 一致，写死 1 必然 101000；用 1001 重试一次，命中后回写登记，
		// 同集后续直接用对的值（2026-11-26 实测）。
		if pb2, err2 := c.videoModelV5Attempt(ctx, p, episodeID, int(model.ContentPUGC)); pb2 != nil {
			c.noteEpisodeContentType(episodeID, model.ContentPUGC)
			return pb2, err2
		}
	}
	return playback, err
}

// isContentGoneCode 报告 video_model 直打的解析错误是否为上游内容域
// 错误（1010xx；protocol.ParsePlayback 以 "playback code N" 形式返回）。
func isContentGoneCode(err error) bool {
	if err == nil {
		return false
	}
	const prefix = "playback code "
	msg := err.Error()
	i := strings.Index(msg, prefix)
	if i < 0 {
		return false
	}
	code, cerr := strconv.Atoi(strings.TrimSpace(msg[i+len(prefix):]))
	return cerr == nil && code >= 101000 && code < 101200
}

// videoModelV5Attempt 以指定 content_type 发一次稀疏签名 video_model
// 直打（contentType <= 0 时请求体回落 1）。
func (c *Client) videoModelV5Attempt(ctx context.Context, p *DeviceProfile, episodeID string, contentType int) (*model.Playback, error) {
	rawBody, err := protocol.PlaybackVideoModelBodyFor(episodeID, contentType)
	if err != nil {
		return nil, err
	}
	body, err := gzipBytes(rawBody)
	if err != nil {
		return nil, err
	}
	id := sign.V5SparseIdentity{
		DeviceID: p.DeviceID, VersionName: protocol.PlaybackV041003VersionName,
		Channel: "update_64", OSVersion: "16", DeviceType: "25053RT47C", DeviceBrand: "Redmi",
	}
	rawQuery, headers := sign.SignPlaybackV5Sparse(protocol.PlaybackV5SparsePairs(p.DeviceID, p.InstallID, p.CDID, p.KlinkEgdi), c.clock().UnixMilli(), id, body, nil)
	h := make(map[string]string, len(headers)+3)
	for k, v := range headers {
		h[k] = v
	}
	h["User-Agent"] = protocol.PlaybackV5SparseUserAgent
	h["Accept"] = "application/json"
	h["Content-Encoding"] = "gzip"
	h["x-tt-dt"] = p.DeviceToken // 官方口径：真实 device_token，全通道统一
	var lastErr error
	for _, host := range c.videoModelV5HostsForClient() {
		raw, _, err := c.doRaw(ctx, "POST", host+protocol.PathPlayback+"?"+rawQuery, h, body)
		if err != nil {
			// 只对传输错误轮换主机：空发放（ErrAnonymousLimited）
			// 与业务码/HTTP 错误与主机无关，换主机只会把同一
			// 画像请求再打三遍（目录身份每集 4 发错画像空返
			// 的来源，2026-12-13 实报）。
			if !errors.Is(err, ErrTransport) {
				return nil, err
			}
			lastErr = err
			continue
		}
		playback, err := protocol.ParsePlayback(raw, episodeID)
		if err != nil {
			return nil, err
		}
		if playback.Protected {
			return playback, ErrDRMProtected
		}
		return playback, nil
	}
	return nil, lastErr
}

// resolvePlaybackViaMobileV5 fetches the playback model through the
// v5-signer channel in the form the service currently accepts
// (upstream PR #23, live-verified 2026-11-23): POST
// /novel/player/multi_video_model/v1/ on the A host, PLAINTEXT body
// (device_level 4, no dr_scene), the full 7.4.3.32 query profile
// (protocol.PlaybackV5Pairs, ts filled by the signer), signed with
// the client's PlaybackV5Signer whose constants carry the
// v04.06.04 profile (x-khronos / x-helios / x-medusa + x-ss-stub).
// No cookie rides along. The model sits flat at
// data[<episode>].video_model (finishMobileV5Playback also accepts
// the older nested layouts).
func (c *Client) resolvePlaybackViaMobileV5(ctx context.Context, p *DeviceProfile, episodeID string) (*model.Playback, error) {
	rawBody, err := protocol.PlaybackV5Body(episodeID)
	if err != nil {
		return nil, err
	}
	body, err := officialMixedBody(rawBody)
	if err != nil {
		return nil, err
	}
	ticket := c.clock().UnixMilli()
	rawQuery, headers, err := c.playbackSigner.Sign(protocol.PlaybackV5Pairs(c.identity(p)), ticket, body, nil)
	if err != nil {
		return nil, err
	}
	h := make(map[string]string, len(headers)+3)
	for k, v := range headers {
		h[k] = v
	}
	h["User-Agent"] = protocol.PlaybackUserAgent(c.deviceOf(p))
	h["Accept"] = "application/json; charset=utf-8,application/x-protobuf"
	h["x-xs-from-web"] = "0"
	h["cpu_abi"] = "arm64-v8a"
	h["x-reading-request"] = protocol.ReadingRequestID(ticket, c.randomInt31())
	h["x-tt-dt"] = p.DeviceToken // 官方口径：真实 device_token，全通道统一
	raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+protocol.PathPlaybackV5+"?"+rawQuery, h, body)
	if err != nil {
		return nil, err
	}
	return finishMobileV5Playback(raw, episodeID)
}

// resolvePlaybackViaPlayerV1 fetches the playback model through the
// v04.10.03-profile channel: POST /novel/player/multi_video_model/
// player/v1 (PathPlaybackMobileV5), gzipped device_level-1 body with
// no dr_scene, the 7.4.5.32 query profile filled in place by
// sign.SignPlaybackV5InPlace, signed with the v04.10.03 tables
// (x-khronos / x-helios / x-medusa-v5 + x-ss-stub). This is the shape
// upstream's current mainline uses as its primary fetch (its PR #23
// sibling channel above carries the older v04.06.04 profile); the
// response layout matches the mobile v5 channel, so parsing is
// shared. Sandbox probes from a datacenter egress cannot confirm
// issuance for any local shape — the channel earns its place from
// the upstream fork's same-day residential-network measurement and
// is health-tracked like every other channel, so a dead phase costs
// one fast attempt.
func (c *Client) resolvePlaybackViaPlayerV1(ctx context.Context, p *DeviceProfile, episodeID string) (*model.Playback, error) {
	protocolBody, err := protocol.PlaybackV041003Body(episodeID)
	if err != nil {
		return nil, err
	}
	rawBody, err := officialMixedBody(protocolBody)
	if err != nil {
		return nil, err
	}
	body, err := gzipBytes(rawBody)
	if err != nil {
		return nil, err
	}
	d := c.deviceOf(p)
	// DeviceBrand 与 query device_brand 同值：此前 medusa
	// device 块写死 HONOR、query 是 Xiaomi，画像自相矛盾。
	v5id := sign.V5Identity{DeviceID: p.DeviceID, VersionName: protocol.PlaybackV041003VersionName, Channel: d.Channel, OSVersion: d.OSVersion, DeviceType: d.Model, DeviceBrand: d.Brand}
	ticket := c.clock().UnixMilli()
	rawQuery, headers, ok := sign.SignPlaybackV5InPlace(protocol.PlaybackV041003Pairs(c.identity(p)), ticket, v5id, body, nil)
	if !ok {
		return nil, fmt.Errorf("v04.10.03 signing branch unavailable for episode %s", episodeID)
	}
	h := make(map[string]string, len(headers)+4)
	for k, v := range headers {
		h[k] = v
	}
	h["User-Agent"] = protocol.UserAgentCronet(d, protocol.PlaybackV041003VersionCode)
	h["Accept"] = "application/json; charset=utf-8,application/x-protobuf"
	h["x-xs-from-web"] = "0"
	h["cpu_abi"] = "arm64-v8a"
	h["x-reading-request"] = protocol.ReadingRequestID(ticket, c.randomInt31())
	h["Content-Encoding"] = "gzip"
	h["x-tt-dt"] = p.DeviceToken // 官方口径：真实 device_token，全通道统一
	raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+protocol.PathPlaybackMobileV5+"?"+rawQuery, h, body)
	if err != nil {
		return nil, err
	}
	return finishMobileV5Playback(raw, episodeID)
}

// docV5RetryDelay 是 docV5 通道内空发放后第二发前的等待
// （doc ResolvePlayback 两次尝试间隔 300ms）。
var docV5RetryDelay = 300 * time.Millisecond

// resolvePlaybackViaDocV5 是 doc 复合形状通道（无首选时
// 链首，PLAYER 次之）：POST /novel/player/multi_video_model/player/v1，
// PlaybackDocV5Pairs（74332、app_name=nh_main、pv_player 等
// 五字段、iid 在 device_id 前、无 ts），gzip 体
// （device_level=1、dr_scene=player、disable_digg_stat=false），
// v04.10.03 世代签名器对 gzip 字节签名（khronos/helios/medusa +
// x-ss-stub），anonymousHeaders 带 ttreq cookie 回带与官方
// 拦截器的 x-reading-request，再叠 Accept / x-xs-from-web=0 /
// Content-Encoding: gzip 与 74332 Cronet UA（UA 覆盖
// anonymousHeaders 的目录 UA，其余头保留）。
//
// 通道内两发（doc ResolvePlayback 的 2 attempts）：第一发
// mixed key "1004"（doc 抓包原样，漫剧分桶），空发放后等
// 300ms 第二发换 key "1"（官方普通短剧 ShortSeriesPlay
// 分桶，doc 写死 1004 是样本偏差）。已知分集 content_type
// 时直接用其分桶打第一发、第二发换另一键。非空发放错误
// （传输/业务码/身份拒绝）不重试——换分桶救不了。
//
// 机房出口探针 36/36 空（含 doc-exact），本通道是对齐住宅/
// 设备出口发放的形状，本地无法验证发放，靠健康跟踪与首选
// 机制在设备上自证（见 probe 记录 Round7）。
func (c *Client) resolvePlaybackViaDocV5(ctx context.Context, p *DeviceProfile, episodeID string) (*model.Playback, error) {
	first, second := "1004", "1"
	if ct := c.episodeContentType(episodeID); ct == model.ContentShortSeries {
		first, second = "1", "1004"
	}
	if isProbeFast(ctx) {
		return c.docV5Attempt(ctx, p, episodeID, "1")
	}
	playback, err := c.docV5Attempt(ctx, p, episodeID, first)
	if playback != nil || !isEmptyIssuanceError(err) {
		return playback, err
	}
	if waitErr := sleepContext(ctx, docV5RetryDelay); waitErr != nil {
		return nil, err
	}
	return c.docV5Attempt(ctx, p, episodeID, second)
}

func (c *Client) docV5Attempt(ctx context.Context, p *DeviceProfile, episodeID, mixedKey string) (*model.Playback, error) {
	protocolBody, err := protocol.PlaybackDocV5Body(episodeID, mixedKey, c.deviceOf(p).DeviceLevel())
	if err != nil {
		return nil, err
	}
	body, err := officialMixedBodyGzip(protocolBody)
	if err != nil {
		return nil, err
	}
	ticket := c.clock().UnixMilli()
	// 签名升 v04.10.03 世代（与 playerV1 同 SignPlaybackV5InPlace
	// 路径）：旧 playbackSigner 是 v04.06.04 表，配额模型审计
	// 认定其为 docV5 空返的嫌疑之一。body/query/头集不变，
	// medusa 内 version_name 与 query 的 7.4.3.32 对齐。
	d := c.deviceOf(p)
	v5id := sign.V5Identity{DeviceID: p.DeviceID, VersionName: protocol.PlaybackVersionName, Channel: d.Channel, OSVersion: d.OSVersion, DeviceType: d.Model, DeviceBrand: d.Brand}
	rawQuery, headers, ok := sign.SignPlaybackV5InPlace(protocol.PlaybackDocV5Pairs(c.identity(p)), ticket, v5id, body, nil)
	if !ok {
		return nil, fmt.Errorf("v04.10.03 signing branch unavailable for episode %s", episodeID)
	}
	h := anonymousHeaders(c, p, ticket, headers)
	h["User-Agent"] = protocol.PlaybackUserAgent(c.deviceOf(p))
	h["Accept"] = "application/json; charset=utf-8,application/x-protobuf"
	h["x-xs-from-web"] = "0"
	h["cpu_abi"] = "arm64-v8a"
	h["Content-Encoding"] = "gzip"
	raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+protocol.PathPlaybackDocV5+"?"+rawQuery, h, body)
	if err != nil {
		return nil, err
	}
	return finishMobileV5Playback(raw, episodeID)
}

// finishMobileV5Playback parses a v5-channel response: the model sits
// under data[<content type>][<episode>].video_model (an object or a
// JSON string), keyed "1" for regular short drama
// (ShortSeriesPlay, official decompile 2026-12-15), 1004 for
// motion comic and 1001 for PUGC episodes; some responses flatten
// the id map directly under data (doc §1.4 形状).
func finishMobileV5Playback(raw []byte, episodeID string) (*model.Playback, error) {
	var probe struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, err
	}
	entries := probe.Data
	for _, key := range []string{"1", "1004", "1001"} {
		bucket, ok := probe.Data[key]
		if !ok {
			continue
		}
		var byID map[string]json.RawMessage
		if err := json.Unmarshal(bucket, &byID); err != nil {
			return nil, err
		}
		if _, has := byID[episodeID]; has {
			entries = byID
			break
		}
	}
	entry, ok := entries[episodeID]
	if !ok || len(entry) == 0 {
		return nil, fmt.Errorf("mobile v5 playback response has no entry for episode %s", episodeID)
	}
	var holder struct {
		VideoModel json.RawMessage `json:"video_model"`
	}
	if err := json.Unmarshal(entry, &holder); err != nil {
		return nil, err
	}
	if len(holder.VideoModel) == 0 {
		return nil, fmt.Errorf("mobile v5 playback response has no model for episode %s", episodeID)
	}
	wrapped := make([]byte, 0, len(holder.VideoModel)+40)
	wrapped = append(wrapped, `{"code":0,"data":{"video_model":`...)
	wrapped = append(wrapped, holder.VideoModel...)
	wrapped = append(wrapped, `}}`...)
	playback, err := protocol.ParsePlayback(wrapped, episodeID)
	if err != nil {
		return nil, err
	}
	if playback.Protected {
		return playback, ErrDRMProtected
	}
	return playback, nil
}

// playbackHeaders builds the header set for the multi playback
// channels from the signing headers: the current generation's UA and
// store-region headers, and none of the catalog extras (no guest
// cookie, no lc, no bdturing placeholder). x-reading-request is
// stamped fresh per request ("<request millis>-<random int>", the
// shipped client's response-integrity interceptor shape, echoed by
// the server in x-reading-response) — never a process-wide ticket
// reused across requests. cpu_abi rides along as on the official
// multi request.
func (c *Client) playbackHeaders(signHeaders map[string]string, device model.Device, versionCode string, ticket int64) map[string]string {
	h := make(map[string]string, len(signHeaders)+4)
	for k, v := range signHeaders {
		h[k] = v
	}
	h["User-Agent"] = protocol.UserAgentCronet(device, versionCode)
	h["x-ss-dp"] = protocol.AID
	h["x-reading-request"] = protocol.ReadingRequestID(ticket, c.randomInt31())
	h["cpu_abi"] = "arm64-v8a"
	h["x-tt-store-region"] = "cn"
	h["x-tt-store-region-src"] = "did"
	if versionCode == protocol.PlaybackVersionCode {
		h["passport-sdk-version"] = "5051452"
	} else {
		h["passport-sdk-version"] = "50561"
	}
	delete(h, "x-vc-bdturing-sdk-version")
	return h
}

// mixedKeyFor 返回一集在 mixed_video_id_map 里的分桶键：登记过
// content_type 的按其真实类型分桶（1 普通短剧 / 1004 漫剧 /
// 1001 PUGC），未登记默认 "1"——官方普通短剧（ShortSeriesPlay）
// 的分桶。此前 multi/batch 写死 1004/1001 混合键，普通短剧被
// 塞进漫剧+PUGC 两桶，与官方形状不符。
func (c *Client) mixedKeyFor(episodeID string) string {
	if ct := c.episodeContentType(episodeID); ct > 0 {
		return strconv.Itoa(int(ct))
	}
	return "1"
}

// mixedPlaybackBody 是官方 multi/batch 请求体（明文 JSON，调用方
// 按通道决定 gzip 与否，签名与发送用同一份字节）：一集或多集
// （current+next 预取窗口）按 content_type 分桶进
// mixed_video_id_map；biz_param 按官方口径
// need_all_video_definition=false、detail_page_version=null
// （此前 true/0 与官方不符）。scene 非空时带 dr_scene（V2）。
func (c *Client) mixedPlaybackBody(ids []string, scene string, _ int) ([]byte, error) {
	// device_level 固定 1，不按画像档位传 3：服务端对高档画像会把
	// 1080p 以下换成 ByteVC2，系统/ExoPlayer 无解码器，选中即黑屏
	// （有声无画，落盘亦然）。1 下发 bytevc1/hevc；其余通道同口径。
	const deviceLevel = 1
	mixed := map[string][]string{}
	for _, id := range ids {
		key := c.mixedKeyFor(id)
		mixed[key] = append(mixed[key], id)
	}
	body := map[string]any{
		"biz_param": map[string]any{
			"detail_page_version":       nil,
			"device_level":              deviceLevel,
			"disable_digg_stat":         false,
			"disable_video_relate_book": false,
			"need_all_video_definition": false,
			"need_mp4_align":            false,
			"use_os_player":             false,
			"use_server_dns":            false,
			"video_platform":            1024,
		},
		"mixed_video_id_map": mixed,
	}
	if scene != "" {
		body["dr_scene"] = scene
	}
	return json.Marshal(body)
}

// officialMixedBody 把 protocol 层构造的 mixed 请求体（明文）
// 对齐官方 biz_param：need_all_video_definition=false、
// detail_page_version=null，其余字段原样保留。protocol 体的
// 形状由其他切片维护，播放面在此统一收口，保证每条 multi
// 家族通道发出的都是官方口径。
func officialMixedBody(raw []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var body map[string]any
	if err := dec.Decode(&body); err != nil {
		return nil, err
	}
	biz, _ := body["biz_param"].(map[string]any)
	if biz == nil {
		biz = map[string]any{}
		body["biz_param"] = biz
	}
	biz["need_all_video_definition"] = false
	biz["detail_page_version"] = nil
	// 同 mixedPlaybackBody：强制低档，避免服务端下发 ByteVC2。
	biz["device_level"] = 1
	return json.Marshal(body)
}

// officialMixedBodyGzip 同 officialMixedBody，输入输出都是 gzip
// 字节（docV5 通道 protocol 体已压缩）。
func officialMixedBodyGzip(gz []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if err := r.Close(); err != nil {
		return nil, err
	}
	body, err := officialMixedBody(raw)
	if err != nil {
		return nil, err
	}
	return gzipBytes(body)
}

// resolvePlaybackViaMultiPlayer fetches the playback model through
// POST /novel/player/multi_video_model/v1/ on the B host: the seriessdk
// batch request (one episode), gzipped, signed on the medusa branch the
// channel accepts (branch 0), under the PlaybackVersion profile,
// presented by the unified identity p.
func (c *Client) resolvePlaybackViaMultiPlayer(ctx context.Context, p *DeviceProfile, episodeID string) (*model.Playback, error) {
	body, err := c.mixedPlaybackBody([]string{episodeID}, "", c.deviceOf(p).DeviceLevel())
	if err != nil {
		return nil, err
	}
	gz, err := gzipBytes(body)
	if err != nil {
		return nil, err
	}
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignPOSTBranch(protocol.PathPlaybackMulti, protocol.PlaybackMultiPairs(c.identity(p)), ticket, p.DeviceID, protocol.PlaybackVersionName, gz, nil, 0)
	h := c.playbackHeaders(headers, c.deviceOf(p), protocol.PlaybackVersionCode, ticket)
	h["x-tt-dt"] = p.DeviceToken // 官方口径：真实 device_token
	h["Content-Encoding"] = "gzip"
	raw, _, err := c.doRaw(ctx, "POST", c.multiOrigin()+protocol.PathPlaybackMulti+"?"+rawQuery, h, gz)
	if err != nil {
		return nil, err
	}
	return finishMultiPlayback(raw, episodeID)
}

// resolvePlaybackViaMultiPlayerV2 fetches the playback model through
// POST /novel/player/multi_video_model/<dr_scene>/v1/ on the B host —
// the seriessdk V2 batch read the shipped client's immersive player
// and download line actually call (V1 multi is its in-method backup).
// Same signing and identity as the V1 multi channel; the scene rides
// in the path and in the body's dr_scene.
func (c *Client) resolvePlaybackViaMultiPlayerV2(ctx context.Context, p *DeviceProfile, episodeID string) (*model.Playback, error) {
	// 场景段由上游 AB 配置驱动（video_player_api_dr_scene，
	// 官方 74516 反编译语义）：默认 false = V1 无场景段路径
	// （multi 通道已覆盖，本通道维持 default 场景变体）；
	// enable=true = dr_scene 场景段路径，场景值是 player
	// （不是字面量 "dr_scene"——此前写错，doc §3 结论反转）。
	scene := "default"
	if c.drSceneEnabled() {
		scene = "player"
	}
	body, err := c.mixedPlaybackBody([]string{episodeID}, scene, c.deviceOf(p).DeviceLevel())
	if err != nil {
		return nil, err
	}
	gz, err := gzipBytes(body)
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf(protocol.PathPlaybackMultiV2Fmt, scene)
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignPOSTBranch(path, protocol.PlaybackMultiPairs(c.identity(p)), ticket, p.DeviceID, protocol.PlaybackVersionName, gz, nil, 0)
	h := c.playbackHeaders(headers, c.deviceOf(p), protocol.PlaybackVersionCode, ticket)
	h["x-tt-dt"] = p.DeviceToken // 官方口径：真实 device_token
	h["Content-Encoding"] = "gzip"
	raw, _, err := c.doRaw(ctx, "POST", c.multiOrigin()+path+"?"+rawQuery, h, gz)
	if err != nil {
		return nil, err
	}
	return finishMultiPlayback(raw, episodeID)
}

// resolvePlaybackViaTabMulti fetches the playback model through
// GET /reading/bookapi/video_tab/multi_video_model/v1/ on the B host,
// under the TabVersion profile, branch-0 signed, presented by the
// unified identity p.
func (c *Client) resolvePlaybackViaTabMulti(ctx context.Context, p *DeviceProfile, episodeID string) (*model.Playback, error) {
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignGETBranch(protocol.SignedVideoTabMultiPairs(c.identity(p), episodeID), ticket, p.DeviceID, protocol.TabVersionName, nil, 0)
	h := c.playbackHeaders(headers, c.deviceOf(p), protocol.TabVersionCode, ticket)
	h["x-tt-dt"] = p.DeviceToken // 官方口径：真实 device_token
	raw, _, err := c.doRaw(ctx, "GET", c.multiOrigin()+protocol.PathVideoTabMulti+"?"+rawQuery, h, nil)
	if err != nil {
		return nil, err
	}
	return finishMultiPlayback(raw, episodeID)
}

// finishMultiPlayback parses a multi-channel response: the model sits
// under data.video_model_data[<episode>] (an object shaped like the
// singular data), or directly at data.video_model.
func finishMultiPlayback(raw []byte, episodeID string) (*model.Playback, error) {
	playback, err := parseMultiPlayback(raw, episodeID)
	if err != nil {
		return nil, err
	}
	if playback.Protected {
		return playback, ErrDRMProtected
	}
	return playback, nil
}

func parseMultiPlayback(raw []byte, episodeID string) (*model.Playback, error) {
	var probe struct {
		Data struct {
			VideoModel     json.RawMessage            `json:"video_model"`
			VideoModelData map[string]json.RawMessage `json:"video_model_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, err
	}
	if len(probe.Data.VideoModel) > 0 {
		return protocol.ParsePlayback(raw, episodeID)
	}
	entry, ok := probe.Data.VideoModelData[episodeID]
	if !ok || len(entry) == 0 {
		return nil, fmt.Errorf("multi playback response has no model for episode %s", episodeID)
	}
	wrapped := make([]byte, 0, len(entry)+24)
	wrapped = append(wrapped, `{"code":0,"data":`...)
	wrapped = append(wrapped, entry...)
	wrapped = append(wrapped, '}')
	return protocol.ParsePlayback(wrapped, episodeID)
}

func gzipBytes(b []byte) ([]byte, error) {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(b); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// resolvePlaybackViaTab fetches the playback model through
// GET /reading/bookapi/video_tab/video_model/v with the unified
// identity. The response envelope is identical to the player channel's,
// so ParsePlayback handles it unchanged.
func (c *Client) resolvePlaybackViaTab(ctx context.Context, episodeID string) (*model.Playback, error) {
	p, err := c.ensureSearchGuest(ctx)
	if err != nil {
		return nil, err
	}
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignGET(protocol.SignedVideoTabPairs(c.identity(p), episodeID), ticket, p.DeviceID, protocol.VersionName, nil)
	raw, _, err := c.doRaw(ctx, "GET", c.multiOrigin()+protocol.PathVideoTabModel+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
	if err != nil {
		return nil, err
	}
	playback, err := protocol.ParsePlayback(raw, episodeID)
	if err != nil {
		return nil, err
	}
	if playback.Protected {
		return playback, ErrDRMProtected
	}
	return playback, nil
}

// resolvePlaybackViaPlayer is the original signed video_model POST.
// Since 2026-11-10 the endpoint validates real x-argus / x-ladon
// (upstream PR beilunyang/openhongguo#7), and since 2026-11-23 it
// additionally requires x-medusa — the current v5 envelope, not the
// legacy one (upstream PR #25; see sign.SignPlaybackPOST for the
// flip history and the 2026-11-25 probe evidence).
func (c *Client) resolvePlaybackViaPlayer(ctx context.Context, episodeID string) (*model.Playback, error) {
	return c.resolvePlaybackViaPlayerLevel(ctx, episodeID, 1)
}

// resolvePlaybackViaPlayerLevel 同 PLAYER 通道，device_level
// 可指定：常规链固定 1；全 ByteVC2 快速路径用 4 同身份重取
// 翻 bytevc1（见 resolveBvc2FastPath）。身份取 ensureSearchGuest
// 即当前主身份（或 ctx 隔离副本），不注册新身份。
func (c *Client) resolvePlaybackViaPlayerLevel(ctx context.Context, episodeID string, level int) (*model.Playback, error) {
	p, err := c.ensureSearchGuest(ctx)
	if err != nil {
		return nil, err
	}
	body, err := protocol.PlaybackBodyLevel(episodeID, level)
	if err != nil {
		return nil, err
	}
	// PLAYER 通道对齐当前发放世代的呈现：73932 画像 + 极简头
	// （签名头 + UA，不带目录的 lc/x-reading-request/store-region/
	// cookie/token 附加头）。2026-12-15 对照：同身份同端点，
	// 74516+附加头与 73932 极简头在机房出口都空返，差异只在
	// 住宅出口的发放判定上，呈现越接近现行客户端越不吃亏。
	pairs := protocol.DeviceQueryPairs(c.identity(p))
	for i := range pairs {
		switch pairs[i][0] {
		case "version_code", "manifest_version_code", "update_version_code", "pv_player":
			pairs[i][1] = protocol.TabVersionCode
		case "version_name":
			pairs[i][1] = protocol.TabVersionName
		}
	}
	d := c.deviceOf(p)
	v5id := sign.V5Identity{DeviceID: p.DeviceID, VersionName: protocol.TabVersionName, Channel: d.Channel, OSVersion: d.OSVersion, DeviceType: d.Model}
	rawQuery, headers := sign.SignPlaybackPOST(protocol.PathPlayback, pairs, c.clock().UnixMilli(), v5id, body, nil)
	headers["User-Agent"] = protocol.UserAgentFor(d, protocol.TabVersionCode)
	headers["x-tt-dt"] = p.DeviceToken // 官方口径：真实 device_token，全通道统一（签名头恒空在此覆盖）
	raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+protocol.PathPlayback+"?"+rawQuery, headers, body)
	if err != nil {
		return nil, err
	}
	playback, err := protocol.ParsePlayback(raw, episodeID)
	if err != nil {
		return nil, err
	}
	if playback.Protected {
		return playback, ErrDRMProtected
	}
	return playback, nil
}

// ContentKey 从播放模型算出加密分集的内容密钥。
// 播放模型就是 ResolvePlayback 连同 ErrDRMProtected 一起返回的那个。这是纯本地计算：
// 按官方播放器的方式从模型的 KeyMaterial 解包出密钥，不再发出任何请求。
// 模型的所有流共用这个密钥（同一集的每种清晰度都带有相同的 spade_a 和 kid，
// 2026-10-24 观察）。
//
// 未加密的模型返回 ErrNotProtected；当前版本无法解包的密钥材料返回
// ErrDRMProtected。
func ContentKey(pb *model.Playback) (model.ContentKey, error) {
	if pb == nil {
		return model.ContentKey{}, fmt.Errorf("playback model is missing")
	}
	if !pb.Protected {
		return model.ContentKey{}, ErrNotProtected
	}
	k, err := drm.Derive(pb.KeyMaterial)
	if err != nil {
		return model.ContentKey{}, fmt.Errorf("%w: %v", ErrDRMProtected, err)
	}
	return model.ContentKey{Hex: k.Hex, Version: k.Version}, nil
}

// playbackRouteUnavailable 判断播放路由是否在服务端不存在（404/405）；
// 随上游 v0.4.0 合并保留，供取址链的兼容判断使用。
func playbackRouteUnavailable(err error) bool {
	var api *APIError
	return errors.As(err, &api) && (api.HTTPStatus == 404 || api.HTTPStatus == 405)
}

// resolvePlaybackViaMobileSparse 是稀疏签名打 multi 无场景段口的
// 通道（当前发放世代的 MOBILE 路由形状）：74532 Redmi 稀疏画像、
// gzip device_level=1 混合体、B 主机。我们的 multi 通道是
// branch-0 密集签名，形状不同、发放相位独立，补齐接口族多样性。
func (c *Client) resolvePlaybackViaMobileSparse(ctx context.Context, p *DeviceProfile, episodeID string) (*model.Playback, error) {
	rawBody, err := json.Marshal(map[string]any{
		"biz_param": map[string]any{
			"detail_page_version": nil, "device_level": 1, "disable_digg_stat": false,
			"disable_video_relate_book": false, "need_all_video_definition": false,
			"need_mp4_align": false, "use_os_player": false, "use_server_dns": false,
			"video_platform": 1024,
		},
		"mixed_video_id_map": map[string][]string{c.mixedKeyFor(episodeID): {episodeID}},
	})
	if err != nil {
		return nil, err
	}
	body, err := gzipBytes(rawBody)
	if err != nil {
		return nil, err
	}
	id := sign.V5SparseIdentity{
		DeviceID: p.DeviceID, VersionName: protocol.PlaybackV041003VersionName,
		Channel: "update_64", OSVersion: "16", DeviceType: "25053RT47C", DeviceBrand: "Redmi",
	}
	rawQuery, headers := sign.SignPlaybackV5Sparse(protocol.PlaybackV5SparsePairs(p.DeviceID, p.InstallID, p.CDID, p.KlinkEgdi), c.clock().UnixMilli(), id, body, nil)
	h := make(map[string]string, len(headers)+3)
	for k, v := range headers {
		h[k] = v
	}
	h["User-Agent"] = protocol.PlaybackV5SparseUserAgent
	h["Accept"] = "application/json; charset=utf-8"
	h["cpu_abi"] = "arm64-v8a"
	h["Content-Encoding"] = "gzip"
	h["x-tt-dt"] = p.DeviceToken // 官方口径：真实 device_token，全通道统一
	raw, _, err := c.doRaw(ctx, "POST", c.multiOrigin()+protocol.PathPlaybackMulti+"?"+rawQuery, h, body)
	if err != nil {
		return nil, err
	}
	return finishMobileV5Playback(raw, episodeID)
}

// resolvePlaybackViaLegacyScene 是 PLAYER 签名打 multi 场景段口的
// 通道（preload/default/detail）：73932 画像、明文 device_level=1
// 混合体、极简头、A 主机。与 multiV2 的 branch-0 密集签名形状
// 不同，发放相位独立。
func (c *Client) resolvePlaybackViaLegacyScene(ctx context.Context, p *DeviceProfile, episodeID, scene string) (*model.Playback, error) {
	body, err := json.Marshal(map[string]any{
		"biz_param": map[string]any{
			"detail_page_version": nil, "device_level": 1, "disable_digg_stat": false,
			"need_all_video_definition": false, "need_mp4_align": false,
			"use_os_player": false, "use_server_dns": false, "video_platform": 1024,
		},
		"mixed_video_id_map": map[string][]string{c.mixedKeyFor(episodeID): {episodeID}},
	})
	if err != nil {
		return nil, err
	}
	pairs := protocol.DeviceQueryPairs(c.identity(p))
	for i := range pairs {
		switch pairs[i][0] {
		case "version_code", "manifest_version_code", "update_version_code", "pv_player":
			pairs[i][1] = protocol.TabVersionCode
		case "version_name":
			pairs[i][1] = protocol.TabVersionName
		}
	}
	d := c.deviceOf(p)
	v5id := sign.V5Identity{DeviceID: p.DeviceID, VersionName: protocol.TabVersionName, Channel: d.Channel, OSVersion: d.OSVersion, DeviceType: d.Model}
	path := "/novel/player/multi_video_model/" + scene + "/v1/"
	rawQuery, headers := sign.SignPlaybackPOST(path, pairs, c.clock().UnixMilli(), v5id, body, nil)
	headers["User-Agent"] = protocol.UserAgentFor(d, protocol.TabVersionCode)
	headers["cpu_abi"] = "arm64-v8a"
	headers["x-tt-dt"] = p.DeviceToken // 官方口径：真实 device_token，全通道统一（签名头恒空在此覆盖）
	raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+path+"?"+rawQuery, headers, body)
	if err != nil {
		return nil, err
	}
	return finishMultiPlayback(raw, episodeID)
}
