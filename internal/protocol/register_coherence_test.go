package protocol

import "testing"

// 注册响应 klink_egdi 解析（字符串与数字两种形态）并随
// RegisterResult 返回；缺失时为空、不影响注册成功判定。
func TestParseRegisterKlinkEgdi(t *testing.T) {
	r, err := ParseRegister([]byte(`{"device_id_str":"111","install_id_str":"222","new_user":1,"device_token":"tok","klink_egdi":"klink-abc"}`))
	if err != nil {
		t.Fatal(err)
	}
	if r.KlinkEgdi != "klink-abc" || r.DeviceToken != "tok" || r.NewUser != 1 {
		t.Fatalf("result = %+v", r)
	}
	r, err = ParseRegister([]byte(`{"device_id_str":"111","install_id_str":"222","klink_egdi":12345}`))
	if err != nil || r.KlinkEgdi != "12345" {
		t.Fatalf("numeric klink = %+v err=%v", r, err)
	}
	r, err = ParseRegister([]byte(`{"device_id_str":"111","install_id_str":"222"}`))
	if err != nil || r.KlinkEgdi != "" {
		t.Fatalf("missing klink = %+v err=%v", r, err)
	}
}

// display_density 必须与 density_dpi 同档：460dpi 是 xxhdpi。
func TestDisplayDensityForDPI(t *testing.T) {
	for dpi, want := range map[int]string{
		120: "ldpi", 160: "mdpi", 240: "hdpi", 320: "xhdpi",
		460: "xxhdpi", 480: "xxhdpi", 640: "xxxhdpi",
	} {
		if got := displayDensityForDPI(dpi); got != want {
			t.Fatalf("dpi %d density = %q, want %q", dpi, got, want)
		}
	}
}

// klink_egdi 进公共参数 query：目录、播放多集、docV5、稀疏
// 模板都带；身份无 klink 时 pair 集与抓包形状完全一致（省略）。
func TestKlinkEgdiCommonParams(t *testing.T) {
	id := SearchIdentity{DeviceID: "111", InstallID: "222", CDID: "cdid", OpenUDID: "open", KlinkEgdi: "klink-abc"}
	has := func(pairs [][2]string) bool {
		for _, kv := range pairs {
			if kv[0] == "klink_egdi" && kv[1] == "klink-abc" {
				return true
			}
		}
		return false
	}
	for name, pairs := range map[string][][2]string{
		"device":   DeviceQueryPairs(id),
		"multi":    PlaybackMultiPairs(id),
		"tabmulti": SignedVideoTabMultiPairs(id, "7100000000000201"),
		"v5":       PlaybackV5Pairs(id),
		"v041003":  PlaybackV041003Pairs(id),
		"docv5":    PlaybackDocV5Pairs(id),
		"sparse":   PlaybackV5SparsePairs(id.DeviceID, id.InstallID, id.CDID, id.KlinkEgdi),
	} {
		if !has(pairs) {
			t.Fatalf("%s pairs missing klink_egdi: %v", name, pairs)
		}
	}
	id.KlinkEgdi = ""
	for name, pairs := range map[string][][2]string{
		"device": DeviceQueryPairs(id),
		"docv5":  PlaybackDocV5Pairs(id),
		"sparse": PlaybackV5SparsePairs(id.DeviceID, id.InstallID, id.CDID),
	} {
		for _, kv := range pairs {
			if kv[0] == "klink_egdi" {
				t.Fatalf("%s pairs carry empty klink_egdi: %v", name, pairs)
			}
		}
	}
}
