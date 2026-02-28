package router

import (
	"community-marketplace/internal/handlers"
	"community-marketplace/internal/middleware"
	"time"

	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter() *gin.Engine {
	r := gin.Default()

	// CORS中间件
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	{
		// 认证相关（无需登录）
		auth := api.Group("/auth")
		{
			auth.POST("/login", middleware.IPRateLimit(10, time.Minute), handlers.WechatLogin)
		}

		// 上传配置（无需登录）
		api.GET("/upload/config", handlers.GetUploadConfig)

		// 需要登录的路由
		authorized := api.Group("")
		authorized.Use(middleware.AuthMiddleware())
		authorized.Use(middleware.DefaultRateLimit()) // 添加默认限流
		{
			// 用户信息
			authorized.GET("/user/info", handlers.GetUserInfo)
			authorized.PUT("/user/profile", handlers.UpdateUserProfile)
			authorized.POST("/auth/logout", handlers.Logout) // 登出接口

			// 文件上传
			authorized.POST("/upload/image", handlers.UploadImage)
			authorized.POST("/upload/video", handlers.UploadVideo)
			authorized.POST("/upload/images", handlers.UploadMultipleImages)

			// 认证相关
			authorized.POST("/verification/apply", handlers.ApplyVerification)
			authorized.GET("/verification/status", handlers.GetMyVerificationStatus)

			// 需要已认证用户
			verified := authorized.Group("")
			verified.Use(middleware.RequireVerified())
			{
				// 邻居认证
				verified.GET("/verification/pending", handlers.GetPendingVerifications)
				verified.POST("/verification/confirm", handlers.ConfirmNeighbor)

				// 商家申请
				verified.POST("/merchant/apply", handlers.ApplyMerchant)
				verified.GET("/merchant/status", handlers.GetMyMerchantStatus)

				// 公告浏览
				verified.GET("/announcements", handlers.GetAnnouncements)
				verified.GET("/announcements/:id", handlers.GetAnnouncementDetail)
				verified.GET("/announcements/marquee", handlers.GetMarqueeAnnouncements)

				// 商品浏览
				verified.GET("/products", handlers.GetProducts)
				verified.GET("/products/:id", handlers.GetProductDetail)

				// 订单管理（买家）
				verified.GET("/orders/my", handlers.GetMyOrders)
				verified.POST("/orders", handlers.CreateOrder)
				verified.POST("/orders/:id/confirm", handlers.ConfirmReceipt)
				verified.POST("/orders/:id/cancel", handlers.CancelOrder)

				// 商家相关
				merchant := verified.Group("/merchant")
				merchant.Use(middleware.RequireMerchant())
				{
					// 商品管理
					merchant.POST("/products", handlers.CreateProduct)
					merchant.GET("/products", handlers.GetMyProducts)
					merchant.PUT("/products/:id", handlers.UpdateProduct)
					merchant.POST("/products/:id/toggle", handlers.ToggleProductStatus)

					// 商品置顶
					merchant.POST("/products/:id/top", handlers.TopProduct)
					merchant.DELETE("/products/:id/top", handlers.CancelTopProduct)
					merchant.GET("/top/pricing", handlers.GetTopPricing)

					// 订单管理（商家）
					merchant.GET("/orders", handlers.GetMerchantOrders)
					merchant.POST("/orders/:id/accept", handlers.AcceptOrder)
				}
			}

			// 管理员相关（小程序内管理）
			admin := authorized.Group("/admin")
			admin.Use(middleware.RequireAdmin())
			{
				// 数据统计
				admin.GET("/dashboard", handlers.GetDashboardStats)

				// 用户认证审核
				admin.POST("/verifications/:id/approve", handlers.ApproveVerification)

				// 商家审核
				admin.GET("/merchants/pending", handlers.GetPendingMerchants)
				admin.POST("/merchants/:id/approve", handlers.ApproveMerchant)

				// 商品审核
				admin.GET("/products/pending", handlers.GetPendingProducts)
				admin.POST("/products/:id/approve", handlers.ApproveProduct)
				admin.POST("/products/:id/offline", handlers.ForceOfflineProduct)

				// 公告管理
				admin.POST("/announcements", handlers.CreateAnnouncement)
				admin.PUT("/announcements/:id", handlers.UpdateAnnouncement)
				admin.DELETE("/announcements/:id", handlers.DeleteAnnouncement)

				// 用户管理
				admin.POST("/users/:id/blacklist", handlers.BlacklistUser)
			}
		}
	}

	return r
}
