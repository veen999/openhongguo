package sdk

import (
	"context"
	"time"
)

// 弹幕产量档位复测（2026-12-18 沙箱，同一呈现、7 台新注册主身份、
// 多部剧多集，整集逐窗拉全）：档位是相对的，不是「低产=整集 1 条」。
// 例：报量 1015 的一集整集下发 10/11/12/22/36/48/159 条；报量
// 5615 的一集首窗下发 47–63（低档）对 159–180（高档）；报量 348
// 的一集整集下发 10 对 27 对 87。复测条数逐一相同，档位按身份
// 确定。旧阈值（报量 ≥30 且首窗 ≤2 才搜索、候选首窗 ≥6 即算
// 高产停搜并持久化）在真实集数上几乎永不触发——低档首窗也有
// 4–63 条；即便触发，第一台候选（哪怕同为低档、只比主身份多
// 1 条）也会被当高产持久化，之后专用身份无条件复用、永不复核。
// 这就是身份机制变更后弹幕普遍变稀的主因：主身份落低档时优选
// 搜索根本没跑起来。
//
// 新口径全部相对化：
//   - 触发：首窗估算整集产量（首窗条数 × 窗数估计）不足报量
//     6% 视为低产。窗数按服务端约 60 秒一窗估计（57 秒集 1 窗、
//     82–93 秒集 2 窗、149 秒集 3 窗，2026-12-18 实测），封顶
//     4 窗——后窗通常更稀，估算本就偏高，封顶避免长集永不触发。
//     旧极端形态（报量 ≥30 且首窗 ≤2）保留为直接触发。
//   - 停搜：候选首窗至少是基线（主身份/旧专用身份首窗）的
//     2 倍、≥6 条、且自身已不低产（估算 ≥6%）才算命中高产；
//     只比低档基线翻倍但自身仍低产的中档候选不停搜，继续试
//     下一台（受自动注册小时预算约束，实际台数见
//     searchDanmakuIdentity）。2026-12-18 实测：基线 10 的
//     第一台候选 22 即停搜会锁死中低档（顶档 159）。
//   - 持久化：最优候选须比基线多 25% 以上才落盘为专用身份；
//     只多几条的边际候选不锁死——本集仍返回它的窗，冷却后
//     下一轮搜索再试。
//   - 复核：专用身份首窗低产且搜索冷却已过时，同窗对比主身份；
//     主身份更高（轮换/重置后主身份进了高档、或专用身份已衰减）
//     或专用身份产量极低（估算 <3%）时，清除专用身份重跑优选；
//     专用身份仍是已知最优时保留它，只把搜索时刻推后一个冷却
//     期，避免逐集重复对比。

// danmakuWindowEstimate 估计一集的服务端窗数（封顶 4）；时长
// 未知按 1 窗（只用首窗条数与报量比）。除数取 75 秒而非窗长
// 约 60 秒：首窗通常占整集下发的大头（实测 82 秒集首窗 26/27、
// 93 秒集 28/35、64 秒集整集一窗），按真实窗数乘首窗会高估
// 整集产量、低档集漏触发。
func danmakuWindowEstimate(durationMs int64) int {
	if durationMs <= 0 {
		return 1
	}
	w := int((durationMs + 74_999) / 75_000)
	if w < 1 {
		w = 1
	}
	if w > 4 {
		w = 4
	}
	return w
}

// danmakuLowYield 报告首窗产量是否低到应触发优选搜索：
// 估算整集下发不足报量的 6%，或旧极端形态（首窗 ≤2）。
func danmakuLowYield(reported, firstItems int, durationMs int64) bool {
	if reported < danmakuLowYieldReported {
		return false
	}
	if firstItems <= danmakuLowYieldItems {
		return true
	}
	// firstItems*windows/reported < 6%
	return firstItems*danmakuWindowEstimate(durationMs)*50 < reported*3
}

// danmakuVeryLowYield 报告专用身份首窗是否极低（估算整集不足
// 报量 3%）：哪怕仍略高于主身份，也值得清掉重跑优选。
func danmakuVeryLowYield(reported, firstItems int, durationMs int64) bool {
	if reported < danmakuLowYieldReported {
		return false
	}
	if firstItems <= danmakuLowYieldItems {
		return true
	}
	return firstItems*danmakuWindowEstimate(durationMs)*100 < reported*3
}

// danmakuCandidateGoodEnough 报告候选首窗是否命中高产可停搜：
// 至少基线的 2 倍、不少于旧绝对下限 6 条（基线为 0/1 的极端
// 低产形态下 6 条即高产，2026-12-16 探针口径），且候选自身
// 已不低产——中档候选只翻倍仍继续试下一台。
func danmakuCandidateGoodEnough(candidate, baseline, reported int, durationMs int64) bool {
	return candidate >= danmakuHighYieldItems && candidate >= 2*baseline &&
		!danmakuLowYield(reported, candidate, durationMs)
}

// danmakuPersistWorthwhile 报告最优候选是否值得持久化为专用
// 身份：须比基线多 25% 以上，边际胜出不锁死长期复用。
func danmakuPersistWorthwhile(best, baseline int) bool {
	return best*4 > baseline*5
}

// danmakuSearchCoolingDown 报告优选搜索是否仍在冷却内。
func danmakuSearchCoolingDown(searchAt int64, now time.Time) bool {
	return searchAt > 0 && now.UnixMilli()-searchAt < int64(danmakuSearchCooldown/time.Millisecond)
}

// clearDanmakuProfile 在 guestMu 下重载档案，清掉与 dpKey 相同
// 的弹幕专用身份（复核判定它已不再优于主身份/产量极低时）。
// 主身份已变或专用身份已被并发换掉时放弃，不动搜索时刻——
// 随后 searchDanmakuIdentity 的冷却判断以原搜索时刻为准。
// 与 mergeDanmakuFields 分开实现，避免改动合并口径。
func (c *Client) clearDanmakuProfile(ctx context.Context, mainKey, dpKey string) bool {
	c.guestMu.Lock()
	defer c.guestMu.Unlock()
	p, err := c.profileStore.Load(ctx)
	if err != nil || !guestReady(p) || identityKey(p) != mainKey {
		return false
	}
	ensureIdentityState(p, c.clock())
	if identityKey(p.State.DanmakuProfile) != dpKey {
		return false
	}
	p.State.DanmakuProfile = nil
	return c.profileStore.Save(ctx, p) == nil
}
