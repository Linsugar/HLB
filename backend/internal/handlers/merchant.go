package handlers

import (
	"community-marketplace/internal/database"
	"community-marketplace/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ApplyMerchantRequest 申请成为商家请求
type ApplyMerchantRequest struct {
	ShopName       string `json:"shop_name" binding:"required"`
	BusinessType   string `json:"business_type" binding:"required"`
	MerchantWechat string `json:"merchant_wechat" binding:"required"`
	ContactInfo    string `json:"contact_info"`
}

// ApplyMerchant 申请成为商家
func ApplyMerchant(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)

	// 检查是否已经是商家
	if user.IsMerchant {
		c.JSON(http.StatusBadRequest, gin.H{"error": "您已经是商家"})
		return
	}

	var req ApplyMerchantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 更新用户信息，标记为待审核
	updates := map[string]interface{}{
		"shop_name":       req.ShopName,
		"business_type":   req.BusinessType,
		"merchant_wechat": req.MerchantWechat,
	}

	if err := database.DB.Model(&user).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "商家申请已提交，等待管理员审核"})
}

// GetMyMerchantStatus 获取我的商家状态
func GetMyMerchantStatus(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)

	c.JSON(http.StatusOK, gin.H{
		"is_merchant":     user.IsMerchant,
		"shop_name":       user.ShopName,
		"business_type":   user.BusinessType,
		"merchant_wechat": user.MerchantWechat,
		"credits":         user.Credits,
		"credit_score":    user.CreditScore,
	})
}
