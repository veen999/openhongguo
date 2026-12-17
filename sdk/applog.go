package sdk

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/beilunyang/openhongguo/internal/protocol"
)

// applog 信任链（官方激活时序，own implementation）：注册后
// log_settings + app_alert_check + app_log launch；运行中
// app_alert_check 15 分钟节流、app_log session 60 秒节流、
// log_settings 6 小时、身份 6 小时同 did/iid 续期。全部
// best-effort：失败只记节流/退避，绝不阻断注册/播放/目录。

const (
	appAlertCheckThrottle = 15 * time.Minute
	appLogThrottle        = time.Minute
	identityRefreshAfter  = 6 * time.Hour
	applogTimeout         = 3 * time.Second
)

// 信任链定时器节拍：首次延迟 5 秒（不阻断业务），之后每
// trustChainInterval 醒一次跑恢复节拍（各节拍自带节流：
// alert 15 分钟、app_log 60 秒下限、log_settings/续期 6 小时
// 在到期后 15 分钟内被拾起）。变量供测试缩短。
var (
	trustChainInitialDelay = 5 * time.Second
	trustChainInterval     = 15 * time.Minute
)

func (c *Client) applogHeaders(p *DeviceProfile, body []byte) map[string]string {
	dev := c.deviceOf(p)
	h := map[string]string{
		"User-Agent":                protocol.UserAgentFor(dev, protocol.TabVersionCode),
		"x-ss-dp":                   protocol.AID,
		"x-tt-dt":                   p.DeviceToken,
		"x-ss-req-ticket":           strconv.FormatInt(c.clock().UnixMilli(), 10),
		"x-vc-bdturing-sdk-version": "4.0.3.cn",
		"lc":                        "101",
		"sdk-version":               "2",
		"passport-sdk-version":      "5051452",
	}
	if body != nil {
		h["Content-Type"] = "application/octet-stream;tt-data=a"
		h["log-encode-type"] = "gzip"
		h["X-SS-STUB"] = protocol.ContentMD5(body)
	}
	if p.KlinkEgdi != "" {
		h["klink_egdi"] = p.KlinkEgdi
	}
	return h
}

func (c *Client) applogQuery(p *DeviceProfile) string {
	dev := c.deviceOf(p)
	q := "device_id=" + p.DeviceID + "&iid=" + p.InstallID +
		"&aid=" + protocol.AID + "&version_code=74332&version_name=7.4.3.32" +
		"&device_platform=android&os=android&channel=" + dev.Channel +
		"&cdid=" + p.CDID
	if p.KlinkEgdi != "" {
		q += "&klink_egdi=" + p.KlinkEgdi
	}
	return q
}

// applogEnvelope 是 ss_app_log 信封：header 带身份字段，
// ttEncrypt(gzip(JSON))，与注册体同封装。
func (c *Client) applogEnvelope(p *DeviceProfile, extra map[string]any) []byte {
	now := c.clock()
	header := map[string]any{
		"aid": 8662, "package": "com.phoenix.read",
		"app_version": "7.4.3.32", "version_code": 74332,
		"sdk_version": protocol.RegisterSDKVersion,
		"os":          "Android", "device_platform": "android",
		"device_id": p.DeviceID, "install_id": p.InstallID,
		"cdid": p.CDID, "openudid": p.OpenUDID, "clientudid": p.ClientUDID,
		"guest_mode": 0, "sdk_flavor": "china",
	}
	if p.KlinkEgdi != "" {
		header["klink_egdi"] = p.KlinkEgdi
	}
	payload := map[string]any{
		"magic_tag": "ss_app_log", "header": header,
		"_gen_time": now.UnixMilli(),
	}
	for k, v := range extra {
		payload[k] = v
	}
	plain, err := json.Marshal(payload)
	if err != nil {
		return nil
	}
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	if _, err := w.Write(plain); err != nil {
		return nil
	}
	if err := w.Close(); err != nil {
		return nil
	}
	return protocol.TTEncrypt(gz.Bytes())
}

// maybeAppAlertCheckLocked 注册后/恢复时 app_alert_check，
// 15 分钟节流（官方 app_alert_check 节流口径）。
func (c *Client) maybeAppAlertCheckLocked(ctx context.Context, p *DeviceProfile, force bool) {
	now := c.clock()
	st := p.State
	if !force && st.AppAlertCheckAt > 0 &&
		now.UnixMilli()-st.AppAlertCheckAt < int64(appAlertCheckThrottle/time.Millisecond) {
		return
	}
	st.AppAlertCheckAt = now.UnixMilli()
	_ = c.profileStore.Save(ctx, p)
	ctx2, cancel := context.WithTimeout(ctx, applogTimeout)
	defer cancel()
	_, _, _ = c.doOnce(ctx2, "GET",
		c.registerOrigin+protocol.PathAppAlertCheck+"?"+c.applogQuery(p),
		c.applogHeaders(p, nil), nil, 0)
}

