// Package aes 实现樊登读书接口用的 AES-ECB 加解密。
//
// 整段请求体加密、整段响应体解密，PKCS5 填充，无 IV，base64 传输。
// 移植自 fs-gui/utils/aesEcb.go。
package aes

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"errors"
)

var (
	ErrCipherKey           = errors.New("the secret key is wrong and cannot be decrypted. Please check")
	ErrKeyLengthSixteen    = errors.New("a sixteen or twenty-four or thirty-two length secret key is required")
	ErrKeyLengthEight      = errors.New("a eight-length secret key is required")
	ErrKeyLengthTwentyFour = errors.New("a twenty-four-length secret key is required")
	ErrPaddingSize         = errors.New("padding size error please check the secret key or iv")
	ErrIvAes               = errors.New("a sixteen-length ivaes is required")
	ErrIvDes               = errors.New("a eight-length ivdes key is required")
	ErrRsaBits             = errors.New("bits 1024 or 2048")
)

// aesEcb 手写的 ECB 模式，等价于 crypto/cipher 的 NewECBEncrypter。
type aesEcb struct {
	b         cipher.Block
	blockSize int
}

func newECB(b cipher.Block) *aesEcb {
	return &aesEcb{
		b:         b,
		blockSize: b.BlockSize(),
	}
}

type eachEncrypt aesEcb

func newECBEncrypter(b cipher.Block) cipher.BlockMode {
	return (*eachEncrypt)(newECB(b))
}

func (x *eachEncrypt) BlockSize() int { return x.blockSize }

func (x *eachEncrypt) CryptBlocks(dst, src []byte) {
	if len(src)%x.blockSize != 0 {
		return
	}
	if len(dst) < len(src) {
		return
	}

	for len(src) > 0 {
		x.b.Encrypt(dst, src[:x.blockSize])
		src = src[x.blockSize:]
		dst = dst[x.blockSize:]
	}
}

type ebbDecrypt aesEcb

func newECBDecrypter(b cipher.Block) cipher.BlockMode {
	return (*ebbDecrypt)(newECB(b))
}

func (x *ebbDecrypt) BlockSize() int {
	return x.blockSize
}

func (x *ebbDecrypt) CryptBlocks(dst, src []byte) {
	if len(src)%x.blockSize != 0 {
		return
	}
	if len(dst) < len(src) {
		return
	}

	for len(src) > 0 {
		x.b.Decrypt(dst, src[:x.blockSize])
		src = src[x.blockSize:]
		dst = dst[x.blockSize:]
	}
}

// Encrypt 用 AES-ECB 加密明文。
func Encrypt(plainText, secretKey []byte) (cipherText []byte, err error) {
	if len(secretKey) != 16 && len(secretKey) != 24 && len(secretKey) != 32 {
		return nil, ErrKeyLengthSixteen
	}
	block, err := aes.NewCipher(secretKey)
	if err != nil {
		return nil, err
	}

	paddingText := PKCS5Padding(plainText, block.BlockSize())

	crypted := make([]byte, len(paddingText))
	encrypter := newECBEncrypter(block)
	encrypter.CryptBlocks(crypted, paddingText)

	return crypted, nil
}

// Decrypt 用 AES-ECB 解密密文。
func Decrypt(plainText, secretKey []byte) (cipherText []byte, err error) {
	if len(secretKey) != 16 && len(secretKey) != 24 && len(secretKey) != 32 {
		return nil, ErrKeyLengthSixteen
	}
	block, err := aes.NewCipher(secretKey)
	if err != nil {
		return nil, err
	}

	ecbDecrypter := newECBDecrypter(block)
	decrypted := make([]byte, len(plainText))
	ecbDecrypter.CryptBlocks(decrypted, plainText)

	return PKCS5UnPadding(decrypted, ecbDecrypter.BlockSize())
}

// EncryptBase64 加密后用 base64 编码。
func EncryptBase64(plainText, key []byte) (cipherTextBase64 string, err error) {
	encryBytes, err := Encrypt(plainText, key)
	return base64.StdEncoding.EncodeToString(encryBytes), err
}

// EncryptHex 加密后用十六进制编码。
func EncryptHex(plainText, key []byte) (cipherTextHex string, err error) {
	encryBytes, err := Encrypt(plainText, key)
	return hex.EncodeToString(encryBytes), err
}

// DecryptByBase64 解密 base64 编码的密文。
func DecryptByBase64(cipherTextBase64 string, key []byte) (plainText []byte, err error) {
	plainTextBytes, err := base64.StdEncoding.DecodeString(cipherTextBase64)
	if err != nil {
		return []byte{}, err
	}
	return Decrypt(plainTextBytes, key)
}

// DecryptByHex 解密十六进制编码的密文。
func DecryptByHex(cipherTextHex string, key []byte) (plainText []byte, err error) {
	plainTextBytes, err := hex.DecodeString(cipherTextHex)
	if err != nil {
		return []byte{}, err
	}
	return Decrypt(plainTextBytes, key)
}

// PKCS5Padding 按块大小补齐明文。
func PKCS5Padding(plainText []byte, blockSize int) []byte {
	padding := blockSize - (len(plainText) % blockSize)
	padText := bytes.Repeat([]byte{byte(padding)}, padding)
	newText := append(plainText, padText...)
	return newText
}

// PKCS5UnPadding 去掉明文末尾的填充。
func PKCS5UnPadding(plainText []byte, blockSize int) ([]byte, error) {
	length := len(plainText)
	if length == 0 {
		return nil, ErrPaddingSize
	}
	number := int(plainText[length-1])
	// 填充字节的值在 1 到块大小之间，而且不能比明文还长。
	if number == 0 || number > length || number > blockSize {
		return nil, ErrPaddingSize
	}
	return plainText[:length-number], nil
}
