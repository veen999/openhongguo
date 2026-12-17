package protocol

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha512"
	"testing"
)

// ttDecryptForTest independently reverses the tt-data envelope the
// way the receiving side must: key/IV derive from the random prefix
// carried in the envelope itself.
func ttDecryptForTest(t *testing.T, envelope []byte) []byte {
	t.Helper()
	if len(envelope) < 6+32+aes.BlockSize {
		t.Fatalf("envelope too short: %d", len(envelope))
	}
	if !bytes.Equal(envelope[:6], []byte{0x74, 0x63, 0x05, 0x10, 0x00, 0x00}) {
		t.Fatalf("envelope magic = %x", envelope[:6])
	}
	prefix := envelope[6:38]
	prefixHash := sha512.Sum512(prefix)
	keyIV := sha512.Sum512(append(prefixHash[:], ttEncryptConstant...))
	block, err := aes.NewCipher(keyIV[:16])
	if err != nil {
		t.Fatal(err)
	}
	encrypted := envelope[38:]
	if len(encrypted)%aes.BlockSize != 0 {
		t.Fatalf("ciphertext not block aligned: %d", len(encrypted))
	}
	plain := make([]byte, len(encrypted))
	cipher.NewCBCDecrypter(block, keyIV[16:32]).CryptBlocks(plain, encrypted)
	padding := int(plain[len(plain)-1])
	if padding < 1 || padding > aes.BlockSize {
		t.Fatalf("bad padding %d", padding)
	}
	plain = plain[:len(plain)-padding]
	if len(plain) < sha512.Size {
		t.Fatalf("plaintext too short: %d", len(plain))
	}
	digest, payload := plain[:sha512.Size], plain[sha512.Size:]
	want := sha512.Sum512(payload)
	if !bytes.Equal(digest, want[:]) {
		t.Fatal("envelope digest does not match payload")
	}
	return payload
}

func TestTTEncryptRandomPrefixRoundTrip(t *testing.T) {
	input := []byte(`{"magic_tag":"ss_app_log","header":{}}`)
	one := TTEncrypt(input)
	two := TTEncrypt(input)
	if bytes.Equal(one[6:38], two[6:38]) {
		t.Fatal("ttEncrypt prefix is not random per envelope")
	}
	if bytes.Equal(one, two) {
		t.Fatal("identical plaintext produced identical envelope")
	}
	for _, envelope := range [][]byte{one, two} {
		if got := ttDecryptForTest(t, envelope); !bytes.Equal(got, input) {
			t.Fatalf("round trip = %q, want %q", got, input)
		}
	}
}
