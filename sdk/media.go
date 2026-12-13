package sdk

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/beilunyang/openhongguo/internal/drm"
	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/internal/protocol/sign"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// readingRequestTicket is this process's x-reading-request value: the
// shipped client's response-integrity interceptor (SecurityHelper)
// stamps every RPC request with "<process start millis>-<random int>"
// and the server echoes it in x-reading-response. One value per
// process, generated once.
var readingRequestTicket = func() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	n := int64(int32(binary.BigEndian.Uint32(b[:])))
	if n < 0 {
		n = -n
	}
	return fmt.Sprintf("%d-%d", time.Now().UnixMilli(), n)
}()

// PlaybackOptions 预留给码流规格或接口的选择。
// 第二阶段按服务端下发的原样解析模型，由调用方挑选流。
type PlaybackOptions struct {
	// ForDownload 表示这次取址是为下载传输拿链接：取址链把与注册
	// 形状一致的 player 通道提到链首。统一身份是目录形状注册的，
	// videomodelv5 等 overlay 通道对它长期空返（每集白烧数秒才轮到
	// player），且 overlay 通道发放的链接在 CDN 侧配额更紧、易撞
	// 突发限速；player 通道按目录画像原样呈现，发放快、链接等级
	// 与身份一致。播放取址不设此项，链序不变。
	ForDownload bool `json:"for_download,omitempty"`
}

// ResolvePlayback 加载一集的播放模型：各清晰度的地址、编码和码率。
//
// 请求就是官方客户端发出的、带签名的 video_model 调用。
// 响应是客户端的 TTVideoEngine 模型。受保护的模型会和 ErrDRMProtected
// 一起返回；把它传给 ContentKey 取得密钥。
// 模型携带的是包装后的密钥材料（Playback.KeyMaterial），从不包含内容密钥本身、
// 分片校验数据或解密后的媒体。
func (c *Client) ResolvePlayback(ctx context.Context, episodeID string, opts PlaybackOptions) (*model.Playback, error) {
	playback, err := c.resolvePlaybackOnce(ctx, episodeID, opts)
	if playback != nil {
		c.noteIdentitySuccess(ctx, "playback_empty", "device_rejected")
		return playback, err
	}
	// 整轮播放全空只累计身份异常、达到阈值提示用户手动重置；
	// 绝不自动换身份。frida 方式用的是服务方身份，其失败不
	// 归咎于本机统一身份。
	if c.signingMode() != SigningModeFrida {
		if kind, definitive, counts := classifyIdentityFailure(err, identityPolicyPlayback); counts {
			if c.noteIdentityFailure(ctx, kind, definitive) {
				return nil, &manualResetRecommendedError{err: err}
			}
		}
	}
	return playback, err
}

