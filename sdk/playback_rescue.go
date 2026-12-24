package sdk

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// 前台取址救援（ep131/147 手机实报）：旧编排只有全 ByteVC2
// 才走备用身份，空发放只在主身份上轮换一次 + 同身份 unidbg
// 重签；手机出口/呈现把主身份与轮换身份都判空时，救援到此
// 为止，界面只剩通用「操作失败」。hongguoTV 的结构差异正在
// 这里：本地完整失败后自动换算法（unidbg → frida 异身份），
// 坏模型即时淘汰，所以同一手机它能播、我们卡死。
//
// 本文件把救援收口成显式阶段表，前台（播放/下载，非投机）
// 主链失败后按序补试尚未试过的异身份/异签名路径：
//   - alt：持久化备用身份（独立 OAID/klink，主身份不轮换）；
//   - unidbg：同身份远程重签（本地锚点空发放时主链已试，
//     只在全 ByteVC2 被跳过、或 frida 锚点时补）；
//   - frida：服务自带异身份（本地/unidbg 锚点时补）。
//
// 投机取址永不进救援（预加载不注册、不打远程服务）；内容
// 下架/参数/验证/认证等换身份也救不了的错误不进救援，避免
// 无谓延迟与注册压力。

const (
	playbackRescueFridaTimeout  = 25 * time.Second
	playbackRescueUnidbgTimeout = 25 * time.Second
)

// playbackRescueEligible 报告主链失败是否值得换身份/换签名
// 再救：空发放、全 ByteVC2、限流、传输、签名被拒、签名服务
// 不可用、服务端 5xx 都可能只对当前身份/签名/出口成立；
// 内容不存在、参数错误、验证码、认证要求与上下文取消换
// 身份也救不了，直接如实返回。
func playbackRescueEligible(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) ||
		errors.Is(err, ErrContentUnavailable) ||
		errors.Is(err, ErrParamInvalid) ||
		errors.Is(err, ErrChallengeRequired) ||
		errors.Is(err, ErrAuthenticationRequired) ||
		errors.Is(err, ErrEndOfList) ||
		errors.Is(err, ErrAlbumUnavailable) ||
		errors.Is(err, ErrInvalidOptions) {
		return false
	}
	if isEmptyIssuanceError(err) ||
		errors.Is(err, ErrNoPlayableStream) ||
		errors.Is(err, ErrAnonymousLimited) ||
		errors.Is(err, ErrRateLimited) ||
		errors.Is(err, ErrTransport) ||
		errors.Is(err, ErrSignatureRejected) ||
		errors.Is(err, ErrSignerUnavailable) ||
		errors.Is(err, ErrDeviceRejected) ||
		errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.HTTPStatus == 0 || apiErr.HTTPStatus == 429 || apiErr.HTTPStatus >= 500
	}
	var codeErr *CodeError
	if errors.As(err, &codeErr) {
		return codeErr.Kind == protocol.KindRateLimited
	}
	// 未分类错误（解析形态漂移等）：主链已完整失败，换异身份
	// 一试的成本远低于直接把一集判死；阶段有超时与预算封顶。
	return true
}

// playbackErrorKind 把取址错误归成诊断日志里的短分类。手机
// 侧此前只有通用文案，无法区分空发放/全 ByteVC2/签名/传输；
// 链日志与救援日志统一带 kind，导出后可直接判读。
func playbackErrorKind(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, ErrNoPlayableStream):
		return "bytevc2-only"
	case isEmptyIssuanceError(err), errors.Is(err, ErrAnonymousLimited):
		return "empty"
	case errors.Is(err, ErrDeviceRejected):
		return "device-rejected"
	case errors.Is(err, ErrRateLimited):
		return "rate-limited"
	case errors.Is(err, ErrSignatureRejected):
		return "signature-rejected"
	case errors.Is(err, ErrSignerUnavailable):
		return "signer-unavailable"
	case errors.Is(err, ErrTransport):
		return "transport"
	case errors.Is(err, ErrContentUnavailable):
		return "content-unavailable"
	case errors.Is(err, ErrParamInvalid):
		return "param-invalid"
	case errors.Is(err, ErrChallengeRequired):
		return "challenge"
	case errors.Is(err, ErrAuthenticationRequired):
		return "auth-required"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return "http"
	}
	var codeErr *CodeError
	if errors.As(err, &codeErr) {
		return "code-" + codeErr.Kind.String()
	}
	return "error"
}

