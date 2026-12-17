package protocol

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha512"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/beilunyang/openhongguo/sdk/model"
)

// doc §1.2 pairs: exact order and values, app_name=nh_main
// (not the catalog AppName), pv_player group present, iid
// before device_id, no ts pair.
func TestPlaybackDocV5PairsExactOrder(t *testing.T) {
	id := SearchIdentity{DeviceID: "111", InstallID: "222", CDID: "cdid-x", Device: model.DefaultDevice}
	pairs := PlaybackDocV5Pairs(id)
	want := [][2]string{
		{"device_platform", "android"}, {"os", "android"}, {"ssmix", "a"},
		{"_rticket", ""}, {"cdid", "cdid-x"}, {"channel", "xiaomi_8662_64"},
		{"aid", "8662"}, {"app_name", "nh_main"}, {"version_code", "74332"},
		{"version_name", "7.4.3.32"}, {"manifest_version_code", "74332"},
		{"update_version_code", "74332"}, {"resolution", "1200*2670"},
		{"dpi", "460"}, {"device_type", "23127PN0CC"}, {"device_brand", "Xiaomi"},
		{"language", "zh"}, {"os_api", "34"}, {"os_version", "14"},
		{"ac", "wifi"}, {"host_abi", "arm64-v8a"}, {"dragon_device_type", "phone"},
		{"pv_player", "74332"}, {"compliance_status", "0"},
		{"need_personal_recommend", "1"}, {"player_so_load", "1"},
		{"is_android_pad_screen", "0"}, {"iid", "222"}, {"device_id", "111"},
	}
	if len(pairs) != len(want) {
		t.Fatalf("pairs = %v, want %d entries", pairs, len(want))
	}
	for i := range want {
		if pairs[i] != want[i] {
			t.Fatalf("pairs[%d] = %v, want %v (full %v)", i, pairs[i], want[i], pairs)
		}
		if pairs[i][0] == "ts" {
			t.Fatal("doc pairs must not carry ts")
		}
	}
	if AppName != "novelread" || DocV5AppName != "nh_main" {
		t.Fatalf("AppName=%q DocV5AppName=%q", AppName, DocV5AppName)
	}
	if PathPlaybackDocV5 != "/novel/player/multi_video_model/player/v1" {
		t.Fatalf("path = %q", PathPlaybackDocV5)
	}
	if ua := PlaybackUserAgent(model.DefaultDevice); !strings.Contains(ua, "com.phoenix.read/74332 ") || !strings.Contains(ua, "Cronet/") {
		t.Fatalf("doc UA = %q, want 74332 Cronet", ua)
	}
}

// doc §1.3 body: gzip, device_level=1, dr_scene=player,
// disable_digg_stat=false, mixed key selectable 1004/1.
func TestPlaybackDocV5BodyGzipFields(t *testing.T) {
	for _, key := range []string{"1004", "1", ""} {
		gz, err := PlaybackDocV5Body("7100000000000201", key)
		if err != nil {
			t.Fatal(err)
		}
		if len(gz) < 2 || gz[0] != 0x1f || gz[1] != 0x8b {
			t.Fatalf("body not gzip: %x", gz[:2])
		}
		r, err := gzip.NewReader(bytes.NewReader(gz))
		if err != nil {
			t.Fatal(err)
		}
		plain, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		var body struct {
			BizParam map[string]any      `json:"biz_param"`
			Mixed    map[string][]string `json:"mixed_video_id_map"`
			DrScene  string              `json:"dr_scene"`
		}
		if err := json.Unmarshal(plain, &body); err != nil {
			t.Fatalf("plain %s: %v", plain, err)
		}
		wantKey := key
		if wantKey == "" {
			wantKey = "1004"
		}
		if body.DrScene != "player" || len(body.Mixed) != 1 || body.Mixed[wantKey][0] != "7100000000000201" {
			t.Fatalf("key %q body = %s", key, plain)
		}
		biz := body.BizParam
		if biz["device_level"] != float64(3) || biz["disable_digg_stat"] != false ||
			biz["detail_page_version"] != float64(0) || biz["disable_video_relate_book"] != false ||
			biz["need_all_video_definition"] != true || biz["need_mp4_align"] != false ||
			biz["use_os_player"] != false || biz["use_server_dns"] != false ||
			biz["video_platform"] != float64(1024) || len(biz) != 9 {
			t.Fatalf("biz_param = %v", biz)
		}
	}
}

