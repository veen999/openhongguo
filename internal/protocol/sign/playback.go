package sign

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"math/bits"
	"net/url"
	"strconv"
	"strings"
)

// The playback model endpoint (/novel/player/video_model/v1/) began rejecting
// the four-byte timestamp stubs this package otherwise sends for x-argus and
// x-ladon: from 2026-11-10 it answers a new anonymous device with HTTP 200 and
// an empty body unless those two headers carry real signatures. Search,
// video_detail and every other read still accept the stubs, so only the
// playback path is signed here; SignPOST / SignGET are left unchanged.
//
// X-Argus is the public "Argus 551" envelope: a protobuf bean is padded and
// run through the Simon 64/128 block cipher, wrapped in a masked and reversed
// frame, then encrypted with standard AES-128-CBC. X-Ladon is a 34-round ARX
// cipher over "<ts>-<licenseID>-<aid>" keyed by md5(nonce || aid). Each request
// draws fresh random nonces, and both headers bind the exact query and body
// that are sent.
//
// This is an independent, clean-room implementation written from the public
// wire protocol and checked only against the fixed golden vectors in
// playback_test.go. No third-party signing code was copied, and no external
// signing service or device identity is introduced. It reuses this package's
// own SM3 (sm3Sum), protobuf varint (protoKey/varint) and MD5 (md5Raw)
// primitives; AES-128-CBC comes from the Go standard library because the Argus
// envelope uses textbook AES, not the modified block cipher in aes.go.

// playbackLicenseID is the video_model license id the official player presents.
const playbackLicenseID = "1611921764"

// Public Argus 551 constants for this app family. The sign key seeds Simon's
// key schedule; the AES key and IV encrypt the final frame.
var (
	argusSignKey = mustHex("fc78e0a9657a0c748ce51559903ccf03510e51d3cff232d71343e88a321c5304")
	argusAESKey  = mustHex("d31e3718288a1027baab59f146a09a9c")
	argusAESIV   = mustHex("ea180a0336ed352fcd24e4d50018ae54")
	argusMask    = []byte{0xf2, 0xf7, 0xfc, 0xff, 0xf2, 0xf7, 0xfc, 0xff}
	argusTail    = []byte{0xea, 0xfb, 0x2c, 0xfe, 0x85, 0x68, 0x51, 0x91, 0x54}
)

// SignPlaybackPOST signs the video_model request: real x-argus /
// x-ladon (551 envelope) plus the current-generation x-medusa.
//
// Medusa history on this endpoint: before 2026-11-10 the account-style
// (legacy-envelope) medusa made the service answer empty, so it was
// dropped; since 2026-11-23 the rule flipped (upstream PR #25) — a
// playback request without x-medusa gets an empty 200 body. The
// medusa that must ride along is the current v5 envelope
// (assembleMedusaV5, v04.10.03 constants, field21=369, shaped device
// block): the legacy envelope this package's signRequest still builds
// (field21=312, envelope version 3) is silently discarded by the
// service on this endpoint, while the v5 envelope is parsed into the
// business layer (sandbox probe 2026-11-25: legacy envelope → 0
// bytes, v5 envelope → structured response; a fork measuring on a
// residential network the same day got the full 5-tier model with
// this shape). Because the v5 medusa digest is pinned to branch 12,
// the ticket hunt below advances ts/_rticket until the digest lands
// there — signRequest's own hunt targets the legacy branch and its
// helios/gorgon are the older generation, so this signer assembles
// the query and headers itself, with the v04.10.03-generation
// x-gorgon (08/00 flags) and the emulator-layout medusa whose f13
// tail is the PLAYER variant (see hashF13Player).
func SignPlaybackPOST(path string, pairs [][2]string, nowMillis int64, id V5Identity, body []byte, entropy *Entropy) (string, map[string]string) {
	ent := Entropy{}
	if entropy != nil {
		ent = *entropy
	} else {
		ent = drawEntropy(nowMillis)
	}
	bodyMD5 := [16]byte{}
	if len(body) > 0 {
		bodyMD5 = md5Raw(body)
	}
	var query string
	var ticket int64
	var khronos uint32
	for offset := int64(0); offset < 1024; offset++ {
		ticket = nowMillis + offset
		khronos = uint32(ticket / 1000)
		withTicket := append(append([][2]string{}, pairs...),
			[2]string{"ts", strconv.FormatUint(uint64(khronos), 10)},
			[2]string{"_rticket", strconv.FormatInt(ticket, 10)},
		)
		q := encodeQuery(withTicket)
		if v5BranchOK(q, body, khronos) {
			query = q
			break
		}
	}
	if query == "" {
		// No branch-12 ticket in range (probability ~0); still emit a
		// well-formed request on the first ticket rather than none.
		ticket = nowMillis
		khronos = uint32(ticket / 1000)
		query = encodeQuery(append(append([][2]string{}, pairs...),
			[2]string{"ts", strconv.FormatUint(uint64(khronos), 10)},
			[2]string{"_rticket", strconv.FormatInt(ticket, 10)},
		))
	}
	aid := playbackAID(query)
	headers := map[string]string{
		"Accept":                    "application/json; charset=utf-8,application/x-protobuf",
		"x-xs-from-web":             "0",
		"x-ss-req-ticket":           strconv.FormatInt(ticket, 10),
		"x-tt-request-tag":          "t=0;n=0",
		"sdk-version":               "2",
		"passport-sdk-version":      "50561",
		"x-vc-bdturing-sdk-version": "3.7.2.cn",
		"x-khronos":                 strconv.FormatUint(uint64(khronos), 10),
		"x-argus":                   argusHeader(query, bodyMD5, khronos, randUint32(), aid, queryValue(query, "device_id"), queryValue(query, "iid")),
		"x-ladon":                   ladonHeader(khronos, randUint32(), aid),
		"x-gorgon":                  xGorgonVariant(query, body, len(body) > 0, khronos, ent.GorgonRandom, 0x040a0300, 0x08, 0x00),
		"x-helios":                  assembleHeliosV5(khronos, ent.HeliosRandom),
		"x-medusa":                  assembleMedusaV5Player(query, body, khronos, id, ent),
		"x-tt-dt":                   "",
		// 线上实际值小写 utf-8（当前发放世代 PLAYER 的请求体
		// media type 覆盖签名头的大写写法，2026-12-15 对照）。
		"Content-Type": "application/json; charset=utf-8",
	}
	if len(body) > 0 {
		sum := md5Raw(body)
		headers["x-ss-stub"] = strings.ToUpper(hex.EncodeToString(sum[:]))
	}
	return query, headers
}

