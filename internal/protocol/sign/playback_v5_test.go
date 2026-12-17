package sign

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestPlaybackV5SignKeepsTheTicketSlot(t *testing.T) {
	s := NewPlaybackV5Signer(1_794_000_000_000)
	body := []byte("gzip bytes")
	query, headers, err := s.Sign([][2]string{{"a", "1"}, {"_rticket", ""}, {"device_id", "7100000000000001"}}, 1_794_000_000_123, body, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(query, "a=1&_rticket=") || !strings.HasSuffix(query, "&device_id=7100000000000001") || strings.Count(query, "_rticket=") != 1 {
		t.Fatalf("query = %s", query)
	}
	if headers["x-medusa"] == "" || headers["x-helios"] == "" || headers["x-ss-stub"] == "" {
		t.Fatalf("headers = %v", headers)
	}
	query, _, err = s.Sign([][2]string{{"a", "1"}, {"device_id", "7100000000000001"}}, 1_794_000_000_123, body, nil)
	if err != nil || !strings.HasPrefix(query, "a=1&device_id=7100000000000001&_rticket=") {
		t.Fatalf("appended ticket query = %s err %v", query, err)
	}
}

// docV5 通道改走 SignPlaybackV5InPlace（v04.10.03 世代）：
// pairs 无 ts、_rticket 空占位就地填充，medusa 前缀解出
// v5Magic 而非旧 v04.06.04 的 playbackV5Magic。
func TestSignPlaybackV5InPlaceDocShapeGeneration(t *testing.T) {
	pairs := [][2]string{{"device_platform", "android"}, {"_rticket", ""}, {"app_name", "nh_main"}, {"version_name", "7.4.3.32"}, {"iid", "2"}, {"device_id", "1"}}
	id := V5Identity{DeviceID: "1", VersionName: "7.4.3.32", Channel: "xiaomi_8662_64", OSVersion: "14", DeviceType: "23127PN0CC", DeviceBrand: "Xiaomi"}
	query, headers, ok := SignPlaybackV5InPlace(pairs, 1_700_000_000_123, id, []byte("gzip bytes"), nil)
	if !ok {
		t.Fatal("signing branch unavailable")
	}
	if strings.Contains(query, "ts=") || !strings.Contains(query, "_rticket=1700000000") ||
		strings.Index(query, "iid=") > strings.Index(query, "device_id=") {
		t.Fatalf("query shape changed: %s", query)
	}
	raw, err := base64.StdEncoding.DecodeString(headers["x-medusa"])
	if err != nil || len(raw) < 20 {
		t.Fatalf("medusa decode: %v len=%d", err, len(raw))
	}
	khronos := uint32(1_700_000_000)
	prefix := append([]byte(nil), raw[:20]...)
	for i := range prefix {
		prefix[i] ^= byte(khronos >> (uint(i&3) * 8))
	}
	if string(prefix[:4]) != string(le32(5)) || string(prefix[4:]) != string(v5Magic) {
		t.Fatalf("medusa prefix = %x, want v04.10.03 v5Magic", prefix)
	}
	if string(prefix[4:]) == string(playbackV5Magic) {
		t.Fatal("medusa still v04.06.04 generation")
	}
}