// maybeAppLogLocked app_log 最小闭环：launch（注册后）/
// session（恢复，60 秒节流）事件，ttEncrypt 信封 POST。
func (c *Client) maybeAppLogLocked(ctx context.Context, p *DeviceProfile, event string, force bool) {
	now := c.clock()
	st := p.State
	if !force && st.AppLogAt > 0 &&
		now.UnixMilli()-st.AppLogAt < int64(appLogThrottle/time.Millisecond) {
		return
	}
	body := c.applogEnvelope(p, map[string]any{
		"event_v3": []map[string]any{{
			"event": event, "params": "{}", "local_time_ms": now.UnixMilli(),
			"session_id": p.ReqID,
		}},
	})
	if body == nil {
		return
	}
	st.AppLogAt = now.UnixMilli()
	_ = c.profileStore.Save(ctx, p)
	ctx2, cancel := context.WithTimeout(ctx, applogTimeout)
	defer cancel()
	_, _, _ = c.doOnce(ctx2, "POST",
		c.registerOrigin+protocol.PathAppLog+"?tt_data=a&"+c.applogQuery(p),
		c.applogHeaders(p, body), body, 0)
}

// maybeRefreshIdentityLocked 6 小时同身份续期：同 did/iid
// 重新注册（官方周期续期），更新 token/klink/cookie；响应
// id 不同或失败时保留旧身份，失败退避 1 小时。
func (c *Client) maybeRefreshIdentityLocked(ctx context.Context, p *DeviceProfile) {
	now := c.clock()
	st := p.State
	if st.RegisteredAt == 0 ||
		now.UnixMilli()-st.RegisteredAt < int64(identityRefreshAfter/time.Millisecond) {
		return
	}
	if st.RefreshRetryAt > now.UnixMilli() {
		return
	}
	if p.OAID == "" {
		p.OAID = randomUUID()
	}
	st.OAIDQueryTimes++
	registered, cookies, err := c.performRegistration(ctx, p, now, randomUUID())
	if err != nil || registered == nil {
		st.RefreshRetryAt = now.Add(time.Hour).UnixMilli()
		_ = c.profileStore.Save(ctx, p)
		if c.logger != nil {
			c.logger.Printf("identity 6h refresh failed, keeping identity, retry after 1h")
		}
		return
	}
	// 同身份续期核对：响应 did/iid 必须与现身份一致。不同说明
	// 服务端把这次注册当成了新设备——绝不采纳它的 token/klink/
	// cookie（那是另一台身份的凭据，混用即画像自相矛盾），也
	// 不更新续期时刻；按失败退避 1 小时，旧身份原样保留。
	if registered.DeviceID != p.DeviceID || registered.InstallID != p.InstallID {
		st.RefreshRetryAt = now.Add(time.Hour).UnixMilli()
		_ = c.profileStore.Save(ctx, p)
		if c.logger != nil {
			c.logger.Printf("identity 6h refresh returned different id, keeping identity, retry after 1h")
		}
		return
	}
	if registered.DeviceToken != "" {
		p.DeviceToken = registered.DeviceToken
	}
	if registered.KlinkEgdi != "" {
		p.KlinkEgdi = registered.KlinkEgdi
	}
	applyGuestCookies(p, cookies)
	st.RegisteredAt = c.clock().UnixMilli()
	st.RefreshRetryAt = 0
	_ = c.profileStore.Save(ctx, p)
	if c.logger != nil {
		c.logger.Printf("identity 6h refresh ok same_id=true klink_present=%v", p.KlinkEgdi != "")
	}
	c.fetchLogSettingsLocked(ctx, p)
}

// scheduleTrustChainLocked 延迟跑恢复节拍（官方 app_log 批量
// 上行本就异步），回调内重新 load 档案并持 guestMu，避免与业务
// 请求争身份。调用方必须持有 guestMu。已有表在跑时不重复排；
// 回调跑完必须重排下一拍——旧实现表字段永不清空，进程内只跑
// 一次，6 小时续期/15 分钟 alert 在长驻进程里永不再发生。
func (c *Client) scheduleTrustChainLocked() {
	c.scheduleTrustChainAfterLocked(trustChainInitialDelay)
}

func (c *Client) scheduleTrustChainAfterLocked(delay time.Duration) {
	if c.trustChainTimer != nil {
		return
	}
	c.trustChainSeq++
	seq := c.trustChainSeq
	c.trustChainTimer = time.AfterFunc(delay, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.guestMu.Lock()
		defer c.guestMu.Unlock()
		if seq != c.trustChainSeq {
			return // 已被重置停表/新表取代，旧回调自废
		}
		c.trustChainTimer = nil
		p, err := c.profileStore.Load(ctx)
		if err == nil && guestReady(p) {
			ensureIdentityState(p, c.clock())
			c.maybeRefreshIdentityLocked(ctx, p)
			c.fetchLogSettingsLocked(ctx, p)
			c.maybeAppAlertCheckLocked(ctx, p, false)
			c.maybeAppLogLocked(ctx, p, "session", false)
		}
		// 无论本拍是否跑成节拍都重排：档案暂不可用/身份待注册
		// 时下一拍再试，长驻进程的续期节拍不断链。
		c.scheduleTrustChainAfterLocked(trustChainInterval)
	})
}

// stopTrustChainLocked 停掉信任链定时器（换身份时调用，调用方
// 持有 guestMu）：递增定时器代际，已触发正等 guestMu 的旧回调
// 拿到锁后据代际自废，不与新身份的新表并行。
func (c *Client) stopTrustChainLocked() {
	c.trustChainSeq++
	if c.trustChainTimer != nil {
		c.trustChainTimer.Stop()
		c.trustChainTimer = nil
	}
}