var playbackLogURLPattern = regexp.MustCompile(`https?://\S+`)

// safePlaybackErrorForLog 把错误文本压成可导出的一行：去掉
// URL（可能带签名 query）、换行与超长尾巴。诊断日志要能
// 直接发给开发者看，绝不带流地址/签名材料。
func safePlaybackErrorForLog(err error) string {
	if err == nil {
		return ""
	}
	msg := playbackLogURLPattern.ReplaceAllString(err.Error(), "<url>")
	msg = strings.Join(strings.Fields(msg), " ")
	if len(msg) > 180 {
		msg = msg[:180]
	}
	return msg
}

type playbackRescueStage struct {
	name string
	run  func() (*model.Playback, error)
}

// runPlaybackRescueStages 顺序执行救援阶段，任一拿到可播
// 模型即停；每阶段的成败与错误分类都进诊断日志。全部失败
// 返回 (nil, 原始错误)：救援错误只进日志，不掩盖主链结论，
// 界面文案与身份异常计数仍按主链口径。
func (c *Client) runPlaybackRescueStages(ctx context.Context, episodeID string, cause error, stages []playbackRescueStage) (*model.Playback, error) {
	for _, stage := range stages {
		if ctx.Err() != nil {
			break
		}
		start := c.clock()
		pb, err := stage.run()
		if c.logger != nil {
			if pb != nil && pb.HasPlayableStream() {
				c.logger.Printf("playback rescue stage=%s episode=%s result=playable cost_ms=%d",
					stage.name, episodeID, c.clock().Sub(start).Milliseconds())
			} else {
				c.logger.Printf("playback rescue stage=%s episode=%s result=%s cost_ms=%d err=%q",
					stage.name, episodeID, playbackErrorKind(err),
					c.clock().Sub(start).Milliseconds(), safePlaybackErrorForLog(err))
			}
		}
		if pb != nil && pb.HasPlayableStream() {
			c.noteRescuePreference(stage.name)
			return pb, err
		}
	}
	return nil, cause
}

// playbackRescueStages 按锚点方式组装尚未试过的救援阶段。
// altTried/unidbgTried 由调用方按本请求已走路径传入，同一
// 路径绝不重复打（同身份重复整链只给身份加压）。
func (c *Client) playbackRescueStages(ctx context.Context, episodeID string, opts PlaybackOptions, cause error, altTried, unidbgTried, fridaTried bool) []playbackRescueStage {
	var stages []playbackRescueStage
	// 备用身份救援尊重自动轮换开关：关闭时不自动注册备用
	// 候选（全 ByteVC2 既有救援除外，它不换主身份且用户关
	// 轮换时仍需可播流）。整链混合失败（多通道空发放 + 个别
	// 明确错误）最终错误可能只剩明确错误，仍值得异身份一试：
	// 注册只补一台候选且有小时账本封顶。
	altWorth := errors.Is(cause, ErrNoPlayableStream) || c.autoRotate.Load()
	if !altTried && altWorth {
		stages = append(stages, playbackRescueStage{
			name: "alt-identity",
			run: func() (*model.Playback, error) {
				return c.resolveViaPlaybackAlt(ctx, episodeID, opts, cause)
			},
		})
	}
	if !unidbgTried {
		stages = append(stages, playbackRescueStage{
			name: "unidbg",
			run: func() (*model.Playback, error) {
				stageCtx, cancel := context.WithTimeout(ctx, playbackRescueUnidbgTimeout)
				defer cancel()
				return c.resolvePlaybackChain(stageCtx, episodeID, SigningModeUnidbg, opts)
			},
		})
	}
	if c.signingMode() != SigningModeFrida && !fridaTried {
		stages = append(stages, playbackRescueStage{
			name: "frida",
			run: func() (*model.Playback, error) {
				stageCtx, cancel := context.WithTimeout(ctx, playbackRescueFridaTimeout)
				defer cancel()
				// 直打 frida 异身份取址，不走 resolvePlaybackChain
				// 的 frida 分支——那条链远程失败后还会回落本地
				// 整链，主身份刚完整失败过，不重复打。
				return c.resolvePlaybackViaRemoteMode(stageCtx, episodeID, SigningModeFrida)
			},
		})
	}
	return stages
}

