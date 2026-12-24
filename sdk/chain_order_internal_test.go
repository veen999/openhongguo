package sdk

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestResolveChainOrderCatalogShape 无首选无配置：目录形状一致
// 通道置前、videoModelV5 殿后；存量首选 v5 不置前。
func TestResolveChainOrderCatalogShape(t *testing.T) {
	want := []string{channelPlayer, channelPlayerDL4, channelPlayerV1, channelDocV5, channelTabMulti, channelMobileSparse, channelLegacyPreload, channelMultiV2, channelMulti, channelTab, channelLegacyDefault, channelLegacyDetail, channelVideoModelV5}
	assertOrder(t, resolveChainOrder(registrationCatalog, "", "", "", false), want)
	assertOrder(t, resolveChainOrder(registrationLegacyCatalog, channelVideoModelV5, "", "", false), want)
}

// TestResolveChainOrderPreferredFrontmost 有效首选排最前面，
// 压过 AB 配置、形状序与下载置前。
func TestResolveChainOrderPreferredFrontmost(t *testing.T) {
	got := resolveChainOrder(registrationCatalog, channelTabMulti, "V1", "V1", true)
	if got[0] != channelTabMulti {
		t.Fatalf("preferred order = %v, want tabmulti frontmost", got)
	}
	// 首选记录时无配置：配置出现不视为变化，首选保持最前。
	got = resolveChainOrder(registrationCatalog, channelTabMulti, "", "V1", false)
	if got[0] != channelTabMulti {
		t.Fatalf("legacy preferred order = %v, want tabmulti frontmost", got)
	}
}

// TestResolveChainOrderConfigChange 配置在首选记录后变化：AB
// 位重新生效一轮（AB 通道居链首）；下载同动态序。
func TestResolveChainOrderConfigChange(t *testing.T) {
	got := resolveChainOrder(registrationCatalog, channelTabMulti, "V1", "V2 · dr_scene", false)
	if got[0] != channelDocV5 {
		t.Fatalf("config-changed order = %v, want AB docv5 front", got)
	}
	got = resolveChainOrder(registrationCatalog, "", "", "V1", false)
	if got[0] != channelMulti {
		t.Fatalf("V1 no-preferred order = %v, want AB multi front", got)
	}
	got = resolveChainOrder(registrationCatalog, "", "", "V1", true)
	if got[0] != channelMulti {
		t.Fatalf("download order = %v, want AB multi front (download same dynamic order)", got)
	}
	got = resolveChainOrder(registrationUnifiedEnriched, "", "", "V2 · dr_scene", true)
	if got[0] != channelDocV5 {
		t.Fatalf("enriched download order = %v, want AB docv5 front", got)
	}
}

// TestPreferredStateMachine 成功→下轮链首；首选空发放→立即
// 撤销、新成功接任；v5 存量首选被清除；持久化往返。
func TestPreferredStateMachine(t *testing.T) {
	c := healthTestClient()
	c.channels.recordSuccess(channelTabMulti, healthT0, "V1")
	if got := c.probeChannelOrder(registrationCatalog); got[0] != channelTabMulti {
		t.Fatalf("after success head = %v, want tabmulti", got)
	}
	// 首选空发放：撤销 + down；下轮落 AB/形状序。
	c.channels.recordEmpty(channelTabMulti, healthT0)
	if pref, _ := c.channels.preferredChannel(healthT0); pref != "" {
		t.Fatalf("preferred after empty = %q, want cleared", pref)
	}
	if got := c.probeChannelOrder(registrationCatalog); got[0] != channelPlayer {
		t.Fatalf("after demotion head = %v, want shape-order player (no config)", got)
	}
	// 新成功接任并持久化往返（重启恢复）。
	c.channels.recordSuccess(channelPlayerV1, healthT0, "V1")
	pref, prefConfig, states := c.channels.snapshot(healthT0)
	c2 := healthTestClient()
	c2.channels.restore(pref, prefConfig, states)
	if got := c2.probeChannelOrder(registrationCatalog); got[0] != channelPlayerV1 {
		t.Fatalf("restored head = %v, want playerv1", got)
	}
	// 目录身份存量 v5 首选：清除且不置前。
	c2.channels.restore(channelVideoModelV5, "", nil)
	if got := c2.probeChannelOrder(registrationCatalog); got[0] == channelVideoModelV5 {
		t.Fatalf("v5 guard head = %v, must not front videomodelv5", got)
	}
	if pref, _ := c2.channels.preferredChannel(healthT0); pref != "" {
		t.Fatalf("v5 preferred = %q, want cleared", pref)
	}
}

func assertOrder(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

// TestVideoModelV5EmptyDoesNotRotateHosts 空发放不轮换主机：
// 一发空响应即返回 ErrAnonymousLimited，不再打其余三台。
func TestVideoModelV5EmptyDoesNotRotateHosts(t *testing.T) {
	var mu sync.Mutex
	var hosts []string
	c := &Client{
		apiOrigin:    defaultAPIOrigin,
		clock:        time.Now,
		authProvider: AnonymousProvider{},
		transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			mu.Lock()
			hosts = append(hosts, req.URL)
			mu.Unlock()
			return &Response{StatusCode: 200, Body: []byte("  ")}, nil
		}},
	}
	p := &DeviceProfile{DeviceID: "111", InstallID: "222", CDID: "cdid"}
	_, err := c.videoModelV5Attempt(context.Background(), p, "7100000000000201", 1)
	if !errors.Is(err, ErrAnonymousLimited) {
		t.Fatalf("err = %v, want ErrAnonymousLimited", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(hosts) != 1 {
		t.Fatalf("hosts hit = %v, want exactly 1 (no rotation on empty)", hosts)
	}
	if !strings.Contains(hosts[0], "sinfonlineb") {
		t.Fatalf("first host = %s, want B host", hosts[0])
	}
}
