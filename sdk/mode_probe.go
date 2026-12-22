package sdk

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// probeLocalArrivalGrace 是 unidbg 检测启动前等本地检测到达的
// 窗口：App 三行并行发出（local 在先），但协程/桥接调度可能让
// unidbg 先到 SDK。窗口内本地到达则本地先跑完、unidbg 后跑；
// 窗口内无本地到达（单独测 unidbg）则直接跑，只多等这一窗。
var probeLocalArrivalGrace = 300 * time.Millisecond

// probeOrderGate 串行化本地/unidbg 检测的身份段并保证顺序：
// 本地检测确定性先于 unidbg 完成。两者共用同一匿名身份，此前
// 只靠互斥锁串行、谁先抢到谁先跑，unidbg 先跑会烧掉身份发放
// 预算、让本地行假阴性（且等待时间还吃掉 unidbg 自己的预算）。
// frida 异身份不进门、保持真并行。界面三行仍同时转圈：顺序
// 只约束 SDK 内身份段的执行，不约束行的展示。
type probeOrderGate struct {
	mu          sync.Mutex
	changed     chan struct{} // 状态变化广播：关闭并重建
	localQueued int           // 已到达未完成的本地检测（等待+运行）
	running     bool          // 身份段被占用（本地或 unidbg）
}

var probeOrderGates sync.Map // *Client -> *probeOrderGate

func (c *Client) probeGate() *probeOrderGate {
	if v, ok := probeOrderGates.Load(c); ok {
		return v.(*probeOrderGate)
	}
	fresh := &probeOrderGate{changed: make(chan struct{})}
	v, _ := probeOrderGates.LoadOrStore(c, fresh)
	return v.(*probeOrderGate)
}

func (g *probeOrderGate) broadcastLocked() {
	close(g.changed)
	g.changed = make(chan struct{})
}

// acquireLocal 登记本地检测到达并等身份段空闲后占用。登记即
// 广播：正在等到达窗口的 unidbg 立刻转为等本地完成。
func (g *probeOrderGate) acquireLocal(ctx context.Context) (func(), error) {
	g.mu.Lock()
	g.localQueued++
	g.broadcastLocked()
	for g.running {
		changed := g.changed
		g.mu.Unlock()
		select {
		case <-changed:
		case <-ctx.Done():
			g.mu.Lock()
			g.localQueued--
			g.broadcastLocked()
			g.mu.Unlock()
			return nil, ctx.Err()
		}
		g.mu.Lock()
	}
	g.running = true
	g.mu.Unlock()
	return func() {
		g.mu.Lock()
		g.running = false
		g.localQueued--
		g.broadcastLocked()
		g.mu.Unlock()
	}, nil
}

