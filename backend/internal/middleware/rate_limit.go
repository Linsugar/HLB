package middleware

import (
	"community-marketplace/internal/cache"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	MaxRequests int           // 最大请求数
	Window      time.Duration // 时间窗口
}

// DefaultRateLimit 默认限流：每分钟60次请求
func DefaultRateLimit() gin.HandlerFunc {
	return RateLimit(RateLimitConfig{
		MaxRequests: 60,
		Window:      time.Minute,
	})
}

// StrictRateLimit 严格限流：每分钟10次请求（用于敏感操作）
func StrictRateLimit() gin.HandlerFunc {
	return RateLimit(RateLimitConfig{
		MaxRequests: 10,
		Window:      time.Minute,
	})
}

// RateLimit 通用限流中间件
func RateLimit(config RateLimitConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取用户标识（优先使用user_id，否则使用IP）
		var identifier string
		if userID, exists := c.Get("user_id"); exists {
			identifier = fmt.Sprintf("user:%v", userID)
		} else {
			identifier = fmt.Sprintf("ip:%s", c.ClientIP())
		}

		// 构造限流key
		key := fmt.Sprintf("ratelimit:%s:%s", identifier, c.Request.URL.Path)

		// 获取当前请求次数
		count, err := cache.Incr(key)
		if err != nil {
			// Redis错误不影响业务，放行
			c.Next()
			return
		}

		// 第一次请求，设置过期时间
		if count == 1 {
			cache.Expire(key, config.Window)
		}

		// 检查是否超过限制
		if count > int64(config.MaxRequests) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "请求过于频繁，请稍后再试",
				"retry_after": config.Window.Seconds(),
			})
			c.Abort()
			return
		}

		// 设置响应头
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", config.MaxRequests))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", config.MaxRequests-int(count)))

		c.Next()
	}
}

// IPRateLimit IP限流（用于未登录接口）
func IPRateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("ratelimit:ip:%s:%s", ip, c.Request.URL.Path)

		count, err := cache.Incr(key)
		if err != nil {
			c.Next()
			return
		}

		if count == 1 {
			cache.Expire(key, window)
		}

		if count > int64(maxRequests) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "请求过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
