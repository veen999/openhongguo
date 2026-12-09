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
		boxCtx, cancel := context.WithTimeout(ctx, localPlayAttemptTimeout)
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
	// 本地这次没拿到：不在播放路径上做多通道复核（旧实现内联复核，
	// 死时段转圈一分多钟还不切远程）。记 45 秒临时判定 + 触发后台
	// 完整复核（确认判定随后覆盖），本次立即切 unidbg 顶上（播放不
	// 出现失败界面）；远程成功后的本地恢复探测见 noteResolveSuccess。
	c.recordLocalProvisionalDown()
	c.confirmLocalOrFlipAsync()
	playback, err = c.resolvePlaybackChain(ctx, episodeID, SigningModeUnidbg, opts)
	if playback != nil {
		c.noteResolveSuccess(SigningModeUnidbg, episodeID)
		return playback, err
	} else if err != nil {
		return nil, err
	}
	return playback, err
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
	// 2026-11-20 实测：平台逐通道开关播放发放——v5 全天空返的
	// 时段里 tab 多集仍在发放（满院亲戚/少夫人3/冒名入仕等均经
	// 此通道拿到 5 档模型）。故 tab 多集紧随 v5，不再排在已退役
	// 的 player/multi 之后白等。
	head := []identityChannel{
		{channelVideoModelV5, c.resolvePlaybackViaVideoModelV5},
		{channelPlayerV1, c.resolvePlaybackViaPlayerV1},
		{channelTabMulti, c.resolvePlaybackViaTabMulti},
	}
	if plan.preferred == channelTabMulti {
		head[0], head[1], head[2] = head[2], head[0], head[1]
	}
	multi := []identityChannel{
		{channelMultiV2, c.resolvePlaybackViaMultiPlayerV2},
		{channelMulti, c.resolvePlaybackViaMultiPlayer},
	}
	if plan.preferred == channelMulti {
		multi[0], multi[1] = multi[1], multi[0]
	}
	// 统一身份只取一次；取不到时身份通道整段跳过，player/tab
	// 自行取身份的通道照常尝试（与旧链行为一致）。
	pb, pbErr := c.playbackIdentity(ctx)
	type chainAttempt struct {
		name string
		fn   func() (*model.Playback, error)
	}
	var chain []chainAttempt
	for _, ch := range head {
		ch := ch
		chain = append(chain, chainAttempt{ch.name, func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return ch.fn(ctx, pb, episodeID)
		}})
	}
	chain = append(chain, chainAttempt{channelPlayer, func() (*model.Playback, error) {
		return c.resolvePlaybackViaPlayer(ctx, episodeID)
	}})
	for _, ch := range multi {
		ch := ch
		chain = append(chain, chainAttempt{ch.name, func() (*model.Playback, error) {
			if pbErr != nil {
				return nil, nil
			}
			return ch.fn(ctx, pb, episodeID)
		}})
	}
	chain = append(chain, chainAttempt{channelTab, func() (*model.Playback, error) {
		return c.resolvePlaybackViaTab(ctx, episodeID)
	}})
	// 下载取址：与注册形状一致的 player 通道提至链首（见
	// PlaybackOptions.ForDownload）。健康计划照常生效——player 在
	// down 窗口内时本轮跳过、整轮无模型时补试，不为下载硬打已知
	// 空发放的通道；其余通道相对顺序不变，发放相位翻转时仍有兜底。
	if opts.ForDownload {
		for i, a := range chain {
			if a.name == channelPlayer && i > 0 {
				chain = append([]chainAttempt{a}, append(chain[:i:i], chain[i+1:]...)...)
				break
			}
		}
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

// identityChannel 是走统一身份的一条取址通道：健康记账用的通道名与
// 通道实现。
type identityChannel struct {
	name string
	fn   func(context.Context, *DeviceProfile, string) (*model.Playback, error)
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
// 殿后。空响应/传输错误换下一台，业务码错误不换（与主机无关）。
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
