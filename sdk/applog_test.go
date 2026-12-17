package sdk

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestApplogTrustChainAndRefresh(t *testing.T) {
	var alert, applog, settings, register atomic.Int32
	now := time.UnixMilli(1700000000000)
	p := legacyProfile()
	p.KlinkEgdi = "k1"
	p.State = &IdentityState{RegisteredAt: now.Add(-7 * time.Hour).UnixMilli()}
	store := &identityTestStore{p: p}
	c, err := NewClient(Options{
		Transport: remoteStubTransport{handler: func(req *Request) (*Response, error) {
			switch {
			case strings.Contains(req.URL, "app_alert_check"):
				alert.Add(1)
				if req.Headers["x-tt-dt"] == "" || !strings.Contains(req.URL, "klink_egdi=") {
					t.Errorf("alert missing token/klink")
				}
			case strings.Contains(req.URL, "app_log"):
				applog.Add(1)
			case strings.Contains(req.URL, "log_settings"):
				settings.Add(1)
				if req.Method != "POST" {
					t.Errorf("log_settings method=%s want POST", req.Method)
				}
			case strings.Contains(req.URL, "device_register"):
				register.Add(1)
				return &Response{StatusCode: 200, Cookies: map[string]string{"ttreq": "t2"},
					Body: []byte(`{"device_id_str":"111222333","install_id_str":"444555666","device_token":"tok2","klink_egdi":"k2"}`)}, nil
			}
			return jsonResponse(200, map[string]any{"message": "success"}), nil
		}},
		ProfileStore: store, Clock: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	got := p
	c.maybeRefreshIdentityLocked(ctx, got)
	c.fetchLogSettingsLocked(ctx, got)
	c.maybeAppAlertCheckLocked(ctx, got, false)
	c.maybeAppLogLocked(ctx, got, "session", false)
	// ensureGuest: 6h refresh + log_settings + alert + app_log session
	if register.Load() != 1 || got.DeviceID != "111222333" || got.DeviceToken != "tok2" || got.KlinkEgdi != "k2" {
		t.Fatalf("refresh register=%d id=%s token=%s klink=%s", register.Load(), got.DeviceID, got.DeviceToken, got.KlinkEgdi)
	}
	if settings.Load() != 1 || alert.Load() != 1 || applog.Load() != 1 {
		t.Fatalf("settings=%d alert=%d applog=%d", settings.Load(), alert.Load(), applog.Load())
	}
	// second round same instant: all throttled
	c.maybeRefreshIdentityLocked(ctx, got)
	c.fetchLogSettingsLocked(ctx, got)
	c.maybeAppAlertCheckLocked(ctx, got, false)
	c.maybeAppLogLocked(ctx, got, "session", false)
	if register.Load() != 1 || settings.Load() != 1 || alert.Load() != 1 || applog.Load() != 1 {
		t.Fatalf("not throttled register=%d settings=%d alert=%d applog=%d",
			register.Load(), settings.Load(), alert.Load(), applog.Load())
	}
}