const (
	rescuePrefNone  = 0
	rescuePrefAlt   = 1
	rescuePrefFrida = 2
	// rescuePrefTTL 是救援直达记忆有效期：覆盖一轮连播/下载
	// 批量窗口，过期后重新实测主链，不长期绕开本地身份。
	rescuePrefTTL = 10 * time.Minute
)

// noteRescuePreference 记录救援成功路径供后续前台取址直达。
func (c *Client) noteRescuePreference(stage string) {
	var pref int32
	switch stage {
	case "alt-identity":
		pref = rescuePrefAlt
	case "frida":
		pref = rescuePrefFrida
	default:
		return
	}
	c.rescuePref.Store(pref)
	c.rescuePrefGen.Store(c.identityGeneration())
	c.rescuePrefUntilMs.Store(c.clock().Add(rescuePrefTTL).UnixMilli())
}

// rescuePreference 返回仍有效的救援直达偏好；身份代际已变
// （轮换/重置）或过期即清记返回 none。
func (c *Client) rescuePreference() int32 {
	pref := c.rescuePref.Load()
	if pref == rescuePrefNone {
		return rescuePrefNone
	}
	if c.rescuePrefGen.Load() != c.identityGeneration() ||
		c.clock().UnixMilli() > c.rescuePrefUntilMs.Load() {
		c.clearRescuePreference()
		return rescuePrefNone
	}
	return pref
}

func (c *Client) clearRescuePreference() {
	c.rescuePref.Store(rescuePrefNone)
	c.rescuePrefUntilMs.Store(0)
}

// tryRescuePreference 前台取址先直达近期救援成功路径。
// 返回 (模型, 错误, 已试阶段名)：试过且失败时调用方落回
// 完整编排，且救援阶段不再重复同一路径。
func (c *Client) tryRescuePreference(ctx context.Context, episodeID string, opts PlaybackOptions) (*model.Playback, error, string) {
	pref := c.rescuePreference()
	if pref == rescuePrefNone {
		return nil, nil, ""
	}
	// 锚点已是 frida 时主链本身就是 frida，不直达绕行。
	if pref == rescuePrefFrida && c.signingMode() == SigningModeFrida {
		return nil, nil, ""
	}
	var stage playbackRescueStage
	switch pref {
	case rescuePrefAlt:
		stage = playbackRescueStage{name: "alt-identity", run: func() (*model.Playback, error) {
			return c.resolveViaPlaybackAlt(ctx, episodeID, opts, ErrAnonymousLimited)
		}}
	case rescuePrefFrida:
		stage = playbackRescueStage{name: "frida", run: func() (*model.Playback, error) {
			stageCtx, cancel := context.WithTimeout(ctx, playbackRescueFridaTimeout)
			defer cancel()
			return c.resolvePlaybackViaRemoteMode(stageCtx, episodeID, SigningModeFrida)
		}}
	default:
		return nil, nil, ""
	}
	if c.logger != nil {
		c.logger.Printf("playback rescue preference episode=%s stage=%s", episodeID, stage.name)
	}
	pb, err := c.runPlaybackRescueStages(ctx, episodeID, ErrAnonymousLimited, []playbackRescueStage{stage})
	if pb != nil {
		return pb, err, stage.name
	}
	c.clearRescuePreference()
	return nil, err, stage.name
}
