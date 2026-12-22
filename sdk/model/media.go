package model

import (
	"fmt"
	"sort"
	"strings"
)

// Playback 是一个已解析的匿名媒体模型。它描述服务端提供的内容，
// 从不携带解密密钥或许可证材料。
type Playback struct {
	EpisodeID string `json:"episode_id"`
	// VideoID 是分集背后的媒体 id。
	VideoID string `json:"video_id,omitempty"`
	// MediaType 是服务端的媒体类型，例如 "video"。
	MediaType       string `json:"media_type,omitempty"`
	DurationSeconds int    `json:"duration_seconds,omitempty"`
	// ExpiresAt 是流 URL 失效的时间，单位是 unix 秒。
	ExpiresAt int64 `json:"expires_at,omitempty"`
	// Protected 标记加密的分集；参见 Stream.Protected。
	Protected bool     `json:"protected"`
	Streams   []Stream `json:"streams"`
	// AudioURL 是分段（DASH）作品（如长片电影）的独立音轨。
	// 单文件的表示形式留空。
	AudioURL string `json:"audio_url,omitempty"`
	// FallbackAPI 是模型自带的 fallback_api 地址（vid 生态的
	// fplay 接口，query 带 codec_type）：全 ByteVC2 时改
	// codec_type=3 重取可得 bytevc1 明文流（2026-12-23 实测）。
	// 带签名的取流地址，不序列化、不写日志。
	FallbackAPI string `json:"-"`
	// KeyMaterial 是服务端包装过的内容密钥（encrypt_info.spade_a）。
	// 它是不透明的 DRM 材料：从不序列化、不写日志、不复制进流，
	// 只有解密路径读取它。
	KeyMaterial string `json:"-"`
}

// ContentKey 是受保护播放模型的 CENC（cenc-aes-ctr）内容密钥，
// 由 sdk.ContentKey 还原。
type ContentKey struct {
	// Hex 是 16 字节 AES 密钥的小写十六进制形式，
	// 即 ffmpeg 的 -decryption_key 和播放器的 ClearKey 配置接受的形式。
	Hex string `json:"key"`
	// Version 是播放器在密钥旁读取的方案标记。
	Version string `json:"version,omitempty"`
}

// Stream 是媒体模型中的一个表示形式。Protected
// 标记官方客户端在内部解密的表示形式；sdk.ContentKey 从模型的 KeyMaterial
// 还原它的密钥。
type Stream struct {
	// Definition 是分辨率标签（"720p"）；Quality 是服务端的画质标签
	// （"normal"）。
	Definition string `json:"definition,omitempty"`
	Quality    string `json:"quality,omitempty"`
	Codec      string `json:"codec,omitempty"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
	// Bitrate 的单位是 bit/s；Size 是文件大小，单位是字节。
	Bitrate int64 `json:"bitrate,omitempty"`
	Size    int64 `json:"size,omitempty"`
	// BackupURL 是同一文件的第二个 CDN 地址（BackupURLs 的首个，
	// 为旧调用方保留）；BackupURLs 是全部备用 CDN 地址（不含 URL
	// 本身、已去重），下载传输在主地址限速/失败时逐个轮换。
	URL        string   `json:"url,omitempty"`
	BackupURL  string   `json:"backup_url,omitempty"`
	BackupURLs []string `json:"backup_urls,omitempty"`
	// HLS 标记 m3u8 播放列表；Dash 标记分段（DASH）的表示形式。
	HLS       bool `json:"hls,omitempty"`
	Dash      bool `json:"dash,omitempty"`
	Protected bool `json:"protected"`
	// Encryption 是受保护流的加密方案，例如 "cenc-aes-ctr"。
	Encryption string `json:"encryption,omitempty"`
}

// IsByteVC2 判断服务端 codec_type 是否为 ByteVC2。官方播放器有
// 私有解码器，Android 系统/ExoPlayer 没有：选中 bvc2 会有声音、
// 弹幕和进度，画面恒黑，落盘文件在系统播放器里同样黑屏。
// codec_type 实测有 bytevc2，样本条目是 bvc2，两种拼写都认。
func (s Stream) IsByteVC2() bool {
	codec := strings.NewReplacer("-", "", "_", "", " ", "", ".", "").Replace(strings.ToLower(strings.TrimSpace(s.Codec)))
	return codec == "bytevc2" || codec == "bvc2"
}

// HasPlayableStream 报告模型里是否存在系统/ExoPlayer 能解码的流
// （有 URL 且非 ByteVC2）。全 bvc2 模型对本客户端等于没取到流：
// 取址链必须继续换通道/参数重取（2026-12-23 吾儿勤勉 44/45 集
// multi 家族全 bvc2、PLAYER 通道同集下发 bytevc1 五档实测），
// 不能在第一个非空模型处停。
func (p *Playback) HasPlayableStream() bool {
	if p == nil {
		return false
	}
	for _, s := range p.Streams {
		if strings.TrimSpace(s.URL) != "" && !s.IsByteVC2() {
			return true
		}
	}
	return false
}

// Select 选出一个可播放的表示形式。quality 为空时，先选最高分辨率，
// 再选最高码率。"worst" 选最低的。其他值匹配分辨率标签（"720p"）、
// 画质标签（"normal"）或编码。没有 URL 的流永远不会被选中。
func (p *Playback) Select(quality string) (Stream, error) {
	if p == nil {
		return Stream{}, fmt.Errorf("playback model is missing")
	}
	usable := make([]Stream, 0, len(p.Streams))
	for _, s := range p.Streams {
		if strings.TrimSpace(s.URL) != "" && !s.IsByteVC2() {
			usable = append(usable, s)
		}
	}
	if len(usable) == 0 {
		return Stream{}, fmt.Errorf("playback model has no supported stream URL")
	}
	sort.SliceStable(usable, func(i, j int) bool {
		hi, hj := heightRank(usable[i]), heightRank(usable[j])
		if hi != hj {
			return hi < hj
		}
		return usable[i].Bitrate < usable[j].Bitrate
	})
	want := strings.ToLower(strings.TrimSpace(quality))
	switch want {
	case "", "best":
		return usable[len(usable)-1], nil
	case "worst":
		return usable[0], nil
	}
	for _, s := range usable {
		if strings.EqualFold(s.Definition, quality) || strings.EqualFold(s.Quality, quality) || strings.EqualFold(s.Codec, quality) {
			return s, nil
		}
	}
	return Stream{}, fmt.Errorf("quality %q is not offered (available: %s)", quality, strings.Join(definitions(usable), " "))
}

// heightRank 给表示形式排序。显式的高度优先；
// 否则取分辨率标签开头的数字（"1080p"、"720p"）。
func heightRank(s Stream) int {
	if s.Height > 0 {
		return s.Height
	}
	digits := 0
	for _, r := range s.Definition {
		if r < '0' || r > '9' {
			break
		}
		digits = digits*10 + int(r-'0')
	}
	if digits > 0 {
		return digits
	}
	return s.Width
}

func definitions(streams []Stream) []string {
	out := make([]string, 0, len(streams))
	for _, s := range streams {
		switch {
		case s.Definition != "":
			out = append(out, s.Definition)
		case s.Quality != "":
			out = append(out, s.Quality)
		default:
			out = append(out, "unknown")
		}
	}
	return out
}