// Doc registration shape (retained unused): doc §5 74732
// header + OAID object + oaid_may_support + "0" placeholders,
// sig_hash kept per official decompile, doc §5 host
// log5-applog-lq.fqnovel.com; live host is lf (TV shape).
func TestDocRegisterHeaderShape(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_123)
	h := registerHeader(RegisterIdentity{
		CDID: "cdid", OpenUDID: "open", ClientUDID: "client",
		OAID: "oaid-id", OAIDReqID: "oaid-req-id", OAIDQueryTimes: 3, ReqID: "req-id",
	}, now)
	for key, want := range map[string]any{
		"update_version_code": 74732, "manifest_version_code": 74732,
		"version_code": 74732, "app_version": "7.4.7.32",
		"app_version_minor": "7.4.7.32", "aid": 8662,
		"package": "com.phoenix.read", "sig_hash": RegisterSigHash,
		"oaid_may_support": true, "device_id": "0", "install_id": "0",
		"req_id": "req-id", "guest_mode": 0, "is_system_app": 0,
		"sdk_flavor": "china", "device_platform": "android",
	} {
		if h[key] != want {
			t.Fatalf("register %s = %#v, want %#v", key, h[key], want)
		}
	}
	oaid, ok := h["oaid"].(map[string]any)
	if !ok {
		t.Fatalf("oaid = %#v, want object", h["oaid"])
	}
	if oaid["req_id"] != "oaid-req-id" || oaid["id"] != "oaid-id" ||
		oaid["hw_id_version_code"] != "0" || oaid["take_ms"] != "6" ||
		oaid["is_track_limited"] != "false" || oaid["query_times"] != "3" ||
		oaid["time"] != "1699999999923" {
		t.Fatalf("oaid object = %v", oaid)
	}
	plain, err := BuildBootstrapPlaintext(h, now)
	if err != nil {
		t.Fatal(err)
	}
	s := string(plain)
	// Field order: cdid < sig_hash < openudid; oaid object
	// before oaid_may_support before req_id; placeholders last.
	for _, pair := range [][2]string{
		{`"cdid"`, `"sig_hash"`}, {`"sig_hash"`, `"openudid"`},
		{`"oaid":{`, `"oaid_may_support":true`},
		{`"oaid_may_support":true`, `"req_id":"req-id"`},
		{`"device_id":"0"`, `"install_id":"0"`},
	} {
		if strings.Index(s, pair[0]) < 0 || strings.Index(s, pair[0]) > strings.Index(s, pair[1]) {
			t.Fatalf("order %s before %s violated in %s", pair[0], pair[1], s)
		}
	}
	if RegisterHost != "log5-applog-lq.fqnovel.com" || RegisterHostOfficial != "log.snssdk.com" ||
		RegisterHostLF != "log5-applog-lf.fqnovel.com" {
		t.Fatalf("hosts = %q / %q / %q", RegisterHost, RegisterHostOfficial, RegisterHostLF)
	}
	if RegisterVersionCode != "74732" || RegisterVersionName != "7.4.7.32" {
		t.Fatalf("register version = %q %q", RegisterVersionCode, RegisterVersionName)
	}
}

// Live registration body: TV shape 74332 header, sig_hash, no
// OAID object, oaid_may_support=false, carrier/ROM fingerprints.
// Decrypts the tt-data envelope to inspect the plaintext.
func TestTVRegisterBodyShape(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_123)
	body, err := BuildTVRegisterBody(RegisterIdentity{
		CDID: "cdid-x", OpenUDID: "open-x", ClientUDID: "client-x", ReqID: "req-x",
		OAID: "oaid-x", OAIDReqID: "oaid-req-x", OAIDQueryTimes: 2,
		ApkFirstInstallTime: 1_690_000_000_000,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) < 38 || body[0] != 0x74 || body[1] != 0x63 {
		t.Fatalf("envelope = %x", body[:6])
	}
	prefix := body[6:38]
	prefixHash := sha512.Sum512(prefix)
	keyIV := sha512.Sum512(append(prefixHash[:], ttEncryptConstant...))
	block, err := aes.NewCipher(keyIV[:16])
	if err != nil {
		t.Fatal(err)
	}
	plain := make([]byte, len(body)-38)
	cipher.NewCBCDecrypter(block, keyIV[16:32]).CryptBlocks(plain, body[38:])
	pad := int(plain[len(plain)-1])
	plain = plain[:len(plain)-pad]
	if len(plain) < 64 {
		t.Fatalf("decrypted len = %d", len(plain))
	}
	r, err := gzip.NewReader(bytes.NewReader(plain[64:]))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, frag := range []string{
		`"magic_tag":"ss_app_log"`, `"update_version_code":74332`,
		`"manifest_version_code":74332`, `"app_version_minor":"7.4.3.32"`,
		`"app_version":"7.4.3.32"`, `"version_code":74332`,
		`"sig_hash":"` + RegisterSigHash + `"`, `"cdid":"cdid-x"`,
		`"openudid":"open-x"`, `"clientudid":"client-x"`, `"req_id":"req-x"`,
		`"oaid_may_support":true`, `"oaid":{`, `"resolution":"2670x1200"`,
		`"sdk_version":"3.7.0-rc.33-fanqie-xiaoshuo"`, `"sdk_flavor":"china"`,
		`"density_dpi":460`, `"display_density":"xxhdpi"`,
		`"rom":"UKQ1.230804.001"`, `"rom_version":"UKQ1.230804.001 release-keys"`,
		`"custom":{"host_bit":64,"dragon_device_type":"phone","account_region":"cn","account_region_src":"fallback"}`,
		`"carrier":"CHINA MOBILE"`,
		`"id":"oaid-x"`, `"req_id":"oaid-req-x"`, `"query_times":"2"`,
		`"apk_first_install_time":1690000000000`, `"_gen_time":1700000000123`,
	} {
		if !strings.Contains(s, frag) {
			t.Fatalf("TV register plaintext missing %s: %s", frag, s)
		}
	}
	if strings.Contains(s, "74732") {
		t.Fatalf("TV register plaintext carries doc shape: %s", s)
	}
	for _, banned := range []string{`"git_hash"`, "rc.34", `"display_density":"mdpi"`, "eng.root", "W528JS"} {
		if strings.Contains(s, banned) {
			t.Fatalf("TV register plaintext carries incoherent %s: %s", banned, s)
		}
	}
}
