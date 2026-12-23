package sdk

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/internal/protocol/sign"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// batchChunkSize 是一次 multi 批量请求最多携带的集数。响应按每集
// 约 19KB 估算，20 集约 380KB，仍在单次响应可接受的范围内。
// 预取窗口（current+next N，N<=5）远小于此，一窗一请求。
const batchChunkSize = 20

// 播放模型缓存（官方 model cache 口径）：批量预取与投机取址拿到
// 的模型按集缓存，后续 ResolvePlayback 直接复用、零请求，直到
// 流地址临近过期才续期重取。单集现场取址不写缓存——检测、身份
// 轮换、手动重置后的取址必须实测，不能被旧模型掩盖。
const (
	// playbackModelExpiryMargin 是地址过期前的安全余量：余量内
	// 的模型视为已过期，不再复用。
	playbackModelExpiryMargin = 60 * time.Second
	// playbackModelRenewWindow 是批量续期窗口：缓存模型剩余
	// 有效期进入此窗口时，批量调用主动重取续期（失败则继续用
	// 旧模型直到余量线），不在切集瞬间才发现地址已死。
	playbackModelRenewWindow = 5 * time.Minute
	// playbackModelDefaultTTL 是模型未带 ExpiresAt 时的缓存时长。
	// 官方引擎层 VideoModelCache 无模型有效期时 3600s（深逆
	// 实证），对齐到 1h：10min 会造成官方不会有的重取打身份。
	playbackModelDefaultTTL = time.Hour
	// playbackModelMaxTTL 封顶单份模型的缓存时长：地址有效期
	// 再长也定期续期，避免长期复用同一批 CDN 地址。
	playbackModelMaxTTL = 2 * time.Hour
	// playbackModelCacheCap 是每客户端缓存集数上限（预取窗口
	// 滚动淘汰最旧）。
	playbackModelCacheCap = 256
)

type playbackModelEntry struct {
	pb         *model.Playback
	storedAt   time.Time
	validUntil time.Time
}

type playbackModelCache struct {
	mu      sync.Mutex
	entries map[string]playbackModelEntry
}

// playbackModelCaches 按客户端持有模型缓存。缓存状态不进 Client
// 结构体（身份/注册切片维护 client.go），以指针为键的包级表
// 隔离各客户端；条目数有上限，客户端废弃后残留至多 cap 份模型。
var playbackModelCaches sync.Map // *Client -> *playbackModelCache

func (c *Client) modelCache() *playbackModelCache {
	if v, ok := playbackModelCaches.Load(c); ok {
		return v.(*playbackModelCache)
	}
	fresh := &playbackModelCache{entries: map[string]playbackModelEntry{}}
	v, _ := playbackModelCaches.LoadOrStore(c, fresh)
	return v.(*playbackModelCache)
}

func clonePlaybackModel(pb *model.Playback) *model.Playback {
	if pb == nil {
		return nil
	}
	out := *pb
	if pb.Streams != nil {
		out.Streams = append([]model.Stream(nil), pb.Streams...)
		for i := range out.Streams {
			// BackupURLs 是切片：只拷 Streams 会与缓存/调用方
			// 共享底层数组，改一处串一处，必须逐流深拷贝。
			if out.Streams[i].BackupURLs != nil {
				out.Streams[i].BackupURLs = append([]string(nil), out.Streams[i].BackupURLs...)
			}
		}
	}
	return &out
}

// clearPlaybackModelCache 清空模型缓存（换身份时调用，见
// reset.go）：旧身份取到的地址不带进新身份，重置/轮换后的
// 取址必须实测，不能被旧模型掩盖。
func (c *Client) clearPlaybackModelCache() {
	cache := c.modelCache()
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.entries = map[string]playbackModelEntry{}
}

// playbackModelErr 是缓存命中时与现场取址一致的伴随错误：加密
// 模型带 ErrDRMProtected，其余为 nil。
func playbackModelErr(pb *model.Playback) error {
	if pb != nil && pb.Protected {
		return ErrDRMProtected
	}
	return nil
}

