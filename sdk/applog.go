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
		"os": "Android", "device_platform": "android",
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
	// 同身份续期：did/iid 不变（响应不同也不换，防身份漂移），
	// 只更新 token/klink/cookie 与续期时刻。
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
		c.logger.Printf("identity 6h refresh ok same_id=%v klink_present=%v",
			registered.DeviceID == p.DeviceID, p.KlinkEgdi != "")
	}
	c.fetchLogSettingsLocked(ctx, p)
}

// scheduleTrustChainLocked 延迟 5 秒跑恢复节拍（官方 app_log
// 批量上行本就异步），同进程只排一次；回调内重新 load 档案
// 并持 guestMu，避免与业务请求争身份。
func (c *Client) scheduleTrustChainLocked() {
	if c.trustChainTimer != nil {
		return
	}
	c.trustChainTimer = time.AfterFunc(5*time.Second, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c.guestMu.Lock()
		defer c.guestMu.Unlock()
		p, err := c.profileStore.Load(ctx)
		if err != nil || !guestReady(p) {
			return
		}
		ensureIdentityState(p, c.clock())
		c.maybeRefreshIdentityLocked(ctx, p)
		c.fetchLogSettingsLocked(ctx, p)
		c.maybeAppAlertCheckLocked(ctx, p, false)
		c.maybeAppLogLocked(ctx, p, "session", false)
	})
}
