package handlers

import (
	"community-marketplace/internal/database"
	"community-marketplace/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// GetPendingMerchants 获取待审核商家列表
func GetPendingMerchants(c *gin.Context) {
	var users []models.User
	if err := database.DB.Where("is_merchant = ? AND shop_name != ''", false).
		Order("updated_at DESC").
		Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, users)
}

// ApproveMerchantRequest 审核商家请求
type ApproveMerchantRequest struct {
	Approved bool   `json:"approved" binding:"required"`
	Reason   string `json:"reason"`
}

// ApproveMerchant 审核商家申请
func ApproveMerchant(c *gin.Context) {
	userID := c.Param("id")

	var req ApproveMerchantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if req.Approved {
		// 审核通过，授予商家权限并初始化积分
		updates := map[string]interface{}{
			"is_merchant": true,
			"credits":     100, // 初始100积分
		}
		if err := database.DB.Model(&user).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "审核失败"})
			return
		}

		// 记录积分流水
		expiresAt := time.Now().Add(90 * 24 * time.Hour)
		creditLog := models.CreditLog{
			UserID:      user.ID,
			Type:        models.CreditTypeRegister,
			Amount:      100,
			Balance:     100,
			Description: "商家注册奖励",
			ExpiresAt:   &expiresAt,
		}
		database.DB.Create(&creditLog)

		c.JSON(http.StatusOK, gin.H{"message": "审核通过，商家权限已开通"})
	} else {
		// 审核拒绝，清空商家信息
		updates := map[string]interface{}{
			"shop_name":       "",
			"business_type":   "",
			"merchant_wechat": "",
		}
		if err := database.DB.Model(&user).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "审核拒绝",
			"reason":  req.Reason,
		})
	}
}

// GetPendingProducts 获取待审核商品列表
func GetPendingProducts(c *gin.Context) {
	var products []models.Product
	if err := database.DB.Where("status = ?", models.ProductPending).
		Preload("Merchant").
		Order("created_at DESC").
		Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, products)
}

// ApproveProductRequest 审核商品请求
type ApproveProductRequest struct {
	Approved     bool   `json:"approved" binding:"required"`
	RejectReason string `json:"reject_reason"`
}

// ApproveProduct 审核商品
func ApproveProduct(c *gin.Context) {
	productID := c.Param("id")

	var req ApproveProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	var product models.Product
	if err := database.DB.First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "商品不存在"})
		return
	}

	if req.Approved {
		// 审核通过
		if err := database.DB.Model(&product).Update("status", models.ProductApproved).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "审核失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "审核通过，商品已上架"})
	} else {
		// 审核拒绝
		updates := map[string]interface{}{
			"status":        models.ProductRejected,
			"reject_reason": req.RejectReason,
		}
		if err := database.DB.Model(&product).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": "审核拒绝",
			"reason":  req.RejectReason,
		})
	}
}

// ApproveVerificationRequest 审核用户认证请求
type ApproveVerificationRequest struct {
	Approved     bool   `json:"approved" binding:"required"`
	RejectReason string `json:"reject_reason"`
}

// ApproveVerification 管理员审核用户认证
func ApproveVerification(c *gin.Context) {
	userID := c.Param("id")

	var req ApproveVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if req.Approved {
		// 审核通过
		updates := map[string]interface{}{
			"status":              models.VerificationApproved,
			"nickname_screenshot": "", // 删除截图
		}
		if err := database.DB.Model(&user).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "审核失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "审核通过"})
	} else {
		// 审核拒绝
		if err := database.DB.Model(&user).Update("status", models.VerificationRejected).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": "审核拒绝",
			"reason":  req.RejectReason,
		})
	}
}

// GetDashboardStats 获取管理后台统计数据
func GetDashboardStats(c *gin.Context) {
	var stats struct {
		TotalUsers            int64 `json:"total_users"`
		VerifiedUsers         int64 `json:"verified_users"`
		PendingVerifications  int64 `json:"pending_verifications"`
		TotalMerchants        int64 `json:"total_merchants"`
		PendingMerchants      int64 `json:"pending_merchants"`
		TotalProducts         int64 `json:"total_products"`
		PendingProducts       int64 `json:"pending_products"`
		TotalOrders           int64 `json:"total_orders"`
		CompletedOrders       int64 `json:"completed_orders"`
		TotalAnnouncements    int64 `json:"total_announcements"`
	}

	// 用户统计
	database.DB.Model(&models.User{}).Count(&stats.TotalUsers)
	database.DB.Model(&models.User{}).Where("status = ?", models.VerificationApproved).Count(&stats.VerifiedUsers)
	database.DB.Model(&models.User{}).Where("status IN ?", []models.VerificationStatus{
		models.VerificationPending,
		models.VerificationReviewing,
		models.VerificationSuspicious,
	}).Count(&stats.PendingVerifications)

	// 商家统计
	database.DB.Model(&models.User{}).Where("is_merchant = ?", true).Count(&stats.TotalMerchants)
	database.DB.Model(&models.User{}).Where("is_merchant = ? AND shop_name != ''", false).Count(&stats.PendingMerchants)

	// 商品统计
	database.DB.Model(&models.Product{}).Count(&stats.TotalProducts)
	database.DB.Model(&models.Product{}).Where("status = ?", models.ProductPending).Count(&stats.PendingProducts)

	// 订单统计
	database.DB.Model(&models.IntentionOrder{}).Count(&stats.TotalOrders)
	database.DB.Model(&models.IntentionOrder{}).Where("status = ?", models.OrderCompleted).Count(&stats.CompletedOrders)

	// 公告统计
	database.DB.Model(&models.Announcement{}).Count(&stats.TotalAnnouncements)

	c.JSON(http.StatusOK, stats)
}

// BlacklistUserRequest 拉黑用户请求
type BlacklistUserRequest struct {
	Blacklist bool   `json:"blacklist" binding:"required"`
	Reason    string `json:"reason"`
}

// BlacklistUser 拉黑/解除拉黑用户
func BlacklistUser(c *gin.Context) {
	userID := c.Param("id")

	var req BlacklistUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if err := database.DB.Model(&user).Update("is_blacklisted", req.Blacklist).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
		return
	}

	if req.Blacklist {
		c.JSON(http.StatusOK, gin.H{
			"message": "用户已拉黑",
			"reason":  req.Reason,
		})
	} else {
		c.JSON(http.StatusOK, gin.H{"message": "已解除拉黑"})
	}
}

// ForceOfflineProduct 强制下架商品
func ForceOfflineProduct(c *gin.Context) {
	productID := c.Param("id")

	var product models.Product
	if err := database.DB.First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "商品不存在"})
		return
	}

	if err := database.DB.Model(&product).Update("status", models.ProductOffline).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "商品已强制下架"})
}
