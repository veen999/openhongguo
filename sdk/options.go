package sdk

import (
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// Logger 接收诊断日志行。实现只会收到脱敏后的 URL，必须能处理这种情况。
type Logger interface {
	Printf(format string, args ...any)
}

// Options 提供所有平台依赖。origin 为空时，使用匿名读取时观察到的生产主机。
// 测试用本地服务器覆盖它们。
type Options struct {
	// Transport 负责发送请求（必填）。
	Transport Transport
	// ProfileStore 跨运行保存匿名设备（必填）。
	ProfileStore ProfileStore
	// Signer 为需要签名的请求签名；为 nil 时使用 UnavailableSigner。
	Signer Signer
	// SignerURL 是 openhongguo-signer 签名服务的地址，例如
	// "https://signer.example.com"。为空时用内置的 Go 实现签名；设置后，
	// 带签名头的请求发出前先交给签名服务，用它返回的签名头替换内置实现
	// 算出的签名头。签名服务的请求同样经过 Transport。签名服务不可用时，
	// 调用返回 ErrSignerUnavailable，错误信息带有签名服务给出的原因，
	// 不会回退到内置实现。
	// 内置实现失效时（例如 App 升级后签名算法变化）可以切过去。
	SignerURL string
	// SignerToken 是签名服务的 token，服务端设置了 SIGNER_TOKEN 时才需要。
	SignerToken string
	// AuthProvider 附加账号状态；为 nil 时使用 AnonymousProvider。
	AuthProvider AuthProvider
	// Logger 接收诊断信息；为 nil 时不记录日志。
	Logger Logger
	// Clock 提供当前时间；为 nil 时使用 time.Now。
	Clock func() time.Time
	// APIOrigin 承载片库读取，格式为 "https://host"；
	// 为空时使用 App 的 API 主机。RegisterOrigin 承载设备注册；
	// 为空时使用 App 的注册主机。
	APIOrigin      string
	RegisterOrigin string
	// DistributionOrigin 承载 /reading/distribution/ 和 activity_api
	// 读取（短剧筛选和活动榜单），APIOrigin 的默认主机不提供这些接口。
	// 为空时使用 App 自己的 API 主机。
	DistributionOrigin string
	// Device 是新匿名身份注册时使用的手机，目录与播放接口
	// 都出示它。零值表示 TV 注册形状的默认画像（Xiaomi 14）；
	// 显式设置时零值字段取 model.DefaultDevice 补齐。档案会保留
	// 注册时的设备，所以修改此项只影响之后首次注册或用户手动
	// 重置注册的身份，绝不改变已有身份。
	Device model.Device
	// RetryAttempts 限定可重试失败（限流、传输、5xx）时单个请求最多执行几次。
	// 0 或 1 表示不重试。
	RetryAttempts int
	// DeviceResets 已废弃并忽略。自动轮换由 AutoRotateIdentity
	// 控制，保留本字段只为兼容旧调用方。
	DeviceResets *int
	// AutoRotateIdentity 控制自动轮换：身份默认长期复用，
	// 仅本地取址整链纯空一轮才轮换新身份立即重试；发放
	// 成功（包括 PLAYER 单次通道）不预轮换（2026-12-16，
	// 默认开）。nil 表示开；指向 false 表示关，恢复只同
	// 身份重试/远程兜底、持续失败提示手动重置的旧行为。
	// 运行期可用
	// SetAutoRotateIdentity 切换。
	AutoRotateIdentity *bool
	// ProbationWindow 是新身份的平台试用期时长：本地取址全链失
	// 败后的多通道复核中，当前身份年龄不足该时长时全灭结论不可信，
	// 复核会在同一身份上间隔复探到年龄达标再下结论。0 表示默认
	// 75 秒；负值关闭试用期复探（第一轮全灭即按确认处理）。
	ProbationWindow time.Duration
}

// Int 返回指向 v 的指针，用来设置 Options.DeviceResets 这类可选的整数字段，
// 例如 sdk.Int(0)。Go 1.26 起也可以直接写 new(0)。
func Int(v int) *int { return &v }
