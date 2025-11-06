package crypter

import (
	"crypto/sha256"
	"crypto/sha512"
	"fmt"
	"io"
)

// 生成SHA-256哈希值
func SHA256Hash(input string) string {
	hash := sha256.New()
	hash.Write([]byte(input))
	return fmt.Sprintf("%x", hash.Sum(nil))
}

// 生成SHA-512哈希值
func SHA512Hash(input string) string {
	hash := sha512.New()
	hash.Write([]byte(input))
	return fmt.Sprintf("%x", hash.Sum(nil))
}

// Byte生成SHA-256哈希值
func ByteSHA256Hash(input []byte) string {
	hash := sha256.New()
	hash.Write(input)
	return fmt.Sprintf("%x", hash.Sum(nil))
}

// Byte生成SHA-512哈希值
func ByteSHA512Hash(input []byte) string {
	hash := sha512.New()
	hash.Write(input)
	return fmt.Sprintf("%x", hash.Sum(nil))
}

// Reader生成SHA-256哈希值
func ReaderSHA256Hash(input io.Reader) string {
	// 创建 SHA256 哈希对象
	hash := sha256.New()

	// 使用缓冲区按块读取数据并计算哈希
	buf := make([]byte, 32*1024) // 使用 32KB 的缓冲区
	_, _ = io.CopyBuffer(hash, input, buf)

	// 返回计算的 SHA256 哈希值
	return fmt.Sprintf("%x", hash.Sum(nil))
}

// Reader生成SHA-512哈希值
func ReaderSHA512Hash(input io.Reader) string {
	// 创建 SHA512 哈希对象
	hash := sha512.New()

	// 使用缓冲区按块读取数据并计算哈希
	buf := make([]byte, 32*1024) // 使用 32KB 的缓冲区
	_, _ = io.CopyBuffer(hash, input, buf)

	// 返回计算的 SHA512 哈希值
	return fmt.Sprintf("%x", hash.Sum(nil))
}