// argusHeader builds the x-argus value. query is the exact signed query sent on
// the wire (ts and _rticket already appended); bodyMD5 is the raw MD5 of the
// body (all zero for an empty body); ts is the x-khronos second; nonce is a
// fresh random field.
func argusHeader(query string, bodyMD5 [16]byte, ts, nonce uint32, aid, deviceID, installID string) string {
	bodyHash := sm3Sum(bodyMD5[:])
	queryBytes := []byte(query)
	if query == "" {
		queryBytes = make([]byte, 16)
	}
	queryHash := sm3Sum(queryBytes)

	counters := concat(
		pbVarint(1, 1), pbVarint(2, 1), pbVarint(3, 1), pbVarint(7, 0xc792eccc),
	)
	device := concat(
		pbString(1, "NX551J"), pbVarint(2, 8196), pbVarint(4, 0x80e0d800),
	)
	bean := concat(
		pbVarint(1, 1077940818),
		pbVarint(2, 2),
		pbVarint(3, uint64(nonce)),
		pbString(4, aid),
		pbString(5, deviceID),
		pbString(6, playbackLicenseID),
		pbString(7, queryValue(query, "version_name")),
		pbString(8, "v04.04.05-ov-android"),
		pbVarint(9, 134744640),
		pbBytes(10, make([]byte, 8)),
		pbVarint(11, 0),
		pbVarint(12, uint64(ts<<1)),
		pbBytes(13, bodyHash[:6]),
		pbBytes(14, queryHash[:6]),
		pbBytes(15, counters),
		pbString(16, installID),
		pbString(20, "none"),
		pbVarint(21, 738),
		pbBytes(23, device),
		pbVarint(25, 2),
	)

	plain := pkcs7(bean)
	simonEncrypt(plain)

	frame := concat(argusMask, plain, argusTail)
	for i := len(argusMask); i < len(frame); i++ {
		frame[i] ^= argusMask[i%len(argusMask)]
	}
	for i, j := 0, len(frame)-1; i < j; i, j = i+1, j-1 {
		frame[i], frame[j] = frame[j], frame[i]
	}
	frame = pkcs7(append(frame, 0x61, 0x6f)) // "ao" marker, then PKCS#7

	block, err := aes.NewCipher(argusAESKey)
	if err != nil {
		return ""
	}
	cipher.NewCBCEncrypter(block, argusAESIV).CryptBlocks(frame, frame)
	return base64.StdEncoding.EncodeToString(append([]byte{0xf2, 0x81}, frame...))
}