// storePlaybackModel 把一份预取/投机/刷新模型写入缓存。地址已在
// 过期余量内的模型不存（存了也立刻失效，只会掩盖重取）。
func (c *Client) storePlaybackModel(episodeID string, pb *model.Playback) {
	if episodeID == "" || pb == nil || !pb.HasPlayableStream() {
		// 全 bvc2 模型不进缓存：缓存命中会短路整链重取，
		// 把一集锁死在无可播流（44/45 集清播放缓存重试仍
		// 失败即此形态）。
		return
	}
	now := c.clock()
	validUntil := now.Add(playbackModelDefaultTTL)
	if pb.ExpiresAt > 0 {
		validUntil = time.Unix(pb.ExpiresAt, 0).Add(-playbackModelExpiryMargin)
		if cap := now.Add(playbackModelMaxTTL); validUntil.After(cap) {
			validUntil = cap
		}
	}
	if !validUntil.After(now) {
		return
	}
	cache := c.modelCache()
	cache.mu.Lock()
	defer cache.mu.Unlock()
	for id, e := range cache.entries {
		if !e.validUntil.After(now) {
			delete(cache.entries, id)
		}
	}
	if _, exists := cache.entries[episodeID]; !exists && len(cache.entries) >= playbackModelCacheCap {
		var oldestID string
		var oldest time.Time
		for id, e := range cache.entries {
			if oldestID == "" || e.storedAt.Before(oldest) {
				oldestID, oldest = id, e.storedAt
			}
		}
		delete(cache.entries, oldestID)
	}
	cache.entries[episodeID] = playbackModelEntry{pb: clonePlaybackModel(pb), storedAt: now, validUntil: validUntil}
}

// cachedPlaybackModel 返回未过期的缓存模型（副本）；过期即淘汰
// 并返回 nil，调用方现场重取（expiry renew）。
func (c *Client) cachedPlaybackModel(episodeID string) *model.Playback {
	pb, _ := c.cachedPlaybackModelUntil(episodeID)
	return pb
}

// cachedPlaybackModelUntil 同 cachedPlaybackModel，额外返回有效期
// 截止，供批量续期判断是否进入 renew 窗口。
func (c *Client) cachedPlaybackModelUntil(episodeID string) (*model.Playback, time.Time) {
	cache := c.modelCache()
	cache.mu.Lock()
	defer cache.mu.Unlock()
	e, ok := cache.entries[episodeID]
	if !ok {
		return nil, time.Time{}
	}
	if !e.validUntil.After(c.clock()) || !e.pb.HasPlayableStream() {
		// 存量全 bvc2 模型（修复前写入）同样淘汰，现场整链重取。
		delete(cache.entries, episodeID)
		return nil, time.Time{}
	}
	return clonePlaybackModel(e.pb), e.validUntil
}

func (c *Client) evictPlaybackModel(episodeID string) {
	cache := c.modelCache()
	cache.mu.Lock()
	defer cache.mu.Unlock()
	delete(cache.entries, episodeID)
}

// PlaybackWindow 从集单截取预取窗口：当前集 + 后续 next 集
// （官方 multi 批量 current+next 形状）。currentIndex 越界或
// next<0 时按边界收窄；返回新切片，不改入参。
func PlaybackWindow(episodeIDs []string, currentIndex, next int) []string {
	if len(episodeIDs) == 0 || currentIndex >= len(episodeIDs) {
		return nil
	}
	if currentIndex < 0 {
		currentIndex = 0
	}
	if next < 0 {
		next = 0
	}
	end := currentIndex + 1 + next
	if end > len(episodeIDs) {
		end = len(episodeIDs)
	}
	return append([]string(nil), episodeIDs[currentIndex:end]...)
}

