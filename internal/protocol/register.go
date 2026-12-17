package protocol

import (
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

const (
	// RegisterVersionCode / Name 是 doc §5 注册画像版本
	// （74732 / 7.4.7.32），与目录面 VersionCode（74516）分开：
	// 注册头与注册 UA 用这一档，业务 query 仍用各自画像。
	RegisterVersionCode = "74732"
	RegisterVersionName = "7.4.7.32"
	// RegisterSigHash 是官方注册头的 sig_hash 字段值（反编译
	// 确认是官方字段；与 TV/playback 注册形状同值）。
	RegisterSigHash = "56a962410c494bbaf0b58dba20cae56f"
	// RegisterSDKVersion 是老栈 applog 注册专用 sdk_version 覆写
	// （725 反编译：3.7.0-rc.33-fanqie-xiaoshuo）。此前 TV 形状
	// 携带 rc.34 与 74332 头混搭，代际自相矛盾；rc.33 的
	// git_hash 未知且不在官方 header 全集内，故 git_hash 不再
	// 发送（缺席优于错配），sdk_flavor=china 与 fanqie-xiaoshuo
	// 中国 flavor 一致保留。
	RegisterSDKVersion = "3.7.0-rc.33-fanqie-xiaoshuo"
)

// RegisterResult is the non-secret part of a guest registration response.
type RegisterResult struct {
	DeviceID  string
	InstallID string
	NewUser   int
	// DeviceToken is the registration-issued device token the client
	// presents as x-tt-dt on signed requests (bdinstall's request
	// header). It stays in memory/profile only, never in logs.
	DeviceToken string
	// KlinkEgdi is the registration-issued klink_egdi the client
	// persists (applog_stats) and presents in common params and
	// on applog requests. Empty when the response omits it.
	KlinkEgdi string
}

// BuildRegisterBody is RETAINED UNUSED for rollback/probe
// comparison only: live registration moved to the TV wire shape
// (BuildTVRegisterBody) on 2026-12-15 after a sandbox probe showed
// a doc-registered identity empty on the PLAYER channel where a
// TV-registered identity issued at t0. It builds the registration
// body in the doc §5 shape (74732/7.4.7.32 header, OAID object
// with req_id=id,
// oaid_may_support=true, device_id/install_id "0" placeholders),
// gzip OS=255 with ModTime=generatedAt, then the portable
// tt-data wrapper. One deliberate deviation from the doc, per
// official decompile (2026-12-15): sig_hash is an official
// registration field, so it is kept (inserted after cdid, the
// position the TV/playback shapes carry it) even though the doc
// header table omits it; the OAID object is unconfirmed by
// decompile but kept because the doc identity reportedly streams
// and earlier doc-shape probes registered + searched normally.
// It does not attach an account token.
func BuildRegisterBody(profile RegisterIdentity, generatedAt time.Time) ([]byte, error) {
	plain, err := BuildBootstrapPlaintext(registerHeader(profile, generatedAt), generatedAt)
	if err != nil {
		return nil, err
	}
	var gz bytes.Buffer
	w, err := gzip.NewWriterLevel(&gz, gzip.DefaultCompression)
	if err != nil {
		return nil, err
	}
	w.Header.ModTime = generatedAt.UTC()
	w.Header.OS = 255
	if _, err := w.Write(plain); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return TTEncrypt(gz.Bytes()), nil
}

// RegisterIdentity is the locally generated half of a guest registration.
type RegisterIdentity struct {
	CDID       string
	OpenUDID   string
	ClientUDID string
	OAID       string
	// OAIDReqID is the OAID object's own req_id: generated fresh
	// per registration, independent of the OAID value and of the
	// header req_id (previously req_id was reused as the OAID id).
	OAIDReqID string
	// OAIDQueryTimes is how many times the OAID has been queried
	// including this registration; it increments per registration
	// and persists with the profile. Values below 1 send as 1.
	OAIDQueryTimes int
	ReqID          string
	// ApkFirstInstallTime is the persisted first-install moment
	// (Unix ms), stable across registrations/renewals. Zero falls
	// back to the registration moment for direct builder callers.
	ApkFirstInstallTime int64
	// Device is the phone the registration describes, the same one every
	// later request's query and User-Agent name.
	Device model.Device
}

func registerHeader(p RegisterIdentity, now time.Time) map[string]any {
	d := p.Device.OrDefault()
	return map[string]any{
		"display_name":          "红果免费短剧",
		"update_version_code":   74732,
		"manifest_version_code": 74732,
		"app_version_minor":     RegisterVersionName,
		"aid":                   8662,
		"channel":               d.Channel,
		"package":               Package,
		"app_version":           RegisterVersionName,
		"version_code":          74732,
		"os":                    "Android",
		"os_version":            d.OSVersion,
		"os_api":                d.OSAPI,
		"device_model":          d.Model,
		"device_brand":          d.Brand,
		"device_manufacturer":   d.Brand,
		"cpu_abi":               "arm64-v8a",
		"language":              "zh",
		"timezone":              8,
		"access":                "wifi",
		"region":                "CN",
		"tz_name":               "Asia/Shanghai",
		"tz_offset":             28800,
		"cdid":                  p.CDID,
		"sig_hash":              RegisterSigHash,
		"openudid":              p.OpenUDID,
		"clientudid":            p.ClientUDID,
		"ipv6_list":             []any{},
		"sim_serial_number":     []any{},
		"oaid":                  BuildBootstrapOAID(p.OAID, p.OAIDReqID, p.OAIDQueryTimes, now.Add(-200*time.Millisecond)),
		"oaid_may_support":      true,
		"req_id":                p.ReqID,
		"device_platform":       DevicePlatform,
		"guest_mode":            0,
		"is_system_app":         0,
		"sdk_flavor":            "china",
		"device_id":             "0",
		"install_id":            "0",
	}
}

// BuildBootstrapOAID is the object-valued OAID field. The id is the
// persisted OAID value (stable across registrations); reqID is a
// fresh per-registration query id independent of id; queryTimes is
// the persisted query count including this registration.
func BuildBootstrapOAID(id, reqID string, queryTimes int, issuedAt time.Time) map[string]any {
	if queryTimes < 1 {
		queryTimes = 1
	}
	return map[string]any{
		"req_id":             reqID,
		"hw_id_version_code": "0",
		"take_ms":            "6",
		"is_track_limited":   "false",
		"query_times":        strconv.Itoa(queryTimes),
		"id":                 id,
		"time":               strconv.FormatInt(issuedAt.UnixMilli(), 10),
	}
}

// displayDensityForDPI maps a physical dpi to the Android density
// bucket name the applog header reports alongside density_dpi.
// 460dpi (Xiaomi 14) is xxhdpi, not mdpi.
func displayDensityForDPI(dpi int) string {
	switch {
	case dpi <= 120:
		return "ldpi"
	case dpi <= 160:
		return "mdpi"
	case dpi <= 240:
		return "hdpi"
	case dpi <= 320:
		return "xhdpi"
	case dpi <= 480:
		return "xxhdpi"
	default:
		return "xxxhdpi"
	}
}

// romFields derives rom/rom_version from the profile device's own
// build id so the registration header describes one coherent phone
// (previously an eng.root/W528JS fingerprint rode on a Xiaomi 14
// Android 14 profile).
func romFields(d model.Device) (rom, romVersion string) {
	rom = d.Build
	if rom == "" {
		return "", "release-keys"
	}
	return rom, rom + " release-keys"
}

// apkFirstInstallMillis returns the persisted first-install moment,
// falling back to the registration moment only for callers that do
// not carry persisted state.
func apkFirstInstallMillis(p RegisterIdentity, now time.Time) int64 {
	if p.ApkFirstInstallTime > 0 {
		return p.ApkFirstInstallTime
	}
	return now.UnixMilli()
}

var bootstrapHeaderOrder = []string{
	"display_name", "update_version_code", "manifest_version_code", "app_version_minor",
	"aid", "channel", "package", "app_version", "version_code", "os", "os_version", "os_api",
	"device_model", "device_brand", "device_manufacturer", "cpu_abi", "language", "timezone",
	"access", "region", "tz_name", "tz_offset", "cdid", "sig_hash", "openudid", "clientudid", "ipv6_list",
	"sim_serial_number", "oaid", "oaid_may_support", "req_id", "device_platform", "guest_mode",
	"is_system_app", "sdk_flavor", "device_id", "install_id",
}

// playbackRegisterHeaderOrder is the field order of the playback
// registration header: the 7.3.9.32-generation registration shape the
// multi playback channels' identities are registered with.
var playbackRegisterHeaderOrder = []string{
	"display_name", "update_version_code", "manifest_version_code", "app_version_minor",
	"aid", "channel", "package", "app_version", "version_code", "sdk_version",
	"sdk_target_version", "os", "os_version", "os_api", "device_model",
	"device_brand", "device_manufacturer", "cpu_abi", "release_build", "density_dpi",
	"display_density", "resolution", "language", "timezone", "access", "not_request_sender",
	"carrier", "mcc_mnc", "rom", "rom_version", "cdid", "sig_hash", "openudid",
	"clientudid", "ipv6_list", "region", "tz_name", "tz_offset", "sim_region",
	"sim_serial_number", "oaid", "oaid_may_support", "req_id", "device_platform", "custom",
	"pre_installed_channel", "apk_first_install_time", "is_system_app", "sdk_flavor",
	"guest_mode",
}

// BuildPlaybackRegisterBody builds the registration body for a
// playback identity: the same tt-data envelope as BuildRegisterBody,
// but with the registration header the current playback client
// generation sends (7.3.9.32 version fields, the Redmi playback
// device, carrier/ROM/build fingerprints, no OAID object). The
// identity's random ids (cdid, openudid, clientudid, req_id) come
// from the caller, exactly as with BuildRegisterBody.
func BuildPlaybackRegisterBody(p RegisterIdentity, now time.Time) ([]byte, error) {
	d := p.Device.OrDefault()
	rom, romVersion := romFields(d)
	header := map[string]any{
		"display_name":          "红果免费短剧",
		"update_version_code":   73932,
		"manifest_version_code": 73932,
		"app_version_minor":     "7.3.9.32",
		"aid":                   8662,
		"channel":               d.Channel,
		"package":               Package,
		"app_version":           "7.3.9.32",
		"version_code":          73932,
		"sdk_version":           RegisterSDKVersion,
		"sdk_target_version":    29,
		"os":                    "Android",
		"os_version":            d.OSVersion,
		"os_api":                d.OSAPI,
		"device_model":          d.Model,
		"device_brand":          d.Brand,
		"device_manufacturer":   d.Brand,
		"cpu_abi":               "arm64-v8a",
		"release_build":         "b5e187f",
		"density_dpi":           d.DPI,
		"display_density":       displayDensityForDPI(d.DPI),
		"resolution":            resolutionHxW(d.Resolution),
		"language":              "zh",
		"timezone":              8,
		"access":                "wifi",
		"not_request_sender":    0,
		"carrier":               "CHINA MOBILE",
		"mcc_mnc":               "46000",
		"rom":                   rom,
		"rom_version":           romVersion,
		"cdid":                  p.CDID,
		"sig_hash":              "56a962410c494bbaf0b58dba20cae56f",
		"openudid":              p.OpenUDID,
		"clientudid":            p.ClientUDID,
		"ipv6_list":             []any{},
		"region":                "CN",
		"tz_name":               "Asia/Shanghai",
		"tz_offset":             28800,
		"sim_region":            "cn",
		"sim_serial_number":     []any{},
		"oaid":                  BuildBootstrapOAID(p.OAID, p.OAIDReqID, p.OAIDQueryTimes, now.Add(-200*time.Millisecond)),
		"oaid_may_support":      true,
		"req_id":                p.ReqID,
		"device_platform":       DevicePlatform,
		"custom": map[string]any{
			"account_region_src": "fallback",
			"account_region":     "cn",
			"host_bit":           64,
			"dragon_device_type": "phone",
		},
		"pre_installed_channel":  "",
		"apk_first_install_time": apkFirstInstallMillis(p, now),
		"is_system_app":          0,
		"sdk_flavor":             "china",
		"guest_mode":             0,
	}
	headerJSON, err := marshalOrdered(header, playbackRegisterHeaderOrder)
	if err != nil {
		return nil, err
	}
	var payload bytes.Buffer
	payload.WriteString(`{"magic_tag":"ss_app_log","header":`)
	payload.Write(headerJSON)
	payload.WriteString(`,"_gen_time":`)
	genTime, _ := json.Marshal(now.UnixMilli())
	payload.Write(genTime)
	payload.WriteByte('}')
	var gz bytes.Buffer
	w, err := gzip.NewWriterLevel(&gz, gzip.DefaultCompression)
	if err != nil {
		return nil, err
	}
	w.Header.OS = 3
	if _, err := w.Write(payload.Bytes()); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return TTEncrypt(gz.Bytes()), nil
}

// BuildBootstrapPlaintext is the gzip input: magic_tag ss_app_log plus header.
func BuildBootstrapPlaintext(header map[string]any, generatedAt time.Time) ([]byte, error) {
	copyHeader := make(map[string]any, len(header)+2)
	for name, value := range header {
		copyHeader[name] = value
	}
	if copyHeader["ipv6_list"] == nil {
		copyHeader["ipv6_list"] = []any{}
	}
	if copyHeader["sim_serial_number"] == nil {
		copyHeader["sim_serial_number"] = []any{}
	}
	headerJSON, err := marshalOrdered(copyHeader, bootstrapHeaderOrder)
	if err != nil {
		return nil, err
	}
	var payload bytes.Buffer
	payload.WriteString(`{"magic_tag":"ss_app_log","header":`)
	payload.Write(headerJSON)
	payload.WriteString(`,"_gen_time":`)
	genTime, _ := json.Marshal(generatedAt.UnixMilli())
	payload.Write(genTime)
	payload.WriteByte('}')
	return payload.Bytes(), nil
}

func marshalOrdered(values map[string]any, preferred []string) ([]byte, error) {
	keys := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, key := range preferred {
		if _, ok := values[key]; ok {
			keys = append(keys, key)
			seen[key] = true
		}
	}
	rest := make([]string, 0)
	for key := range values {
		if !seen[key] {
			rest = append(rest, key)
		}
	}
	sort.Strings(rest)
	keys = append(keys, rest...)
	var out bytes.Buffer
	out.WriteByte('{')
	for i, key := range keys {
		if i > 0 {
			out.WriteByte(',')
		}
		kb, _ := json.Marshal(key)
		out.Write(kb)
		out.WriteByte(':')
		vb, err := json.Marshal(values[key])
		if err != nil {
			return nil, err
		}
		out.Write(vb)
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}

// ContentMD5 is the portable X-SS-STUB value: uppercase MD5 of the body.
// Callers send it as a header. Tests must not persist the value.
func ContentMD5(body []byte) string {
	sum := md5.Sum(body)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

// ParseRegister reads a guest registration response.
// A missing or zero id is not a successful anonymous registration.
// device_token is returned for the x-tt-dt header; it is not required.
func ParseRegister(raw []byte) (RegisterResult, error) {
	var env struct {
		DeviceID    flexString `json:"device_id_str"`
		InstallID   flexString `json:"install_id_str"`
		NewUser     int        `json:"new_user"`
		DeviceToken string     `json:"device_token"`
		KlinkEgdi   flexString `json:"klink_egdi"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return RegisterResult{}, err
	}
	id := env.DeviceID.String()
	install := env.InstallID.String()
	if id == "" || id == "0" || install == "" || install == "0" {
		return RegisterResult{}, errNoGuest
	}
	return RegisterResult{DeviceID: id, InstallID: install, NewUser: env.NewUser, DeviceToken: env.DeviceToken, KlinkEgdi: env.KlinkEgdi.String()}, nil
}

type noGuestError struct{}

func (noGuestError) Error() string { return "anonymous registration returned no guest identity" }

var errNoGuest = noGuestError{}

func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

// BuildTVRegisterBody builds the live registration body: the
// shape the TV client generation registers with (74332 header,
// sig_hash, no OAID object, oaid_may_support=false, carrier/ROM
// fingerprints, Xiaomi device). Sandbox probe 2026-12-15: a
// TV-registered identity (lf host, this body, TV query/headers,
// 73932 UA) issued on the PLAYER channel at t0 (20530B, 5 tiers)
// where a doc-registered identity (lq host, 74732 header, OAID
// object) was empty on the same channel; docV5 was empty for
// both, and by t+80s every channel was empty (new-identity short
// window). Field order is the wire order; ids come from the
// caller. The doc builder (BuildRegisterBody) is retained unused.
func BuildTVRegisterBody(p RegisterIdentity, now time.Time) ([]byte, error) {
	d := p.Device.OrDefault()
	channel, _ := json.Marshal(d.Channel)
	cdid, _ := json.Marshal(p.CDID)
	openudid, _ := json.Marshal(p.OpenUDID)
	clientudid, _ := json.Marshal(p.ClientUDID)
	reqID, _ := json.Marshal(p.ReqID)
	modelJSON, _ := json.Marshal(d.Model)
	brandJSON, _ := json.Marshal(d.Brand)
	osVersionJSON, _ := json.Marshal(d.OSVersion)
	resolutionJSON, _ := json.Marshal(resolutionHxW(d.Resolution))
	oaidJSON, _ := json.Marshal(BuildBootstrapOAID(p.OAID, p.OAIDReqID, p.OAIDQueryTimes, now.Add(-200*time.Millisecond)))
	rom, romVersion := romFields(d)
	romJSON, _ := json.Marshal(rom)
	romVersionJSON, _ := json.Marshal(romVersion)
	header := `{"display_name":"红果免费短剧","update_version_code":74332,"manifest_version_code":74332,` +
		`"app_version_minor":"7.4.3.32","aid":8662,"channel":` + string(channel) +
		`,"package":"com.phoenix.read","app_version":"7.4.3.32","version_code":74332,` +
		`"sdk_version":"` + RegisterSDKVersion + `","sdk_target_version":29,` +
		`"os":"Android","os_version":` + string(osVersionJSON) + `,"os_api":` + strconv.Itoa(d.OSAPI) +
		`,"device_model":` + string(modelJSON) + `,"device_brand":` + string(brandJSON) +
		`,"device_manufacturer":` + string(brandJSON) + `,"cpu_abi":"arm64-v8a","release_build":"b5e187f",` +
		`"density_dpi":` + strconv.Itoa(d.DPI) + `,"display_density":"` + displayDensityForDPI(d.DPI) + `","resolution":` + string(resolutionJSON) +
		`,"language":"zh","timezone":8,"access":"wifi","not_request_sender":0,"carrier":"CHINA MOBILE",` +
		`"mcc_mnc":"46000","rom":` + string(romJSON) + `,"rom_version":` + string(romVersionJSON) + `,` +
		`"cdid":` + string(cdid) + `,"sig_hash":"56a962410c494bbaf0b58dba20cae56f","openudid":` + string(openudid) +
		`,"clientudid":` + string(clientudid) + `,"ipv6_list":[],"region":"CN","tz_name":"Asia/Shanghai",` +
		`"tz_offset":28800,"sim_region":"cn","sim_serial_number":[],"oaid":` + string(oaidJSON) + `,"oaid_may_support":true,` +
		`"req_id":` + string(reqID) + `,"device_platform":"android",` +
		`"custom":{"host_bit":64,"dragon_device_type":"phone","account_region":"cn","account_region_src":"fallback"},` +
		`"pre_installed_channel":"","apk_first_install_time":` + strconv.FormatInt(apkFirstInstallMillis(p, now), 10) +
		`,"is_system_app":0,"sdk_flavor":"china","guest_mode":0}`
	plain := `{"magic_tag":"ss_app_log","header":` + header + `,"_gen_time":` + strconv.FormatInt(now.UnixMilli(), 10) + `}`
	var gz bytes.Buffer
	w, err := gzip.NewWriterLevel(&gz, gzip.DefaultCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write([]byte(plain)); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return TTEncrypt(gz.Bytes()), nil
}

// resolutionHxW 把档案的 "W*H" 分辨率写成官方注册头的
// "HxW" 形式（高在前，如 2670x1200）。
func resolutionHxW(res string) string {
	parts := strings.Split(res, "*")
	if len(parts) != 2 {
		return strings.Replace(res, "*", "x", 1)
	}
	a, err1 := strconv.Atoi(parts[0])
	b, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return strings.Replace(res, "*", "x", 1)
	}
	if a > b {
		a, b = b, a
	}
	// a=宽 b=高，官方写高x宽。
	return strconv.Itoa(b) + "x" + strconv.Itoa(a)
}
