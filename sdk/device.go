package sdk

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// DeviceProfile 是本地生成的匿名安装。服务端分配的 id 在注册返回之前保持为空。
// CLI 从不打印 DeviceToken。
type DeviceProfile struct {
	// CDID、OpenUDID、ClientUDID、OAID 和 ReqID 是随机安装标识符，
	// 由 App 在本地生成，注册时发送。
	CDID       string `json:"cdid"`
	OpenUDID   string `json:"openudid"`
	ClientUDID string `json:"clientudid"`
	OAID       string `json:"oaid_id"`
	ReqID      string `json:"req_id"`
	// DeviceID 和 InstallID 由注册分配，每次请求都会发送；
	// DeviceToken 随它们一起下发。
	DeviceID    string `json:"device_id_str,omitempty"`
	InstallID   string `json:"install_id_str,omitempty"`
	DeviceToken string `json:"device_token,omitempty"`
	// KlinkEgdi 是注册响应下发的 klink_egdi（官方 applog_stats
	// 持久化项）：公共参数 query 与 applog 请求头出示它，
	// 每次注册响应带新值时覆盖。CLI 从不打印。
	KlinkEgdi string `json:"klink_egdi,omitempty"`
	// TTReq、StoreRegion 和 StoreRegionSrc 是服务端设置的 cookie，
	// 后续请求会原样带上。
	TTReq          string `json:"ttreq,omitempty"`
	StoreRegion    string `json:"store_region,omitempty"`
	StoreRegionSrc string `json:"store_region_src,omitempty"`
	// CreatedAt 是档案的生成时间（UTC）。
	CreatedAt time.Time `json:"created_at"`
	// Device 是档案注册时使用的手机，每次请求都出示它。
	// 没有该字段的档案在首次使用时采用客户端的设备。
	Device *model.Device `json:"device,omitempty"`
	// State 是与这台匿名身份一起持久化的运行状态：注册形态、
	// 通道健康、本地判定、注册预算与手动重置提示节流。旧档案
	// 没有该字段时只补状态，不换 device_id/install_id/cdid。
	State *IdentityState `json:"identity_state,omitempty"`
}

