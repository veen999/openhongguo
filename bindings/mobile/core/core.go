// Package core 是 Android 和 iOS 绑定的 Go 入口，由 gomobile bind 编译成
// .aar 和 .xcframework。
//
// gomobile 只能导出字符串、数字和接口这类简单类型，所以这里只有一个按名字
// 调用的入口：Client.Start(method, argsJSON, callback) 在 goroutine 里调用
// SDK，结束时把 {"result": …} 或 {"error": {code, message, retryable,
// retryAfterMs}} 形式的 JSON 交给 callback.Done。Kotlin 和 Swift 的封装再把
// JSON 解码成各自的类型；协程或 Task 取消时调用 Start 返回的 Call.Cancel。
//
// 请求默认用 Go 的 net/http 直接发送；NewClientWithTransport 则把每个请求
// 交给宿主注入的 HttpTransport（Android 侧为 OkHttp），用于对照传输层指纹
// （TLS/HTTP2 栈）对上游发放的影响。设备档案存成 profilePath 指向的 JSON 文件。
package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/beilunyang/openhongguo/adapters"
	"github.com/beilunyang/openhongguo/bindings/internal/dispatch"
	"github.com/beilunyang/openhongguo/sdk"
)

// Logger 接收诊断日志；日志里的 URL 已经脱敏。
type Logger interface {
	Log(line string)
}

// Client 是一个 SDK 客户端，可以在多个线程里同时使用。
type Client struct {
	c *sdk.Client
}

// NewClient 创建客户端。profilePath 是设备档案的路径，目录不存在时自动创建；
// configJSON 是 dispatch.Config 的 JSON，可以为空；logger 可以为 nil。
// 失败时，错误信息是 {code, message, retryable, retryAfterMs} 形式的 JSON。
func NewClient(profilePath, configJSON string, logger Logger) (*Client, error) {
	return newClient(profilePath, configJSON, logger, nil)
}

// HttpResponse 是 HttpTransport 返回的原始响应。Headers 与 Cookies 是
// 名→值的 JSON 对象字符串；Body 保持原样（可能 gzip 压缩），由 SDK 解码。
type HttpResponse struct {
	Status int64
	// Headers 不含 Set-Cookie/Cookie。
	Headers string
	// Cookies 来自 Set-Cookie 的名值对。
	Cookies string
	Body    []byte
}

// HttpTransport 由宿主实现（Android 侧 OkHttp），在 SDK 的线程里同步调用，
// 必须线程安全。headersJSON 是名→值的 JSON 对象；只有收不到响应时才返回
// 错误，HTTP 错误状态码作为 HttpResponse 返回。
type HttpTransport interface {
	Do(method, url, headersJSON string, body []byte) (*HttpResponse, error)
}

// NewClientWithTransport 与 NewClient 相同，但所有请求（目录、播放取址、
// 注册、远程签名服务）都经 transport 发送；transport 为 nil 时等同 NewClient。
func NewClientWithTransport(profilePath, configJSON string, logger Logger, transport HttpTransport) (*Client, error) {
	return newClient(profilePath, configJSON, logger, transport)
}

func newClient(profilePath, configJSON string, logger Logger, transport HttpTransport) (*Client, error) {
	cfg, err := dispatch.ParseConfig(configJSON)
	if err != nil {
		return nil, jsonError(err)
	}
	var opts sdk.Options
	cfg.Apply(&opts)
	if logger != nil {
		opts.Logger = logf{logger}
	}
	if transport != nil {
		opts.Transport = &hostTransport{next: transport}
	}
	c, err := adapters.NewClient(profilePath, opts)
	if err != nil {
		return nil, jsonError(err)
	}
	return &Client{c: c}, nil
}

// hostTransport 把 sdk.Transport 桥接到宿主 HttpTransport。凭据头守卫与
// Go httptransport 一致：Authorization 与非访客 Cookie 一律拒绝。
type hostTransport struct{ next HttpTransport }

