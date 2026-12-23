package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/internal/protocol/sign"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// AudioPlayback 加载一章有声书的播放模型，形状与 ResolvePlayback 相同：
// 各码流的地址、编码、大小。音频同样是 cenc 加密时与 ErrDRMProtected
// 一起返回，交给 ContentKey 取得密钥，之后走与视频相同的解密路径。
//
// 取模接口是 GET /reading/reader/audio/playinfo/，按章单独调用：
// 一次传多章时服务端返回的 item_id 会错位（2026-11-06 实测），所以
// 这里只接受单个章节。
func (c *Client) AudioPlayback(ctx context.Context, bookID, itemID string, toneID int) (*model.Playback, error) {
	return withIdentityGuard(ctx, c, true, func(ctx context.Context) (*model.Playback, error) {
		if !validID(bookID) || !validID(itemID) {
			return nil, fmt.Errorf("invalid book or item ID")
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		attempt := func(tone int) (*model.Playback, error) {
			ticket := c.clock().UnixMilli()
			rawQuery, headers := sign.SignGET(protocol.SignedAudioPlayInfoPairs(c.identity(p), bookID, itemID, tone), ticket, p.DeviceID, protocol.VersionName, nil)
			raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathAudioPlayInfo+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
			if err != nil {
				return nil, err
			}
			playback, err := protocol.ParseAudioPlayInfo(raw, itemID)
			if err != nil {
				if errors.Is(err, protocol.ErrEmptyModel) {
					return nil, ErrAnonymousLimited
				}
				return nil, err
			}
			if playback.Protected {
				return playback, ErrDRMProtected
			}
			return playback, nil
		}
		if toneID != 0 {
			return attempt(toneID)
		}
		// 调用方未指定音色：0 不是平台的「默认音色」，按候选顺序逐个
		// 试（见 audioToneCandidates），只有 NO_THIS_TONE 才换下一个，
		// 其他错误原样返回、不拿换音色掩盖真故障。
		var lastErr error
		for _, tone := range c.audioToneCandidates(ctx, p, bookID) {
			pb, err := attempt(tone)
			if pb != nil {
				return pb, err
			}
			var ce *CodeError
			if errors.As(err, &ce) && ce.Code == 101019 {
				lastErr = err
				continue
			}
			return nil, err
		}
		return nil, lastErr
	})
}

// ToneInfo 查询一本书的音色信息：是否有可播音色，以及本书若是有声书时
// 对应的小说 book_id。小说详情页用它决定「开始收听」指向哪本书。
func (c *Client) ToneInfo(ctx context.Context, bookID string) (*model.ToneInfo, error) {
	return withIdentityGuard(ctx, c, false, func(ctx context.Context) (*model.ToneInfo, error) {
		if !validID(bookID) {
			return nil, fmt.Errorf("invalid book ID")
		}
		p, err := c.ensureSearchGuest(ctx)
		if err != nil {
			return nil, err
		}
		return c.fetchToneInfo(ctx, p, bookID)
	})
}

// fetchToneInfo 在已备好的搜索游客身份上拉一本书的音色表。
func (c *Client) fetchToneInfo(ctx context.Context, p *DeviceProfile, bookID string) (*model.ToneInfo, error) {
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignGET(protocol.SignedToneInfoPairs(c.identity(p), bookID), ticket, p.DeviceID, protocol.VersionName, nil)
	raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathAudioToneInfo+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
	if err != nil {
		return nil, err
	}
	return protocol.ParseToneInfo(raw)
}

// audioToneCandidates 给出调用方未指定音色（tone_id=0）时依次尝试的
// 音色顺序。0 不是平台的「默认音色」，含义随传入 id 而变（2026-11-22
// 实测两本书定案）：
//   - 传入有声书自身的 id（toneinfo 的 relate_novel_bookid 与之不同）
//     时，0 是主播原声；
//   - 传入小说 id 时，小说的真人主播录音在独立的有声书 id 下，小说
//     id 没有 0 号音色——哪怕 toneinfo 的 audio_tones 非空（挂着主播
//     的 abook_id）也一样，playinfo 以 101019 NO_THIS_TONE 拒绝；
//     能播的是 TTS 音色，但并非每个列出的都可播（同书 tone 74/1 可
//     播、tone 4 被拒），故按「推荐音色 → 其余 TTS 音色 → 0」排候选
//     逐个试，成功者即本书默认音色。
//
// 候选表按 book_id 缓存，逐章播放不重复查音色表；音色表拉不到时
// 退回只试 0（保持旧行为）且不缓存。
// audioToneCacheCap 是音色候选表缓存的书数上限：长驻进程逐本
// 听书时旧实现无界增长。超限淘汰约四分之一（任意序），被淘汰
// 的书下次重查音色表即可。
const audioToneCacheCap = 256

func (c *Client) audioToneCandidates(ctx context.Context, p *DeviceProfile, bookID string) []int {
	c.audioToneMu.Lock()
	if list, ok := c.audioToneLists[bookID]; ok {
		out := append([]int(nil), list...)
		c.audioToneMu.Unlock()
		return out
	}
	c.audioToneMu.Unlock()
	ti, err := c.fetchToneInfo(ctx, p, bookID)
	if err != nil || ti == nil {
		return []int{0}
	}
	var out []int
	add := func(t int) {
		for _, x := range out {
			if x == t {
				return
			}
		}
		out = append(out, t)
	}
	if ti.RelateNovelID != "" && ti.RelateNovelID != bookID {
		add(0)
	} else {
		if ti.RecommendTone > 0 {
			add(ti.RecommendTone)
		}
		for _, t := range ti.TTSToneIDs {
			add(t)
		}
		add(0)
	}
	c.audioToneMu.Lock()
	if c.audioToneLists == nil {
		c.audioToneLists = make(map[string][]int)
	}
	if _, ok := c.audioToneLists[bookID]; !ok && len(c.audioToneLists) >= audioToneCacheCap {
		target := audioToneCacheCap * 3 / 4
		for id := range c.audioToneLists {
			if len(c.audioToneLists) <= target {
				break
			}
			delete(c.audioToneLists, id)
		}
	}
	c.audioToneLists[bookID] = append([]int(nil), out...)
	c.audioToneMu.Unlock()
	return out
}

// ChapterContent 读取一章小说正文并解密。正文的内容键与设备身份绑定，
// 每个身份向 /reading/crypt/registerkey 注册一次后整本可读。
//
// content="Invalid"（crypt_status=2）是内容键未注册/绑定失效，
// 不是付费墙：匿名正文全通已实测（含 total_price/is_pub_pay/
// need_unlock 锚点，2026-12-20）。本方法遇 Invalid 或解密失败时
// 先自愈——单飞 force 重注册一次 + 同章重试一次（两种失败共用
// 同一预算，一次调用最多 2 次 full + 1 次额外 registerkey）；
// 自愈后仍 Invalid 才返回 ErrContentLocked。绝不轮换身份、
// 不累计身份异常（classifyIdentityFailure 不计此类）。
func (c *Client) ChapterContent(ctx context.Context, bookID, itemID string) (*model.ChapterContent, error) {
	return withIdentityGuard(ctx, c, false, func(ctx context.Context) (*model.ChapterContent, error) {
		if !validID(bookID) || !validID(itemID) {
			return nil, fmt.Errorf("invalid book or item ID")
		}
		start := c.clock()
		// 身份快照只取一次：register 与 full 共用同一 p，途中
		// 代际变化（轮换/重置）则丢弃结果、用新身份重走一次，
		// 不把旧身份的 Invalid 抛给调用方。
		for restart := 0; ; restart++ {
			gen := c.identityGeneration()
			p, err := c.ensureSearchGuest(ctx)
			if err != nil {
				return nil, err
			}
			content, err := c.chapterContentWithHeal(ctx, p, bookID, itemID)
			if c.identityGeneration() != gen && restart == 0 {
				c.novelLogf("chapter_content book=%s item=%s identity_gen_changed restart=1", bookID, itemID)
				continue
			}
			if err != nil {
				c.novelLogf("chapter_content book=%s item=%s err=%v cost_ms=%d",
					bookID, itemID, err, c.clock().Sub(start).Milliseconds())
				return nil, err
			}
			c.novelLogf("chapter_content book=%s item=%s crypt_status=%d paragraphs=%d free_para=%d para_total=%d cost_ms=%d",
				bookID, itemID, content.CryptStatus, len(content.Paragraphs),
				content.FreeParaCount, content.ParaCount, c.clock().Sub(start).Milliseconds())
			return content, nil
		}
	})
}

// errStaleContentKey 表示缓存的正文内容键解不开当前章节。
var errStaleContentKey = errors.New("openhongguo: cached content key does not decrypt")

// errInvalidContent 表示 full 返回 Invalid/空/crypt_status=2
// （内容键绑定失效），是自愈重试的触发信号，不直接外抛。
var errInvalidContent = errors.New("openhongguo: chapter content invalid (key binding)")

// chapterContentWithHeal 在同一身份快照 p 上取正文；Invalid 与
// 解密失败共用一次「force 重注册 + 重试」预算。
func (c *Client) chapterContentWithHeal(ctx context.Context, p *DeviceProfile, bookID, itemID string) (*model.ChapterContent, error) {
	keyHex, err := c.registerContentKeyFor(ctx, p, false)
	if err != nil {
		return nil, err
	}
	content, err := c.chapterContentOnce(ctx, p, keyHex, bookID, itemID)
	if err == nil {
		return content, nil
	}
	if !errors.Is(err, errInvalidContent) && !errors.Is(err, errStaleContentKey) {
		return nil, err
	}
	// 自愈：绑定失效/键已换——同身份 force 重注册一次再试同章。
	// 不轮换身份：Invalid 不是设备被拒的证据。
	c.novelLogf("chapter_content_heal book=%s item=%s reason=%v action=reregister_retry_once", bookID, itemID, err)
	keyHex, rerr := c.registerContentKeyFor(ctx, p, true)
	if rerr != nil {
		return nil, rerr
	}
	content, err = c.chapterContentOnce(ctx, p, keyHex, bookID, itemID)
	if err == nil {
		c.novelLogf("chapter_content_heal book=%s item=%s result=ok", bookID, itemID)
		return content, nil
	}
	if errors.Is(err, errInvalidContent) {
		c.novelLogf("chapter_content_heal book=%s item=%s result=still_invalid", bookID, itemID)
		return nil, ErrContentLocked
	}
	if errors.Is(err, errStaleContentKey) {
		c.novelLogf("chapter_content_heal book=%s item=%s result=still_undecryptable", bookID, itemID)
		return nil, fmt.Errorf("%w: %w", ErrContentLocked, err)
	}
	return nil, err
}

func (c *Client) chapterContentOnce(ctx context.Context, p *DeviceProfile, keyHex, bookID, itemID string) (*model.ChapterContent, error) {
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignGET(protocol.SignedReaderFullPairs(c.identity(p), bookID, itemID), ticket, p.DeviceID, protocol.VersionName, nil)
	raw, _, err := c.doRaw(ctx, "GET", c.apiOrigin+protocol.PathReaderFull+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), nil)
	if err != nil {
		return nil, err
	}
	full, err := protocol.ParseReaderFull(raw)
	if err != nil {
		return nil, err
	}
	if full.Content == "" || full.Content == "Invalid" || full.CryptStatus == 2 {
		return nil, fmt.Errorf("%w: crypt_status=%d", errInvalidContent, full.CryptStatus)
	}
	var chapterHTML string
	if strings.HasPrefix(strings.TrimSpace(full.Content), "<") {
		// 500003 免加密降级：正文明文 HTML 直通。
		chapterHTML = full.Content
	} else {
		if keyHex == "" {
			return nil, fmt.Errorf("%w: no content key for encrypted chapter", errInvalidContent)
		}
		chapterHTML, err = protocol.DecryptChapterContent(full.Content, keyHex)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", errStaleContentKey, err)
		}
	}
	return &model.ChapterContent{
		BookID:           bookID,
		ItemID:           itemID,
		Title:            full.Title,
		HTML:             chapterHTML,
		Paragraphs:       chapterParagraphs(chapterHTML),
		CryptStatus:      full.CryptStatus,
		CompressStatus:   full.CompressStatus,
		FreeParaCount:    full.FreeParaNums,
		ParaCount:        full.ParagraphsNum,
		KeyVersion:       full.KeyVersion,
		AuthorSpeak:      full.AuthorSpeak,
		PrevItemID:       full.PrevItemID,
		NextItemID:       full.NextItemID,
		Order:            full.Order,
		RealChapterOrder: full.RealChapterOrder,
		ProgressRate:     full.ProgressRate,
	}, nil
}