// IdentityState 是匿名身份的持久化附属状态。它与身份同文件保存，
// 但手动重置时只清与旧身份绑定的健康/提示计数，保留注册尝试
// 历史，避免删档绕过自动注册预算。所有时刻均为 Unix 毫秒。
type IdentityState struct {
	Schema int `json:"schema,omitempty"`
	// Registration 标记这台身份的注册形态：legacy-catalog 是升级前
	// 已存在的目录身份（原地复用，绝不因升级自动重注册）；
	// catalog 是首次安装或用户手动重置后按目录形状注册的身份；
	// unified-enriched 是 v1.0.8 短暂使用的旧播放注册形状存量。
	Registration string `json:"registration,omitempty"`
	RegisteredAt int64  `json:"registered_at,omitempty"`
	// ApkFirstInstallTime 是 apk_first_install_time（Unix 毫秒）：
	// 首次安装时刻，跨注册/续期/手动重置/自动轮换保持不变，
	// 与官方 PackageInfo.firstInstallTime 语义一致。旧档案以
	// CreatedAt/RegisteredAt 播种。
	ApkFirstInstallTime int64 `json:"apk_first_install_time,omitempty"`
	// OAIDQueryTimes 是 OAID 对象 query_times 的持久化计数：
	// 每次注册尝试 +1，OAID 值本身（DeviceProfile.OAID）跨
	// 注册保持不变。存量已注册身份播种为 1。
	OAIDQueryTimes int `json:"oaid_query_times,omitempty"`
	// ManualResetPending 表示用户已在「我的」明确要求重置，但注册
	// 尚未完成；进程重启后可继续完成这一次用户授权的注册。
	ManualResetPending bool `json:"manual_reset_pending,omitempty"`

	ChannelPreferred string `json:"channel_preferred,omitempty"`
	// ChannelPreferredConfig 是记录首选时的 AB 配置播放路径；
	// 配置变化后 AB 置前重新生效一轮。
	ChannelPreferredConfig string                        `json:"channel_preferred_config,omitempty"`
	Channels               map[string]ChannelHealthState `json:"channels,omitempty"`
	// QuotaSpent 是已废除的配额预轮换标记，仅为旧档案兼容
	// 保留：恒 false、装载时忽略，永不触发轮换（身份复用，
	// 轮换只由整链全空一轮触发，2026-12-16）。
	QuotaSpent       bool  `json:"quota_spent,omitempty"`
	LocalVerdict     int32 `json:"local_verdict,omitempty"`
	LocalVerdictAt   int64 `json:"local_verdict_at,omitempty"`
	LocalVerdictTTL  int64 `json:"local_verdict_ttl_ms,omitempty"`
	LastLocalProbeAt int64 `json:"last_local_probe_at,omitempty"`

	// RegistrationAttempts 是最近一小时内的注册尝试时刻；自动
	// 注册受小时上限与失败退避约束，用户手动重置不受惩罚性冷却
	// 阻挡，但尝试仍记账。
	RegistrationAttempts []int64 `json:"registration_attempts,omitempty"`
	RegistrationFailures int     `json:"registration_failures,omitempty"`
	RegistrationRetryAt  int64   `json:"registration_retry_at,omitempty"`

	// IdentityFailureStreak 只统计核心接口的确定设备拒绝、已证实
	// 端点的 110001 与整轮播放全空；非关键接口失败不计数。达到
	// 阈值后通过 ErrManualResetRecommended 提示用户手动重置，
	// LastManualResetPromptAt 限制提示频率。
	// LogSettingsAt/LogSettingsRetryAt 是注册后 log_settings
	// 拉取的成功时刻与节流退避时刻（Unix 毫秒）。
	LogSettingsAt      int64 `json:"log_settings_at,omitempty"`
	LogSettingsRetryAt int64 `json:"log_settings_retry_at,omitempty"`
	// AppAlertCheckAt/AppLogAt 是 applog 信任链节流时刻；
	// RefreshRetryAt 是 6h 同身份续期失败退避时刻。
	AppAlertCheckAt int64 `json:"app_alert_check_at,omitempty"`
	AppLogAt        int64 `json:"app_log_at,omitempty"`
	RefreshRetryAt  int64 `json:"refresh_retry_at,omitempty"`

	// DanmakuProfile 是弹幕专用匿名身份（2026-12-16 探针实证：
	// 服务端弹幕采样档位按身份确定性分桶——同一集同一呈现，
	// 多数身份只下发 1 条、约四成身份下发上报量的两到三成，
	// 跨集一致且稳定；呈现变体 klink/x-tt-dt/cookie/窗内翻页
	// 均不改变条数）。主身份低产时优选一台高产身份专供弹幕
	// 流并长期复用，不影响播放/目录主身份。DanmakuSearchAt
	// 是上次优选搜索时刻，搜索后 1 小时内不重复注册搜索。
	DanmakuProfile  *DeviceProfile `json:"danmaku_profile,omitempty"`
	DanmakuSearchAt int64          `json:"danmaku_search_at,omitempty"`
	// DanmakuRegistrationAttempts 是弹幕候选注册的独立小时账本：
	// 候选不占主身份自动注册预算（3 台/小时），否则主身份注册/
	// 轮换把预算吃光后优选只能试 0–3 台，顶档命中率不足一半
	// 还被 24 小时冷却锁死（2026-12-18 探针：12 台新身份首窗
	// 47–62 低档 8 台、159 中档 1 台、180 顶档 3 台）。
	DanmakuRegistrationAttempts []int64 `json:"danmaku_registration_attempts,omitempty"`

	// PlaybackAltProfile 是播放备用匿名身份（2026-12-23 探针
	// 实证：服务端编码梯队按身份+集确定性分桶——盒主身份对
	// 《吾儿勤勉》45 集 PLAYER 五档全 bytevc2、复测恒定，5 台
	// 新身份同集全 bytevc1；device_level=1 不保证 bytevc1）。
	// 主身份整链只下发 ByteVC2（ErrNoPlayableStream）时用备用
	// 身份取址救援，主身份不轮换、不重置；备用身份长期复用，
	// 它对某集也全 bvc2 时才换一台。注册走独立小时账本。
	PlaybackAltProfile              *DeviceProfile `json:"playback_alt_profile,omitempty"`
	PlaybackAltRegistrationAttempts []int64        `json:"playback_alt_registration_attempts,omitempty"`

	IdentityFailureStreak   int    `json:"identity_failure_streak,omitempty"`
	LastIdentityFailureAt   int64  `json:"last_identity_failure_at,omitempty"`
	LastIdentityFailureKind string `json:"last_identity_failure_kind,omitempty"`
	LastManualResetPromptAt int64  `json:"last_manual_reset_prompt_at,omitempty"`
}

// ChannelHealthState 是单条播放通道的持久化健康状态。
type ChannelHealthState struct {
	LastSuccess int64 `json:"last_success,omitempty"`
	DownUntil   int64 `json:"down_until,omitempty"`
	ConsecEmpty int   `json:"consec_empty,omitempty"`
}

// ProfileStore 持久化保存一个匿名档案。
type ProfileStore interface {
	Load(ctx context.Context) (*DeviceProfile, error)
	Save(ctx context.Context, profile *DeviceProfile) error
	Reset(ctx context.Context) error
}

// NewAnonymousDeviceProfile 用密码学安全的随机数填充身份字段。
// entropy 为 nil 时使用 crypto/rand；clock 为 nil 时使用 time.Now。
func NewAnonymousDeviceProfile(entropy io.Reader, clock func() time.Time) (*DeviceProfile, error) {
	if entropy == nil {
		entropy = rand.Reader
	}
	if clock == nil {
		clock = time.Now
	}
	var raw [72]byte
	if _, err := io.ReadFull(entropy, raw[:]); err != nil {
		return nil, err
	}
	return &DeviceProfile{
		CDID:       uuid(raw[0:16]),
		OpenUDID:   hex.EncodeToString(raw[16:24]),
		ClientUDID: uuid(raw[24:40]),
		OAID:       uuid(raw[40:56]),
		ReqID:      uuid(raw[56:72]),
		CreatedAt:  clock().UTC(),
	}, nil
}

func uuid(b []byte) string {
	var id [16]byte
	copy(id[:], b)
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	var s [36]byte
	hex.Encode(s[0:8], id[0:4])
	s[8] = '-'
	hex.Encode(s[9:13], id[4:6])
	s[13] = '-'
	hex.Encode(s[14:18], id[6:8])
	s[18] = '-'
	hex.Encode(s[19:23], id[8:10])
	s[23] = '-'
	hex.Encode(s[24:36], id[10:16])
	return string(s[:])
}
