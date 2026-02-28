package cache

import (
	"community-marketplace/internal/config"
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

var (
	RDB *redis.Client
	ctx = context.Background()
)

// InitRedis 初始化Redis连接
func InitRedis() error {
	RDB = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", config.AppConfig.Redis.Host, config.AppConfig.Redis.Port),
		Password: config.AppConfig.Redis.Password,
		DB:       config.AppConfig.Redis.DB,
	})

	// 测试连接
	_, err := RDB.Ping(ctx).Result()
	if err != nil {
		return fmt.Errorf("redis连接失败: %v", err)
	}

	fmt.Println("Redis连接成功")
	return nil
}

// Set 设置缓存
func Set(key string, value interface{}, expiration time.Duration) error {
	return RDB.Set(ctx, key, value, expiration).Err()
}

// Get 获取缓存
func Get(key string) (string, error) {
	return RDB.Get(ctx, key).Result()
}

// Del 删除缓存
func Del(keys ...string) error {
	return RDB.Del(ctx, keys...).Err()
}

// Exists 检查key是否存在
func Exists(keys ...string) (int64, error) {
	return RDB.Exists(ctx, keys...).Result()
}

// Expire 设置过期时间
func Expire(key string, expiration time.Duration) error {
	return RDB.Expire(ctx, key, expiration).Err()
}

// Incr 自增
func Incr(key string) (int64, error) {
	return RDB.Incr(ctx, key).Result()
}

// SetNX 设置key，仅当key不存在时
func SetNX(key string, value interface{}, expiration time.Duration) (bool, error) {
	return RDB.SetNX(ctx, key, value, expiration).Result()
}

// TTL 获取key的剩余过期时间
func TTL(key string) (time.Duration, error) {
	return RDB.TTL(ctx, key).Result()
}

// Keys 获取匹配的所有key
func Keys(pattern string) ([]string, error) {
	return RDB.Keys(ctx, pattern).Result()
}

// Close 关闭Redis连接
func Close() error {
	if RDB != nil {
		return RDB.Close()
	}
	return nil
}