func (t *hostTransport) Do(ctx context.Context, req *sdk.Request) (*sdk.Response, error) {
	if req == nil {
		return nil, errors.New("core: nil request")
	}
	for name, value := range req.Headers {
		if strings.EqualFold(name, "Authorization") ||
			(strings.EqualFold(name, "Cookie") && !guestCookieAllowed(value)) {
			return nil, fmt.Errorf("%w: credential header refused", sdk.ErrAuthenticationRequired)
		}
	}
	method := req.Method
	if method == "" {
		method = "GET"
	}
	headersJSON, err := json.Marshal(req.Headers)
	if err != nil {
		return nil, err
	}
	// 宿主调用是阻塞的，无法被 ctx 直接打断：放 goroutine 里等，ctx 取消
	// 时先返回，宿主侧靠自身超时（OkHttp callTimeout）收尾。
	type outcome struct {
		resp *HttpResponse
		err  error
	}
	done := make(chan outcome, 1)
	go func() {
		resp, err := t.next.Do(method, req.URL, string(headersJSON), req.Body)
		done <- outcome{resp, err}
	}()
	var out outcome
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case out = <-done:
	}
	if out.err != nil {
		return nil, out.err
	}
	if out.resp == nil {
		return nil, errors.New("core: nil transport response")
	}
	headers := map[string]string{}
	if out.resp.Headers != "" {
		if err := json.Unmarshal([]byte(out.resp.Headers), &headers); err != nil {
			return nil, fmt.Errorf("core: transport headers: %w", err)
		}
	}
	cookies := map[string]string{}
	if out.resp.Cookies != "" {
		if err := json.Unmarshal([]byte(out.resp.Cookies), &cookies); err != nil {
			return nil, fmt.Errorf("core: transport cookies: %w", err)
		}
	}
	return &sdk.Response{
		StatusCode: int(out.resp.Status),
		Headers:    headers,
		Body:       out.resp.Body,
		Cookies:    cookies,
	}, nil
}

// guestCookieAllowed 与 adapters/httptransport 同口径：只放行 SDK 为匿名
// 设备构造的访客 Cookie，账号 Cookie 一律拒绝。
func guestCookieAllowed(value string) bool {
	lower := strings.ToLower(value)
	if strings.Contains(lower, "session") || strings.Contains(lower, "odin_tt") {
		return false
	}
	return strings.Contains(value, "passport_csrf_token=;") &&
		strings.Contains(value, "install_id=") &&
		strings.Contains(value, "ttreq=")
}

// Callback 接收一次调用的结果，在 Go 的线程里调用，每次调用恰好一次。
type Callback interface {
	Done(resultJSON string)
}

// Start 在后台开始调用 method，argsJSON 是参数数组的 JSON。
func (c *Client) Start(method, argsJSON string, callback Callback) *Call {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer cancel()
		v, err := dispatch.Call(ctx, c.c, method, argsJSON)
		callback.Done(envelope(v, err))
	}()
	return &Call{cancel: cancel}
}

// Call 是一次进行中的调用。
type Call struct {
	cancel context.CancelFunc
}

// Cancel 取消调用；已经结束的调用不受影响。被取消的调用照样调用
// Callback.Done，结果是 CANCELLED 错误。
func (c *Call) Cancel() { c.cancel() }

func envelope(v any, err error) string {
	var out any
	if err != nil {
		out = map[string]any{"error": dispatch.Error(err)}
	} else {
		out = map[string]any{"result": v}
	}
	b, err := json.Marshal(out)
	if err != nil {
		b, _ = json.Marshal(map[string]any{"error": dispatch.Error(err)})
	}
	return string(b)
}

// jsonError 返回信息是错误对象 JSON 的错误，供另一端解析出错误码。
// gomobile 把错误值当作 map 的键，所以错误类型必须可以比较。
func jsonError(err error) error {
	b, _ := json.Marshal(dispatch.Error(err))
	return errors.New(string(b))
}

type logf struct{ l Logger }

func (l logf) Printf(format string, args ...any) { l.l.Log(fmt.Sprintf(format, args...)) }