func (c *Client) resolvePlaybackOnce(ctx context.Context, episodeID string, opts PlaybackOptions) (*model.Playback, error) {
	// 锚点不是本地（用户选了远程）：按生效方式直跑全链，无策略层。
	if c.signingMode() != SigningModeLocal {
		mode := c.effectiveSigningMode()
		playback, err := c.resolvePlaybackChain(ctx, episodeID, mode, opts)
		if playback != nil {
			c.noteResolveSuccess(mode, episodeID)
		}
		return playback, err
	}
	// 锚点本地 + 判定「确认不可用」未过期：本地零等待，本次直接走
	// unidbg（生效方式已由 recordLocalVerdict 同步为 unidbg，传输层
	// 据此重签）。unidbg 也失败时判定可能已失真，限时补试本地一遍。
	if verdict, fresh := c.localVerdictFresh(); fresh && verdict == localVerdictDown {
		playback, err := c.resolvePlaybackChain(ctx, episodeID, SigningModeUnidbg, opts)
		if playback != nil {
			c.noteResolveSuccess(SigningModeUnidbg, episodeID)
			return playback, err
		}
		// 本地重试必须绕过传输层重签：生效方式此刻是 unidbg，不
		// 绕过的话「本地」请求会被远程签名顶替，测的根本不是本地。
		boxCtx, cancel := context.WithTimeout(withResignBypass(ctx), localPlayAttemptTimeout)
		playback, err = c.resolvePlaybackChain(boxCtx, episodeID, SigningModeLocal, opts)
		cancel()
		if playback != nil {
			c.noteResolveSuccess(SigningModeLocal, episodeID)
		}
		return playback, err
	}
	// 判定「可用」：本地全链（不限时，可用判定下通道应快速发放）。
	// 判定未知/过期：本地限时一试——死时段全链长尾被 20 秒封顶，
	// 试用期等慢恢复不在播放路径上等，交给后台复核养判定。
	verdict, fresh := c.localVerdictFresh()
	playCtx := ctx
	var cancel context.CancelFunc
	if !fresh || verdict != localVerdictAlive {
		playCtx, cancel = context.WithTimeout(ctx, localPlayAttemptTimeout)
	}
	playback, err := c.resolvePlaybackChain(playCtx, episodeID, SigningModeLocal, opts)
	if cancel != nil {
		cancel()
	}
	if playback != nil {
		c.noteResolveSuccess(SigningModeLocal, episodeID)
		return playback, err
	}
	// 身份被确定拒绝时 unidbg 与本地共用同一匿名身份，换签名救不
	// 了，再跑一遍远程整链只是给身份加压：直接上抛，由身份守卫
	// 累计并引导用户手动重置，不误标「本地算法不可用」。
	if errors.Is(err, ErrDeviceRejected) {
		return nil, err
	}
	// 本地这次没拿到：本地重试优先、远程只兜底（2026-12-13 用户
	// 裁定）。unidbg 与本地共用同一匿名身份，身份限发时远程一样
	// 空返、只多打一轮整链给身份加压，救不了最常见的失败；它真
	// 能救的只有本地签名/通道问题。所以先隔几秒重试本地一次
	// （抖动与短限发大多这步就过），重试仍失败才让 unidbg 顶一
	// 次。临时判定与生效方式翻转带迟滞：单轮（重试+兜底都走完
	// 仍算一轮）本地失败远程成功只静默顶上、不翻转不弹窗，连
	// 续两轮才落临时判定正式切远程——旧实现一次抖动就弹「本地
	// 计算不可用」、恢复探测探活后又弹「已恢复」，本地其实一直
	// 没坏（2026-12-13 用户实报误报）。双失败不翻转、不毒化判
	// 定，只触发后台完整复核（冷却门控）定判定；本地成功清零
	// 连击（noteResolveSuccess）。不在播放路径上做多通道复核。
	localErr := err
	if ctx.Err() != nil {
		return nil, localErr
	}
	if waitErr := sleepContext(ctx, localRetryDelay); waitErr != nil {
		return nil, localErr
	}
	retryCtx, retryCancel := context.WithTimeout(ctx, localPlayAttemptTimeout)
	playback, err = c.resolvePlaybackChain(retryCtx, episodeID, SigningModeLocal, opts)
	retryCancel()
	if playback != nil {
		c.noteResolveSuccess(SigningModeLocal, episodeID)
		return playback, err
	}
	if errors.Is(err, ErrDeviceRejected) {
		return nil, err
	}
	localErr = err
	if ctx.Err() != nil {
		return nil, localErr
	}
	// 传输层重签按生效方式判定：远程兜底期间临时切生效方式。
	oldEff := c.effSignMode.Swap(SigningModeUnidbg)
	playback, err = c.resolvePlaybackChain(ctx, episodeID, SigningModeUnidbg, opts)
	if playback != nil {
		if c.localFailCount.Add(1) >= 2 {
			c.recordLocalProvisionalDown()
			c.confirmLocalOrFlipAsync()
		} else {
			c.effSignMode.Store(oldEff)
			// 试用期身份本地空返是常态：后台复核间隔复探等它养过
			// 试用期记可用判定，这条不算抖动误报，照常触发。
			if age := c.playbackIdentityAge(); age >= 0 && age < c.probationWindow {
				c.confirmLocalOrFlipAsync()
			}
		}
		c.noteResolveSuccess(SigningModeUnidbg, episodeID)
		return playback, err
	}
	c.effSignMode.Store(oldEff)
	c.confirmLocalOrFlipAsync()
	if err != nil {
		return nil, err
	}
	return nil, localErr
}

