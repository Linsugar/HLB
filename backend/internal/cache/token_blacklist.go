package cache

import (
	"fmt"
	"time"
)

const (
	TokenBlacklistPrefix = "token:blacklist:"
)

// AddTokenToBlacklist 将token加入黑名单
func AddTokenToBlacklist(token string, expiration time.Duration) error {
	key := TokenBlacklistPrefix + token
	return Set(key, "1", expiration)
}

// IsTokenBlacklisted 检查token是否在黑名单中
func IsTokenBlacklisted(token string) bool {
	key := TokenBlacklistPrefix + token
	exists, err := Exists(key)
	if err != nil {
		return false
	}
	return exists > 0
}

// RemoveTokenFromBlacklist 从黑名单移除token（一般不需要，会自动过期）
func RemoveTokenFromBlacklist(token string) error {
	key := TokenBlacklistPrefix + token
	return Del(key)
}

// GetBlacklistTTL 获取黑名单token的剩余时间
func GetBlacklistTTL(token string) (time.Duration, error) {
	key := TokenBlacklistPrefix + token
	return TTL(key)
}

// CleanExpiredBlacklist 清理过期的黑名单（Redis会自动清理，这个函数备用）
func CleanExpiredBlacklist() error {
	keys, err := Keys(TokenBlacklistPrefix + "*")
	if err != nil {
		return err
	}
	
	for _, key := range keys {
		ttl, err := TTL(key)
		if err != nil {
			continue
		}
		// 如果已过期或即将过期（小于1分钟），删除
		if ttl < time.Minute {
			Del(key)
		}
	}
	
	fmt.Printf("清理了 %d 个过期的黑名单token\n", len(keys))
	return nil
}