// PrefetchPlayback 投机预取一窗分集（current+next）：一次 multi
// 批量请求拿回多集模型写入模型缓存，切集时 ResolvePlayback
// 直接命中。投机语义：单遍、失败即返、永不轮换身份、不逐集
// 整链回退——批量没拿到的集等真正切到时前台取址。已缓存且
// 未进入续期窗口的集不重复请求。
func (c *Client) PrefetchPlayback(ctx context.Context, ids []string) (map[string]*model.Playback, map[string]error) {
	return c.ResolvePlaybackBatchWithOptions(ctx, ids, PlaybackOptions{Speculative: true})
}

// ResolvePlaybackBatch 批量解析多集的播放模型：官方 multi 批量
// 形状，一次请求携带多集（mixed_video_id_map 普通短剧 key "1"，
// 登记过 content_type 的按真实类型分桶），同一统一身份复用、
// 不逐集注册。拿到的模型写入模型缓存，后续单集 ResolvePlayback
// 复用。批量未覆盖的集回退单集 ResolvePlayback 完整通道链。
// 批量通道健康独立记账（channelV5Batch）：一次空发放后 45 秒内
// 跳过批量 POST、直接走单集链，不逐块白试死通道。
func (c *Client) ResolvePlaybackBatch(ctx context.Context, ids []string) (map[string]*model.Playback, map[string]error) {
	return c.ResolvePlaybackBatchWithOptions(ctx, ids, PlaybackOptions{})
}