// acquireUnidbg 等本地检测先完成再占用身份段：先等到达窗口
// （窗口内本地到达则继续等它完成），窗口内无本地且身份段空闲
// 才占用。占用判定与状态检查在同一把锁内完成，本地在窗口后
// 最后一瞬到达也不会被 unidbg 抢先。
func (g *probeOrderGate) acquireUnidbg(ctx context.Context) (func(), error) {
	grace := time.NewTimer(probeLocalArrivalGrace)
	defer grace.Stop()
	graceC := grace.C
	sawLocal := false
	g.mu.Lock()
	for {
		if g.localQueued > 0 {
			sawLocal = true
		}
		if g.localQueued == 0 && !g.running && (graceC == nil || sawLocal) {
			g.running = true
			g.mu.Unlock()
			return func() {
				g.mu.Lock()
				g.running = false
				g.broadcastLocked()
				g.mu.Unlock()
			}, nil
		}
		changed := g.changed
		g.mu.Unlock()
		select {
		case <-changed:
		case <-graceC:
			graceC = nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		g.mu.Lock()
	}
}

// SigningModeProbe 是 ProbeSigningMode 的单次检测结果，供设置页
// 「算法模式」弹层展示：可用性、耗时、最高画质与失败类别。
type SigningModeProbe struct {
	Mode          string `json:"mode"`
	OK            bool   `json:"ok"`
	LatencyMs     int64  `json:"latencyMs"`
	MaxDefinition string `json:"maxDefinition,omitempty"` // 如 "1080P"；失败时为空
	ErrorKind     string `json:"errorKind,omitempty"`     // empty / identity / timeout / unreachable / error
	// Rotated 报告本次检测内是否自动轮换过身份（仅本地行）：
	// 结果是轮换后最终身份的实测，界面如实标注。
	Rotated bool `json:"rotated,omitempty"`
}

// ProbeSigningMode 快速检测一种计算方式「现在能不能取到流」：
// 弹层检测只做快速实测，不做深度确认——深度确认（多通道复核、
// 试用期复探）是后台判定缓存的活，不该让用户盯着弹层等（2026-11-25
// 链路级口径下本地检测跑满 128 秒且确认按钮被检测锁死，用户实测
// 痛斥后改为快速口径）。
//
//   - 本地：直接走正式取址全链（resolvePlaybackChain，与播放
//     同链同序同口径：健康计划、动态首选置前、被跳过通道补试、
//     整链纯空发放立刻零等待重扫一遍），任一出模型即
//     可用，预算 15 秒封顶。检测与播放走同一条路，结论才不
//     假阴性（2026-12-15 实测：player/playerV1 空、tabMulti
//     发放，发放是逐通道间歇相位；只探头部/子集必然误判）。
//     全链空返每通道约 0.3 秒、含重扫仍远在预算内。测到可用
//     记「可用」判定；测不到不下
//     「不可用」结论（可能只是试用期/通道轮换），也不触发后台复
//     核——检测期间后台整链复核与 unidbg 检测并发打同一身份，只
//     会把身份打空、让三种方式一起假阴性（2026-12-13 用户实报检
//     测全行一直转圈）；判定由真实播放失败路径的复核维护。
//   - unidbg：临时把生效方式切到 unidbg，走与本地检测同一条
//     正式全链（传输层重签），测完恢复，预算 20 秒。旧实现死
//     时段单行能转 45 秒——那是旧链序 v5 链首轮换主机时代；
//     现链序一致形状通道在前、空返不轮换，全链含重扫空返约
//     数秒，预算封顶兜底。
//   - frida：走远程真机通道（tab GET 全灭后有服务签名的 POST 播
//     放路由兜底），预算 20 秒。
//
// 三种方式由 App 并行驱动检测（用户 2026-12-13 裁定恢复并行），
// 三行同时转圈；SDK 内顺序保证（probeOrderGate）：本地检测
// 确定性先完成，unidbg 身份段在其后才开始（两者共用同一身份，
// unidbg 先跑会烧发放预算让本地假阴性），frida 异身份真并行。
// 等待顺序的时间不计入各自预算与 LatencyMs（只计实测段）。
// 每种内部走正式全链顺序单发；检测不改锚点、不触发策略层的自动
// 切换，空返不毒化通道健康/首选/判定（withProbeNoPoison）。
func (c *Client) ProbeSigningMode(ctx context.Context, mode string) SigningModeProbe {
	res := SigningModeProbe{Mode: "local"}
	var modeID int32 = SigningModeLocal
	switch mode {
	case "unidbg":
		modeID, res.Mode = SigningModeUnidbg, "unidbg"
	case "frida":
		modeID, res.Mode = SigningModeFrida, "frida"
	}
	// 本地检测快速口径：首选/AB 链首命中即返回，全空至多轮换
	// 1 次、不重扫，预算 15 秒；unidbg/frida 维持 20 秒。
	budget := 8 * time.Second
	switch modeID {
	case SigningModeUnidbg, SigningModeFrida:
		budget = 20 * time.Second
	}
	// 顺序门先于预算：本地先完成、unidbg 后开始（见
	// probeOrderGate），等待不吃预算。frida 异身份不进门。
	if modeID != SigningModeFrida {
		var release func()
		var gateErr error
		if modeID == SigningModeUnidbg {
			release, gateErr = c.probeGate().acquireUnidbg(ctx)
		} else {
			release, gateErr = c.probeGate().acquireLocal(ctx)
		}
		if gateErr != nil {
			res.ErrorKind = probeErrorKind(ctx, modeID, gateErr)
			return res
		}
		defer release()
	}
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	// 检测隔离：取正式身份的内存副本跑链，检测不改正式身份/
	// 首选/判定（hongguoTV 口径）。
	if modeID != SigningModeFrida {
		if formal, err := c.ensureGuest(ctx); err == nil {
			ctx = withProbeProfile(ctx, cloneDeviceProfile(formal))
		}
	}
	start := c.clock()
	var pb *model.Playback
	var err error
	switch modeID {
	case SigningModeFrida:
		pb, err = c.resolvePlaybackViaRemoteMode(withResignBypass(ctx), probeEpisodeID, SigningModeFrida)
	case SigningModeUnidbg:
		// 正式全链（与本地检测同链同序）：上下文强制远程重签，
		// 不改全局生效方式。
		pb, err = c.resolvePlaybackChain(withResignForce(withProbeFast(withProbeNoPoison(ctx))), probeEpisodeID, SigningModeUnidbg, PlaybackOptions{})
	default:
		// 本地检测与播放同编排：全空一轮即自动轮换身份立即
		// 重试（2026-12-16 用户批准），结果为最终身份实测，
		// Rotated 如实标注。unidbg 行不轮换——三行并行时身份
		// 只由本地行动，避免两行抢同一身份互相打空。
		// 快速检测不轮换、不预轮换：首选/AB 链首单发命中即停，
		// 空返才顺序走下一通道，一遍走完即出结果。轮换是播放
		// 路径的深度恢复，不该让检测等注册+整链重跑。
		pb, err = c.resolvePlaybackChain(withProbeFast(withProbeNoPoison(withResignBypass(ctx))), probeEpisodeID, SigningModeLocal, PlaybackOptions{})
	}
	res.LatencyMs = c.clock().Sub(start).Milliseconds()
	if pb != nil {
		res.OK = true
		res.MaxDefinition = maxDefinitionLabel(pb)
		// 检测隔离：成功不下本地判定、不记首选（见 probe_identity.go）。
		return res
	}
	res.ErrorKind = probeErrorKind(ctx, modeID, err)
	// 本地快速实测没取到不等于本地不可用，也不触发后台复核：
	// 复核整链与并行检测并发打同一身份会互相打空。
	// 判定由真实播放失败路径触发的复核维护。
	return res
}

func probeErrorKind(ctx context.Context, modeID int32, err error) string {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	// 身份被确定拒绝与签名方式无关：本地与 unidbg 共用同一匿名
	// 身份，换计算方式救不了，必须如实报身份问题、引导手动重置，
	// 不能误标成「算法不可用」。frida 用服务方身份，不在此列。
	if modeID != SigningModeFrida && errors.Is(err, ErrDeviceRejected) {
		return "identity"
	}
	if err == nil || errors.Is(err, ErrAnonymousLimited) {
		return "empty"
	}
	if modeID != SigningModeLocal {
		// 远程方式的硬错误都出在远程服务这条路上（连不上/签名失败）。
		return "unreachable"
	}
	return "error"
}

// maxDefinitionLabel 取模型里最高一档的画质标签，如 "1080P"。
// 口径与接口自身的 definition 一致：标签数字是画面的短边——横屏取高、
// 竖屏取宽（接口把 1080×1920 的一档标作 "1080p"，而非按高度的 1920）。
func maxDefinitionLabel(pb *model.Playback) string {
	best := 0
	for _, s := range pb.Streams {
		if s.IsByteVC2() {
			continue
		}
		if v := streamDefinitionValue(s); v > best {
			best = v
		}
	}
	if best == 0 {
		return ""
	}
	return fmt.Sprintf("%dP", best)
}

// streamDefinitionValue 是单档流的画质数值：宽高齐全取短边，
// 缺一取其一，再缺解析 definition 标签开头的数字（"1080p" → 1080）。
func streamDefinitionValue(s model.Stream) int {
	if s.Width > 0 && s.Height > 0 {
		if s.Width < s.Height {
			return s.Width
		}
		return s.Height
	}
	if s.Height > 0 {
		return s.Height
	}
	if s.Width > 0 {
		return s.Width
	}
	var h int
	if _, err := fmt.Sscanf(s.Definition, "%dp", &h); err == nil {
		return h
	}
	return 0
}