// resolvePlaybackChain 按给定计算方式跑一遍完整取址链：远程方式先行
// 远程签名取址、本地全链兜底；本地方式只跑本地全链。整条链
// 共用同一台持久化统一身份：通道全空只换路由/记健康，绝不
// 丢弃身份、绝不重新注册；是否重置由用户决定。
func (c *Client) resolvePlaybackChain(ctx context.Context, episodeID string, mode int32, opts PlaybackOptions) (*model.Playback, error) {
	if !validID(episodeID) {
		return nil, fmt.Errorf("invalid episode ID")
	}
	// frida 方式（服务自带身份）先走远程签名取址（见 remote_sign.go）：
	// 取到模型即返回；远程失败先记下原因，本地链照常兜底，本地也
	// 失败时把远程的失败原因报给用户（他选的方式出了什么问题）。
	// unidbg 方式不在这里分流：它由传输层对本链的播放请求统一重签
	// （见 resign_transport.go），链本身与本地完全一致。
	var remoteErr error
	if mode == SigningModeFrida {
		if playback, err := c.resolvePlaybackViaRemoteMode(ctx, episodeID, mode); playback != nil {
			return playback, err
		} else if err != nil {
			remoteErr = err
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
	}
	type chainAttempt struct {
		name string
		fn   func() (*model.Playback, error)
	}
	chain := make([]chainAttempt, 0, len(order))
	for _, name := range order {
		chain = append(chain, chainAttempt{name, attempts[name]})
	}
	attempted := map[string]bool{}
	var lastErr error
	attempt := func(a chainAttempt) (*model.Playback, error) {
		attempted[a.name] = true
		playback, err := c.attemptPlaybackChannel(ctx, a.name, a.fn)
		if playback == nil && err != nil {
			lastErr = err
		}
		return playback, err
	}
	for _, a := range chain {
		if !plan.attempt(a.name) {
			continue
		}
		if playback, err := attempt(a); playback != nil {
			return playback, err
		}
	}
	// 补试被健康计划跳过的通道；上下文已结束时不再发请求。
	if ctx.Err() == nil {
		for _, a := range chain {
			if attempted[a.name] {
				continue
			}
			if playback, err := attempt(a); playback != nil {
				return playback, err
			}
		}
	}
	if remoteErr != nil {
		return nil, remoteErr
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, ErrAnonymousLimited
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

// resolveChainOrder 定一轮取址的通道顺序。状态机（动态，逐轮
// 按快照计算；成功/失败的记录见 channel_health.go）：
//
//  1. 有效首选（最近成功通道）排最前面，压过 AB 配置、注册
//     形状序与下载 player 置前——成功的一定排最前。首选在
//     每次成功时立即记录并持久化，跨重启、跨播放/下载/检测
//     共用同一首选。
//  2. 例外一：AB 配置在首选记录之后变化（configPath 与
//     preferredConfig 均非空且不同）时，AB 置前重新生效一轮；
//     该轮成功者按新配置重新记录首选，之后恢复首选最前。
//     首选记录时无配置（preferredConfig 空，含旧档案存量）不
//     视为配置变化，首选保持最前，下一次成功补记配置。
//  3. 例外二：目录形状身份的首选是 videoModelV5（统一前存量，
//     画像不一致）时首选无效，绝不置前；调用方先
//     dropPersonaPreferred 清除，下一次成功重新记录。
//  4. 无有效首选时：AB 配置播放路径置前（V1 → playerV1，
//     V2 · dr_scene → multiV2）；配置缺失落注册形状序（目录
//     形状一致通道在前、videoModelV5 殿后；富形状存量经典序
//     v5 在前）；下载取址在此层把 player 置前。
//
// 首选空发放时 recordEmpty 立即撤销首选并标 down 45 秒：本轮
// 链按快照继续向下、新成功者接任；下一轮无首选落到 AB/形状
// 序，不留死首选。down 通道常规位置跳过、整轮全灭补试一次，
// 首选已撤销故不会被跳过逻辑误伤或同轮重复试。
func resolveChainOrder(registration, preferred, preferredConfig, configPath string, forDownload bool) []string {
	var order []string
	if catalogShapeRegistration(registration) {
		order = []string{channelPlayer, channelPlayerV1, channelTabMulti, channelMultiV2, channelMulti, channelTab, channelVideoModelV5}
	} else {
		order = []string{channelVideoModelV5, channelPlayerV1, channelTabMulti, channelPlayer, channelMultiV2, channelMulti, channelTab}
	}
	moveFront := func(name string) {
		for i, n := range order {
			if n == name && i > 0 {
				order = append([]string{name}, append(order[:i:i], order[i+1:]...)...)
				return
			}
		}
	}
	configFront := func() {
		switch configPath {
		case "V1":
			moveFront(channelPlayerV1)
		case "V2 · dr_scene":
			moveFront(channelMultiV2)
		}
	}
	preferredValid := preferred != "" &&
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
		moveFront(preferred)
		return order
	}
	if forDownload {
		moveFront(channelPlayer)
	}
	configFront()
	return order
}

// attemptPlaybackChannel 执行一次通道尝试并把结果记进通道健康跟踪。
func (c *Client) attemptPlaybackChannel(ctx context.Context, name string, attempt func() (*model.Playback, error)) (*model.Playback, error) {
	playback, err := attempt()
	c.noteChannelOutcome(ctx, name, playback, err)
	return playback, err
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
	rawQuery, headers := sign.SignPlaybackV5Sparse(protocol.PlaybackV5SparsePairs(p.DeviceID, p.InstallID, p.CDID), c.clock().UnixMilli(), id, body, nil)
	h := make(map[string]string, len(headers)+3)
	for k, v := range headers {
		h[k] = v
	}
	h["User-Agent"] = protocol.PlaybackV5SparseUserAgent
	h["Accept"] = "application/json"
	h["Content-Encoding"] = "gzip"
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
	body, err := protocol.PlaybackV5Body(episodeID)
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
	rawBody, err := protocol.PlaybackV041003Body(episodeID)
	if err != nil {
		return nil, err
	}
	body, err := gzipBytes(rawBody)
	if err != nil {
		return nil, err
	}
	d := c.deviceOf(p)
	v5id := sign.V5Identity{DeviceID: p.DeviceID, VersionName: protocol.PlaybackV041003VersionName, Channel: d.Channel, OSVersion: d.OSVersion, DeviceType: d.Model}
	rawQuery, headers, ok := sign.SignPlaybackV5InPlace(protocol.PlaybackV041003Pairs(c.identity(p)), c.clock().UnixMilli(), v5id, body, nil)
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
	h["Content-Encoding"] = "gzip"
	raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+protocol.PathPlaybackMobileV5+"?"+rawQuery, h, body)
	if err != nil {
		return nil, err
	}
	return finishMobileV5Playback(raw, episodeID)
}

// finishMobileV5Playback parses a v5-channel response: the model sits
// under data[<content type>][<episode>].video_model (an object or a
// JSON string), keyed 1004 for regular series and 1001 for PUGC
// episodes; some responses flatten the id map directly under data.
func finishMobileV5Playback(raw []byte, episodeID string) (*model.Playback, error) {
	var probe struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, err
	}
	entries := probe.Data
	for _, key := range []string{"1004", "1001"} {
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
// cookie, no lc / x-reading-request, no bdturing placeholder).
func playbackHeaders(signHeaders map[string]string, device model.Device, versionCode string) map[string]string {
	h := make(map[string]string, len(signHeaders)+3)
	for k, v := range signHeaders {
		h[k] = v
	}
	h["User-Agent"] = protocol.UserAgentCronet(device, versionCode)
	h["x-ss-dp"] = protocol.AID
	h["x-reading-request"] = readingRequestTicket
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

// resolvePlaybackViaMultiPlayer fetches the playback model through
// POST /novel/player/multi_video_model/v1/ on the B host: the seriessdk
// batch request (one episode), gzipped, signed on the medusa branch the
// channel accepts (branch 0), under the PlaybackVersion profile,
// presented by the unified identity p.
func (c *Client) resolvePlaybackViaMultiPlayer(ctx context.Context, p *DeviceProfile, episodeID string) (*model.Playback, error) {
	body, err := protocol.MultiPlaybackBody(episodeID)
	if err != nil {
		return nil, err
	}
	gz, err := gzipBytes(body)
	if err != nil {
		return nil, err
	}
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignPOSTBranch(protocol.PathPlaybackMulti, protocol.PlaybackMultiPairs(c.identity(p)), ticket, p.DeviceID, protocol.PlaybackVersionName, gz, nil, 0)
	h := playbackHeaders(headers, c.deviceOf(p), protocol.PlaybackVersionCode)
	if p.DeviceToken != "" {
		h["x-tt-dt"] = p.DeviceToken
	}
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
	// 场景段由上游 AB 配置驱动（video_player_api_dr_scene）：
	// 命中实验走 dr_scene 场景，未命中维持 default——与官方客户
	// 端读取点语义一致（键缺失 = 默认 enable:false）。
	scene := "default"
	if c.drSceneEnabled() {
		scene = "dr_scene"
	}
	body, err := protocol.MultiPlaybackBodyV2(episodeID, scene)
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
	h := playbackHeaders(headers, c.deviceOf(p), protocol.PlaybackVersionCode)
	if p.DeviceToken != "" {
		h["x-tt-dt"] = p.DeviceToken
	}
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
	h := playbackHeaders(headers, c.deviceOf(p), protocol.TabVersionCode)
	if p.DeviceToken != "" {
		h["x-tt-dt"] = p.DeviceToken
	}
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
	p, err := c.ensureSearchGuest(ctx)
	if err != nil {
		return nil, err
	}
	body, err := protocol.PlaybackBody(episodeID)
	if err != nil {
		return nil, err
	}
	ticket := c.clock().UnixMilli()
	d := c.deviceOf(p)
	v5id := sign.V5Identity{DeviceID: p.DeviceID, VersionName: protocol.VersionName, Channel: d.Channel, OSVersion: d.OSVersion, DeviceType: d.Model}
	rawQuery, headers := sign.SignPlaybackPOST(protocol.PathPlayback, protocol.DeviceQueryPairs(c.identity(p)), ticket, v5id, body, nil)
	raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+protocol.PathPlayback+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), body)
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