// ResolvePlaybackBatchWithOptions 是带取址选项的批量解析：
//   - Speculative（预取）：只发批量请求（每块一发），不逐集整链
//     回退、不轮换；未拿到的集以错误返回，等前台取址。
//   - ForDownload：逐集回退透传下载口径。
//   - RefreshModel：绕过模型缓存强制重取并替换。
//
// 未过期缓存直接复用；进入续期窗口（剩余 <5 分钟）的集随本批
// 重取续期，续期失败仍返回旧模型。frida 方式无批量签名协议，
// 逐集单集解析（投机时同样单遍）。
func (c *Client) ResolvePlaybackBatchWithOptions(ctx context.Context, ids []string, opts PlaybackOptions) (map[string]*model.Playback, map[string]error) {
	// 本批结论（批量通道健康、模型缓存写入）绑开始时身份代际：
	// 途中换身份则旧结论不落到新身份上。
	batchGen := c.identityGeneration()
	playbacks := make(map[string]*model.Playback)
	errs := make(map[string]error)
	seen := make(map[string]bool, len(ids))
	uniq := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		uniq = append(uniq, id)
	}
	if len(uniq) == 0 {
		return playbacks, errs
	}
	// 缓存分区：新鲜命中直接用；临近过期进续期名单（旧模型留作
	// 续期失败兜底）；其余待取。
	now := c.clock()
	var need []string
	stale := map[string]*model.Playback{}
	for _, id := range uniq {
		if opts.RefreshModel {
			c.evictPlaybackModel(id)
			need = append(need, id)
			continue
		}
		if pb, until := c.cachedPlaybackModelUntil(id); pb != nil {
			if until.Sub(now) > playbackModelRenewWindow {
				playbacks[id] = pb
				continue
			}
			stale[id] = pb
		}
		need = append(need, id)
	}
	if len(need) == 0 {
		return playbacks, errs
	}
	// settleMissing 收口批量没拿到的集：有旧模型先用旧的；投机
	// 不回退整链（错误如实返回）；非投机逐集完整取址（强制刷新，
	// 不被待续期旧模型短路）。
	settleMissing := func(missing []string, batchErr error) {
		for _, id := range missing {
			if pb, ok := stale[id]; ok {
				playbacks[id] = pb
				continue
			}
			if opts.Speculative {
				if batchErr != nil {
					errs[id] = batchErr
				} else {
					errs[id] = ErrAnonymousLimited
				}
				continue
			}
			fallback := opts
			fallback.RefreshModel = true
			pb, err := c.ResolvePlayback(ctx, id, fallback)
			if pb != nil {
				playbacks[id] = pb
			} else if err != nil {
				errs[id] = err
			} else {
				errs[id] = fmt.Errorf("no playback model for episode %s", id)
			}
		}
	}
	// frida 方式没有批量签名协议：逐集走单集解析（远程身份）。
	if c.effectiveSigningMode() == SigningModeFrida {
		for _, id := range need {
			fallback := opts
			fallback.RefreshModel = true
			pb, err := c.ResolvePlayback(ctx, id, fallback)
			if pb != nil {
				if batchGen == c.identityGeneration() {
					c.storePlaybackModel(id, pb)
				}
				playbacks[id] = pb
			} else if stalePB, ok := stale[id]; ok {
				playbacks[id] = stalePB
			} else if err != nil {
				errs[id] = err
			} else {
				errs[id] = fmt.Errorf("no playback model for episode %s", id)
			}
		}
		return playbacks, errs
	}
	p, idErr := c.playbackIdentity(ctx)
	for start := 0; start < len(need); start += batchChunkSize {
		// 身份跨块复用、不预轮换（发放成功不换身份）。
		end := start + batchChunkSize
		if end > len(need) {
			end = len(need)
		}
		chunk := need[start:end]
		switch {
		case idErr != nil:
			settleMissing(chunk, idErr)
		case c.channels.isDown(channelV5Batch, c.clock()):
			// 批量通道已知不发放：不再白付一次死 POST。投机直接
			// 报空（前台再取），非投机逐集单集链。
			settleMissing(chunk, ErrAnonymousLimited)
		default:
			raw, err := c.resolveBatchMultiRaw(ctx, p, chunk)
			if err != nil {
				// 200 空响应体在 doRaw 里映射为 ErrAnonymousLimited：
				// 批量通道空发放，记 down；其余错误（传输/上下文）
				// 不归咎于通道，只收口本块。
				if errors.Is(err, ErrAnonymousLimited) && batchGen == c.identityGeneration() {
					c.channels.recordEmpty(channelV5Batch, c.clock())
				}
				settleMissing(chunk, err)
				continue
			}
			got, missing, bvc2Only, bvc2Models := parseBatchPlaybackDetailedModels(raw, chunk)
			if batchGen == c.identityGeneration() {
				if len(got) == 0 {
					c.channels.recordEmpty(channelV5Batch, c.clock())
				} else {
					c.channels.recordSuccess(channelV5Batch, c.clock(), c.configPlaybackPath())
				}
			}
			for id, pb := range got {
				if batchGen == c.identityGeneration() {
					c.storePlaybackModel(id, pb)
				}
				playbacks[id] = pb
			}
			settleMissing(missing, nil)
			// 批量只下发全 bvc2 的集：投机预取先走同身份快速
			// 路径（PLAYER dl=4 → fallback_api codec_type=3，
			// 无注册成本），仍失败再走投机单集链换通道重取，
			// 否则预加载永远缓存不到可播流、切集才前台补救；
			// 非投机已在 settleMissing 里整链重取（含快速路径
			// 与备用身份），不重复。
			if opts.Speculative {
				for _, id := range bvc2Only {
					if _, done := playbacks[id]; done {
						continue
					}
					if c.signingMode() == SigningModeLocal {
						captured := ""
						if m := bvc2Models[id]; m != nil {
							captured = m.FallbackAPI
						}
						if pb, _ := c.resolveBvc2FastPath(ctx, id, captured); pb != nil {
							if batchGen == c.identityGeneration() {
								c.storePlaybackModel(id, pb)
							}
							playbacks[id] = pb
							delete(errs, id)
							continue
						}
					}
					pb, err := c.ResolvePlayback(ctx, id, PlaybackOptions{Speculative: true, RefreshModel: true})
					if pb != nil {
						playbacks[id] = pb
						delete(errs, id)
					} else if err != nil {
						errs[id] = err
					}
				}
			}
		}
	}
	return playbacks, errs
}