// contentKeyCall 是一次在飞的 registerkey（单飞）：同身份并发
// 调用（当前章 + 预取 ±1）只发一次 POST，其余等结果后复查缓存；
// force 调用等在飞的普通注册结束后自己再 force 一次，不被吞掉。
type contentKeyCall struct {
	done     chan struct{}
	deviceID string
}

// registerContentKey 返回当前设备身份的正文内容键（大写 hex），
// 身份快照在内部取。章节链请用 registerContentKeyFor 共用快照。
func (c *Client) registerContentKey(ctx context.Context, force bool) (string, error) {
	p, err := c.ensureSearchGuest(ctx)
	if err != nil {
		return "", err
	}
	return c.registerContentKeyFor(ctx, p, force)
}

// registerContentKeyFor 在身份快照 p 上取内容键：已注册用缓存；
// force 丢弃缓存重新注册。并发单飞（见 contentKeyCall）。
// 500003 免加密降级时返回空键（正文走明文直通），并缓存该状态
// 避免逐章重复注册。注册种子（设备 id、用户 id=0）用客户端内置
// 固定键加密提交，服务端把内容键绑定到该身份并回传包裹的键材料。
func (c *Client) registerContentKeyFor(ctx context.Context, p *DeviceProfile, force bool) (string, error) {
	for {
		c.contentKeyMu.Lock()
		if c.contentKeys == nil {
			c.contentKeys = map[string]string{}
		}
		if !force {
			if k, ok := c.contentKeys[p.DeviceID]; ok {
				c.contentKeyMu.Unlock()
				return k, nil
			}
		}
		if call := c.contentKeyCall; call != nil {
			done := call.done
			c.contentKeyMu.Unlock()
			select {
			case <-done:
				// 在飞注册结束：普通调用复查缓存，force 调用
				// 继续循环自己注册（不复用刚注册的结果冒充 force）。
				continue
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
		call := &contentKeyCall{done: make(chan struct{}), deviceID: p.DeviceID}
		c.contentKeyCall = call
		c.contentKeyMu.Unlock()

		keyHex, err := c.doRegisterContentKey(ctx, p, force)

		c.contentKeyMu.Lock()
		if err == nil {
			if c.contentKeys == nil {
				c.contentKeys = map[string]string{}
			}
			c.contentKeys[p.DeviceID] = keyHex
		}
		if c.contentKeyCall == call {
			c.contentKeyCall = nil
		}
		close(call.done)
		c.contentKeyMu.Unlock()
		return keyHex, err
	}
}

// doRegisterContentKey 发一次 registerkey POST 并解包内容键。
func (c *Client) doRegisterContentKey(ctx context.Context, p *DeviceProfile, force bool) (string, error) {
	start := c.clock()
	deviceID, err := strconv.ParseInt(p.DeviceID, 10, 64)
	if err != nil {
		return "", fmt.Errorf("guest device id %q is not numeric: %w", p.DeviceID, err)
	}
	content, err := protocol.BuildRegisterKeyContent(deviceID)
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(map[string]any{"content": content, "keyver": 1})
	if err != nil {
		return "", err
	}
	ticket := c.clock().UnixMilli()
	rawQuery, headers := sign.SignPOST(protocol.PathRegisterKey, protocol.DeviceQueryPairs(c.identity(p)), ticket, p.DeviceID, protocol.VersionName, body, nil)
	raw, _, err := c.doRaw(ctx, "POST", c.apiOrigin+protocol.PathRegisterKey+"?"+rawQuery, anonymousHeaders(c, p, ticket, headers), body)
	if err != nil {
		// 传输层已把业务码分类成 CodeError：500003 是免加密降级，
		// 不是失败——返回空键走明文直通。
		var ce *CodeError
		if errors.As(err, &ce) && ce.Code == 500003 {
			c.novelLogf("register_key force=%v result=degrade_no_crypt cost_ms=%d", force, c.clock().Sub(start).Milliseconds())
			return "", nil
		}
		c.novelLogf("register_key force=%v err=%v cost_ms=%d", force, err, c.clock().Sub(start).Milliseconds())
		return "", err
	}
	keyB64, err := protocol.ParseRegisterKey(raw)
	if errors.Is(err, protocol.ErrDegradeNoCrypt) {
		c.novelLogf("register_key force=%v result=degrade_no_crypt cost_ms=%d", force, c.clock().Sub(start).Milliseconds())
		return "", nil
	}
	if err != nil {
		c.novelLogf("register_key force=%v err=%v cost_ms=%d", force, err, c.clock().Sub(start).Milliseconds())
		return "", err
	}
	keyHex, err := protocol.DeriveContentKey(keyB64)
	if err != nil {
		return "", err
	}
	c.novelLogf("register_key force=%v result=ok cost_ms=%d", force, c.clock().Sub(start).Milliseconds())
	return keyHex, nil
}

var (
	blkPattern = regexp.MustCompile(`(?s)<blk[^>]*>(.*?)</blk>`)
	tagPattern = regexp.MustCompile(`(?s)<[^>]+>`)
)

// chapterParagraphs 从章节 HTML 中按顺序抽出纯文本段落。
// 正文段落是 <blk> 元素；没有 <blk> 时退化为去标签后按行切分。
func chapterParagraphs(chapterHTML string) []string {
	var out []string
	push := func(s string) {
		s = strings.TrimSpace(html.UnescapeString(tagPattern.ReplaceAllString(s, "")))
		if s != "" {
			out = append(out, s)
		}
	}
	if matches := blkPattern.FindAllStringSubmatch(chapterHTML, -1); len(matches) > 0 {
		for _, m := range matches {
			push(m[1])
		}
		return out
	}
	for _, line := range strings.Split(tagPattern.ReplaceAllString(chapterHTML, "\n"), "\n") {
		push(line)
	}
	return out
}
