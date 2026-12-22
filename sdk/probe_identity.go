package sdk

import "context"

// 检测隔离（hongguoTV 口径）：算法模式检测用正式身份的内存
// 副本跑取址链，检测不改正式身份、不记首选/健康、不下本地
// 判定、不持久化。副本与正式身份同 device_id/install_id，
// 回答「这台身份现在能不能取到流」；检测的成败只展示在弹层，
// 正式状态由真实播放路径维护。
type probeProfileKey struct{}

func withProbeProfile(ctx context.Context, p *DeviceProfile) context.Context {
	return context.WithValue(ctx, probeProfileKey{}, p)
}

func probeProfile(ctx context.Context) *DeviceProfile {
	p, _ := ctx.Value(probeProfileKey{}).(*DeviceProfile)
	return p
}

// cloneDeviceProfile 深拷贝档案（含 Device 与 State），检测副本
// 的任何改写都不回流正式档案。
func cloneDeviceProfile(p *DeviceProfile) *DeviceProfile {
	if p == nil {
		return nil
	}
	out := *p
	if p.Device != nil {
		dev := *p.Device
		out.Device = &dev
	}
	if p.State != nil {
		st := *p.State
		if p.State.Channels != nil {
			st.Channels = make(map[string]ChannelHealthState, len(p.State.Channels))
			for k, v := range p.State.Channels {
				st.Channels[k] = v
			}
		}
		if p.State.RegistrationAttempts != nil {
			st.RegistrationAttempts = append([]int64(nil), p.State.RegistrationAttempts...)
		}
		if p.State.DanmakuProfile != nil {
			// 弹幕专用身份深拷贝（其自身 State 不再嵌套弹幕身份，
			// 防别名回流也防无限递归）。
			dp := cloneDeviceProfile(p.State.DanmakuProfile)
			if dp.State != nil {
				dp.State.DanmakuProfile = nil
			}
			st.DanmakuProfile = dp
		}
		if p.State.PlaybackAltProfile != nil {
			ap := cloneDeviceProfile(p.State.PlaybackAltProfile)
			if ap.State != nil {
				ap.State.DanmakuProfile = nil
				ap.State.PlaybackAltProfile = nil
			}
			st.PlaybackAltProfile = ap
		}
		if p.State.PlaybackAltRegistrationAttempts != nil {
			st.PlaybackAltRegistrationAttempts = append([]int64(nil), p.State.PlaybackAltRegistrationAttempts...)
		}
		out.State = &st
	}
	return &out
}