// resolveBatchMultiRaw 发一次携带多集的官方 multi 批量请求，返回
// 原始响应：与单集 multi 通道同形状（B 主机、gzip 体、branch-0
// 签名、playbackHeaders 含 fresh x-reading-request 与 cpu_abi），
// 只是 mixed_video_id_map 一桶装多集（普通短剧 key "1"）、
// biz_param 官方口径（need_all_video_definition=false、
// detail_page_version=null、device_level 固定 1 防 ByteVC2）。
// 本地与 unidbg 都走它（unidbg 由传输层重签）；此前本地整块
// 跳过批量、逐集整链，是预加载逐集打身份的来源。
func (c *Client) resolveBatchMultiRaw(ctx context.Context, p *DeviceProfile, ids []string) ([]byte, error) {
	body, err := c.mixedPlaybackBody(ids, "", c.deviceOf(p).DeviceLevel())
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
	h["x-tt-dt"] = p.DeviceToken // 官方口径：真实 device_token，全通道统一
	h["Content-Encoding"] = "gzip"
	raw, _, err := c.doRaw(ctx, "POST", c.multiOrigin()+protocol.PathPlaybackMulti+"?"+rawQuery, h, gz)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// resolveBatchV5Raw 是旧批量入口名（注册一致性测试引用），现与
// resolveBatchMultiRaw 同一请求：批量已从退役的 v5 明文端点切到
// 官方 multi 批量形状。
func (c *Client) resolveBatchV5Raw(ctx context.Context, p *DeviceProfile, ids []string) ([]byte, error) {
	return c.resolveBatchMultiRaw(ctx, p, ids)
}

// parseBatchPlayback 把批量响应拆成逐集播放模型：multi 布局
// （data.video_model_data[<episode>]）优先，兼容 v5 分桶/平铺
// 布局（data["1"][<episode>].video_model 等）；缺失或解析失败的
// 集放进 missing，交由调用方收口。
func parseBatchPlayback(raw []byte, ids []string) (map[string]*model.Playback, []string) {
	got, missing, _ := parseBatchPlaybackDetailed(raw, ids)
	return got, missing
}

// parseBatchPlaybackDetailed 同 parseBatchPlayback，额外报告哪些
// missing 集是「批量下发了但全 ByteVC2」（bvc2Only）：这类集换
// 通道重取有机会拿到 bytevc1/hevc，与真空发放分开收口。
func parseBatchPlaybackDetailed(raw []byte, ids []string) (map[string]*model.Playback, []string, []string) {
	got, missing, bvc2Only, _ := parseBatchPlaybackDetailedModels(raw, ids)
	return got, missing, bvc2Only
}

// parseBatchPlaybackDetailedModels 同 parseBatchPlaybackDetailed，
// 额外返回全 bvc2 集的原始模型（取其 fallback_api 走快速
// 路径第二路，模型本身不返回给调用方播放）。
func parseBatchPlaybackDetailedModels(raw []byte, ids []string) (map[string]*model.Playback, []string, []string, map[string]*model.Playback) {
	got := make(map[string]*model.Playback, len(ids))
	bvc2Models := make(map[string]*model.Playback)
	var missing, bvc2Only []string
	for _, id := range ids {
		pb, _ := finishMultiPlayback(raw, id)
		if pb == nil {
			pb, _ = finishMobileV5Playback(raw, id)
		}
		if pb != nil && pb.HasPlayableStream() {
			got[id] = pb
		} else {
			// 全 bvc2 等于批量没拿到：进 missing 走 settleMissing
			// （前台单集整链重取），不存缓存、不直接返回无可播模型。
			missing = append(missing, id)
			if pb != nil {
				bvc2Only = append(bvc2Only, id)
				bvc2Models[id] = pb
			}
		}
	}
	return got, missing, bvc2Only, bvc2Models
}

// parseBatchV5Playback 是旧解析入口名，现走 parseBatchPlayback
// 的双布局解析。
func parseBatchV5Playback(raw []byte, ids []string) (map[string]*model.Playback, []string) {
	return parseBatchPlayback(raw, ids)
}