// ladonHeader builds the x-ladon value for timestamp ts and app id aid, keyed
// by md5(nonce || aid) and prefixed with the little-endian nonce.
func ladonHeader(ts, nonce uint32, aid string) string {
	seed := le32(nonce)
	digest := md5.Sum(append(append([]byte{}, seed...), aid...))
	hexKey := []byte(hex.EncodeToString(digest[:]))

	var keys [34]uint64
	k := binary.LittleEndian.Uint64(hexKey)
	pending := [3]uint64{
		binary.LittleEndian.Uint64(hexKey[8:]),
		binary.LittleEndian.Uint64(hexKey[16:]),
		binary.LittleEndian.Uint64(hexKey[24:]),
	}
	for i := range keys {
		keys[i] = k
		x := (bits.RotateLeft64(pending[0], -8) + k) ^ uint64(i)
		pending = [3]uint64{pending[1], pending[2], x}
		k = x ^ bits.RotateLeft64(k, 3)
	}

	plain := pkcs7([]byte(strconv.FormatUint(uint64(ts), 10) + "-" + playbackLicenseID + "-" + aid))
	for at := 0; at < len(plain); at += 16 {
		a := binary.LittleEndian.Uint64(plain[at:])
		b := binary.LittleEndian.Uint64(plain[at+8:])
		for _, rk := range keys {
			b = rk ^ (a + bits.RotateLeft64(b, -8))
			a = b ^ bits.RotateLeft64(a, 3)
		}
		binary.LittleEndian.PutUint64(plain[at:], a)
		binary.LittleEndian.PutUint64(plain[at+8:], b)
	}
	return base64.StdEncoding.EncodeToString(append(seed, plain...))
}

// simonEncrypt encrypts each 16-byte block of plain in place with Simon 64/128.
func simonEncrypt(plain []byte) {
	keys := simonKeySchedule()
	for at := 0; at < len(plain); at += 16 {
		a := binary.LittleEndian.Uint64(plain[at:])
		b := binary.LittleEndian.Uint64(plain[at+8:])
		for _, rk := range keys {
			a, b = b, a^(bits.RotateLeft64(b, 1)&bits.RotateLeft64(b, 8))^bits.RotateLeft64(b, 2)^rk
		}
		binary.LittleEndian.PutUint64(plain[at:], a)
		binary.LittleEndian.PutUint64(plain[at+8:], b)
	}
}

// simonKeySchedule expands the 256-bit sign key into 72 Simon 64/128 round keys.
func simonKeySchedule() [72]uint64 {
	var k [72]uint64
	for i := 0; i < 4; i++ {
		k[i] = binary.LittleEndian.Uint64(argusSignKey[i*8:])
	}
	const z uint64 = 0x3dc94c3a046d678b
	for i := 4; i < len(k); i++ {
		x := bits.RotateLeft64(k[i-1], -3) ^ k[i-3]
		x ^= bits.RotateLeft64(x, -1)
		k[i] = ^k[i-4] ^ x ^ ((z >> uint((i-4)%62)) & 1) ^ 3
	}
	return k
}

// pkcs7 pads to the next 16-byte multiple, adding a whole block when already
// aligned, as the Argus and Ladon envelopes require.
func pkcs7(data []byte) []byte {
	pad := 16 - len(data)%16
	out := append([]byte{}, data...)
	for i := 0; i < pad; i++ {
		out = append(out, byte(pad))
	}
	return out
}

// pbVarint encodes one wire-type-0 protobuf field. Unlike protoSInt it does not
// zig-zag; the Argus bean uses plain varints.
func pbVarint(tag uint32, value uint64) []byte {
	return append(protoKey(tag, 0), varint(value)...)
}

// pbBytes encodes one length-delimited field and always emits it, even when the
// body is empty (protoBytes drops empty bodies, which the Argus bean must not).
func pbBytes(tag uint32, body []byte) []byte {
	out := append(protoKey(tag, 2), varint(uint64(len(body)))...)
	return append(out, body...)
}

func pbString(tag uint32, s string) []byte {
	return pbBytes(tag, []byte(s))
}

func concat(parts ...[]byte) []byte {
	var out []byte
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func queryValue(query, name string) string {
	values, err := url.ParseQuery(query)
	if err != nil {
		return ""
	}
	return values.Get(name)
}

// playbackAID reads the app id from the signed query, defaulting to the player's
// own id when absent.
func playbackAID(query string) string {
	if aid := queryValue(query, "aid"); aid != "" {
		return aid
	}
	return "1967"
}

func randUint32() uint32 {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return binary.LittleEndian.Uint32(b[:])
}
