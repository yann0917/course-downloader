package aes

import (
	"bytes"
	"testing"
)

// TestRoundTrip 加密再解密要能拿回原文。
func TestRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef") // 32 位
	for _, plain := range []string{"", "a", "hello", "中文内容也要能加密", string(bytes.Repeat([]byte("x"), 1000))} {
		cipher, err := EncryptBase64([]byte(plain), key)
		if err != nil {
			t.Fatalf("加密失败: %v", err)
		}
		got, err := DecryptByBase64(cipher, key)
		if err != nil {
			t.Fatalf("解密失败: %v", err)
		}
		if string(got) != plain {
			t.Errorf("解密出来是 %q，不是 %q", got, plain)
		}
	}
}

// TestWrongKey 用错密钥要报错，不是悄悄解出乱码。
func TestWrongKey(t *testing.T) {
	cipher, err := EncryptBase64([]byte("hello"), []byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	if _, err := DecryptByBase64(cipher, []byte("fedcba9876543210fedcba9876543210")); err == nil {
		t.Error("用错密钥解密应该报错")
	}
}

// TestKeyLength 密钥长度不对要报错。
func TestKeyLength(t *testing.T) {
	if _, err := EncryptBase64([]byte("hello"), []byte("short")); err == nil {
		t.Error("密钥太短应该报错")
	}
}

// TestPadding 填充和去填充要能对上。
func TestPadding(t *testing.T) {
	for _, n := range []int{0, 1, 15, 16, 17, 31, 32} {
		text := bytes.Repeat([]byte("a"), n)
		padded := PKCS5Padding(text, 16)
		if len(padded)%16 != 0 {
			t.Errorf("%d 字节填充后长度 %d 不是 16 的倍数", n, len(padded))
		}
		out, err := PKCS5UnPadding(padded, 16)
		if err != nil {
			t.Fatalf("去填充失败: %v", err)
		}
		if !bytes.Equal(out, text) {
			t.Errorf("去填充后是 %q，不是 %q", out, text)
		}
	}
}
