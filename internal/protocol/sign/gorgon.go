package sign

import "encoding/hex"

func rc4Gorgon(data, key []byte) []byte {
	var s [256]byte
	for i := range s {
		s[i] = byte(i)
	}
	j := 0
	for i := 0; i < 256; i++ {
		j = (j + int(s[i]) + int(key[i%len(key)])) & 255
		s[i] = s[j]
	}
	out := make([]byte, 0, len(data))
	i, j := 0, 0
	for _, value := range data {
		i++
		x := s[i&255]
		j += int(x)
		y := s[j&255]
		s[i&255] = y
		out = append(out, value^s[(int(y)+int(y))&255])
	}
	return out
}

func xGorgon(query string, body []byte, hasBody bool, khronos, random uint32) string {
	return xGorgonVariant(query, body, hasBody, khronos, random, SDKVersionWord, 0x40, 0x01)
}

// xGorgonVariant 是 gorgon 的参数化形态：sdkVersion 进输入的
// 版本字，flag0/flag1 进密钥与前缀。播放 PLAYER 通道用
// v04.10.03 世代（0x040a0300 + 08/00 标志），与该通道的
// medusa 世代成对；目录签名维持 v04.06.04 + 40/01。
func xGorgonVariant(query string, body []byte, hasBody bool, khronos, random, sdkVersion uint32, flag0, flag1 byte) string {
	queryMD5 := md5Raw([]byte(query))
	bodyMD5 := [16]byte{}
	if hasBody {
		bodyMD5 = md5Raw(body)
	}
	input := make([]byte, 0, 20)
	input = append(input, queryMD5[:4]...)
	input = append(input, bodyMD5[:4]...)
	input = append(input, 0, 0, 0, 0)
	input = append(input, le32(sdkVersion)...)
	input = append(input, be32(khronos)...)
	key := []byte{0x4a, flag0, 0x16, byte((random >> 8) & 255), 0x47, 0x6c, flag1, byte(random & 255)}
	out := rc4Gorgon(input, key)
	n := len(out)
	for i := 0; i < n; i++ {
		value := out[i]
		swapped := (value >> 4) | (value << 4)
		next := out[0]
		if i+1 < n {
			next = out[i+1]
		}
		out[i] = byte(^(reverseBits(next^swapped) ^ 20))
	}
	result := []byte{0x84, 0x04, byte(random & 255), byte((random >> 8) & 255), flag0, flag1}
	result = append(result, out...)
	return hex.EncodeToString(result)
}
