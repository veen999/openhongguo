package sdk

// Unit tests for the multi playback channels (2026-11-11): response
// extraction from data.video_model_data[<episode>] and the request
// shapes. No network.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk/model"
)

const multiModelObj = `{"status":10,"video_id":"v-multi","video_list":{"540p":{"main_url":"https://media.invalid/540.mp4","video_meta":{"definition":"540p","vheight":960}}}}`

func TestParseMultiPlaybackVideoModelData(t *testing.T) {
	modelStr, _ := json.Marshal(multiModelObj)
	raw := []byte(`{"code":0,"data":{"video_model_data":{"7699003626647194649":{"video_model":` + string(modelStr) + `}}}}`)
	pb, err := parseMultiPlayback(raw, "7699003626647194649")
	if err != nil {
		t.Fatalf("parseMultiPlayback: %v", err)
	}
	if pb == nil || len(pb.Streams) == 0 {
		t.Fatalf("expected streams, got %+v", pb)
	}
	if got := pb.Streams[0].URL; got != "https://media.invalid/540.mp4" {
		t.Fatalf("stream URL = %q", got)
	}
}

func TestParseMultiPlaybackMissingEpisode(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"video_model_data":{"111":{"video_model":"{}"}}}}`)
	if _, err := parseMultiPlayback(raw, "7699003626647194649"); err == nil {
		t.Fatal("expected error for missing episode entry")
	}
}

func TestMultiPlaybackBodyShape(t *testing.T) {
	c := &Client{}
	body, err := c.mixedPlaybackBody([]string{"7699003626647194649"}, "", 3)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		BizParam map[string]any `json:"biz_param"`
		Mixed    map[string]any `json:"mixed_video_id_map"`
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.BizParam["device_level"] != float64(1) {
		t.Fatalf("multi device_level = %v, want 1", decoded.BizParam["device_level"])
	}
	if decoded.BizParam["video_platform"] != float64(1024) {
		t.Fatalf("video_platform = %v", decoded.BizParam["video_platform"])
	}
	// 官方口径：need_all_video_definition=false、
	// detail_page_version=null（键在、值为 null）。
	if decoded.BizParam["need_all_video_definition"] != false {
		t.Fatalf("need_all_video_definition = %v, want false (official)", decoded.BizParam["need_all_video_definition"])
	}
	if v, ok := decoded.BizParam["detail_page_version"]; !ok || v != nil {
		t.Fatalf("detail_page_version = %v (present=%v), want null", v, ok)
	}
	// 普通短剧分桶 key "1"，不再写死 1004。
	ids, ok := decoded.Mixed["1"].([]any)
	if !ok || len(ids) != 1 || ids[0] != "7699003626647194649" {
		t.Fatalf("mixed_video_id_map = %v, want key \"1\"", decoded.Mixed)
	}
	if _, bad := decoded.Mixed["1004"]; bad {
		t.Fatalf("mixed_video_id_map must not carry 1004 for normal drama: %v", decoded.Mixed)
	}
}

func TestTabMultiPairsShape(t *testing.T) {
	id := protocol.SearchIdentity{DeviceID: "123", InstallID: "456", CDID: "cdid", OpenUDID: "ouid"}
	pairs := protocol.SignedVideoTabMultiPairs(id, "7699003626647194649")
	joined := ""
	byKey := map[string]string{}
	for _, p := range pairs {
		joined += p[0] + "=" + p[1] + "&"
		byKey[p[0]] = p[1]
	}
	for key, want := range map[string]string{
		"video_id": "7699003626647194649", "video_id_type": "0", "device_level": "1",
		"need_all_video_definition": "1", "need_mp4_align": "0", "use_os_player": "0",
		"video_platform": "1024", "source": "0",
		"version_code": protocol.TabVersionCode, "version_name": protocol.TabVersionName,
	} {
		if byKey[key] != want {
			t.Fatalf("pair %s = %q, want %q (all: %s)", key, byKey[key], want, joined)
		}
	}
	if _, ok := byKey["openudid"]; ok {
		t.Fatalf("playback pairs must not carry openudid: %s", joined)
	}
	if !strings.HasPrefix(joined, "ac=wifi&") || !strings.Contains(joined, "&device_id=123&iid=456&cdid=cdid&video_id=") {
		t.Fatalf("pairs should be device fields, then device_id/iid/cdid, then video params: %s", joined)
	}
}

func TestMultiPlaybackBodyV2DeviceLevel(t *testing.T) {
	c := &Client{}
	body, err := c.mixedPlaybackBody([]string{"7699003626647194649"}, "player", 1)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		BizParam map[string]any `json:"biz_param"`
		DrScene  string         `json:"dr_scene"`
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.BizParam["device_level"] != float64(1) || decoded.DrScene != "player" {
		t.Fatalf("multiV2 body = %s, want device_level 1 + dr_scene player", body)
	}
	if decoded.BizParam["need_all_video_definition"] != false {
		t.Fatalf("multiV2 need_all_video_definition = %v, want false", decoded.BizParam["need_all_video_definition"])
	}
}

// officialMixedBody 把 protocol 体对齐官方 biz_param，其余保留；
// playbackHeaders 每请求 fresh x-reading-request + cpu_abi。
func TestOfficialMixedBodyAndPlaybackHeaders(t *testing.T) {
	raw, err := protocol.PlaybackV5Body("7699003626647194649")
	if err != nil {
		t.Fatal(err)
	}
	body, err := officialMixedBody(raw)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		BizParam map[string]any `json:"biz_param"`
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.BizParam["need_all_video_definition"] != false {
		t.Fatalf("need_all = %v, want false", decoded.BizParam["need_all_video_definition"])
	}
	if v, ok := decoded.BizParam["detail_page_version"]; !ok || v != nil {
		t.Fatalf("detail_page_version = %v present=%v, want null", v, ok)
	}
	if decoded.BizParam["device_level"] != float64(1) {
		t.Fatalf("device_level must be forced to 1 against ByteVC2, got %v", decoded.BizParam["device_level"])
	}

	c := &Client{}
	h1 := c.playbackHeaders(map[string]string{}, model.DefaultDevice, protocol.PlaybackVersionCode, 1700000000123)
	h2 := c.playbackHeaders(map[string]string{}, model.DefaultDevice, protocol.PlaybackVersionCode, 1700000000123)
	if h1["cpu_abi"] != "arm64-v8a" {
		t.Fatalf("cpu_abi = %q", h1["cpu_abi"])
	}
	if !strings.HasPrefix(h1["x-reading-request"], "1700000000123-") {
		t.Fatalf("x-reading-request = %q, want fresh ticket prefix", h1["x-reading-request"])
	}
	if h1["x-reading-request"] == h2["x-reading-request"] {
		t.Fatalf("x-reading-request reused across requests: %q", h1["x-reading-request"])
	}
}
