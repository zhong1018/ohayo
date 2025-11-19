package tencent_email

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	rd "github.com/go-redis/redis/v8"
)

const (
	// VerifyCodeExpire 验证码过期时间 30分钟
	VerifyCodeExpire = 30 * time.Minute

	// VerifyCodeLength 验证码长度
	VerifyCodeLength = 4

	// emailVerifyKeyPrefix Redis key前缀
	emailVerifyKeyPrefix = "email:verify"
)

// VerifyCodeManager 验证码管理器
type VerifyCodeManager struct {
	redisClient *rd.Client
	keyPrefix   string
}

// NewVerifyCodeManager 创建验证码管理器
func NewVerifyCodeManager(redisClient *rd.Client, keyPrefix string) *VerifyCodeManager {
	// 确保前缀不以:结尾，避免双重冒号
	keyPrefix = strings.TrimSuffix(keyPrefix, ":")
	return &VerifyCodeManager{
		redisClient: redisClient,
		keyPrefix:   keyPrefix,
	}
}

// GenerateVerifyCode 生成4位随机验证码
func GenerateVerifyCode() string {
	code := ""
	for i := 0; i < VerifyCodeLength; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(10))
		code += fmt.Sprintf("%d", n)
	}
	return code
}

// StoreVerifyCode 存储验证码到Redis
// email: 邮箱地址
// code: 验证码
// codeType: 验证码类型 (login/bind)
func (vcm *VerifyCodeManager) StoreVerifyCode(ctx context.Context, email, code, codeType string) error {
	emailKey := fmt.Sprintf("%s:%s:%s:%s", vcm.keyPrefix, emailVerifyKeyPrefix, codeType, email)
	if err := vcm.redisClient.Set(ctx, emailKey, code, VerifyCodeExpire).Err(); err != nil {
		return fmt.Errorf("存储验证码失败: %w", err)
	}
	return nil
}

// VerifyCode 验证验证码
// email: 邮箱地址
// code: 用户输入的验证码
// codeType: 验证码类型 (login/bind)
func (vcm *VerifyCodeManager) VerifyCode(ctx context.Context, email, code, codeType string) error {
	// 获取存储的验证码
	emailKey := fmt.Sprintf("%s:%s:%s:%s", vcm.keyPrefix, emailVerifyKeyPrefix, codeType, email)
	storedCode, err := vcm.redisClient.Get(ctx, emailKey).Result()
	if err == redis.Nil {
		return fmt.Errorf("验证码已过期或不存在")
	}
	if err != nil {
		return fmt.Errorf("获取验证码失败: %w", err)
	}

	// 验证码匹配
	if storedCode != code {
		return fmt.Errorf("验证码错误")
	}

	// 验证成功，清理数据
	_ = vcm.redisClient.Del(ctx, emailKey).Err()

	return nil
}

// DeleteVerifyCode 删除验证码（确认后清理）
func (vcm *VerifyCodeManager) DeleteVerifyCode(ctx context.Context, email, codeType string) error {
	emailKey := fmt.Sprintf("%s:%s:%s:%s", vcm.keyPrefix, emailVerifyKeyPrefix, codeType, email)
	return vcm.redisClient.Del(ctx, emailKey).Err()
}
