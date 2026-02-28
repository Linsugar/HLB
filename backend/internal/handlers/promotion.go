package handlers

import (
	"community-marketplace/internal/database"
	"community-marketplace/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// TopProductRequest 置顶商品请求
type TopProductRequest struct {
	Duration int `json:"duration" binding:"required,oneof=1 24"` // 1小时或24小时
}

// TopProduct 置顶商品
func TopProduct(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)
	productID := c.Param("id")

	var req TopProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误，duration只能是1或24"})
		return
	}

	// 查询商品
	var product models.Product
	if err := database.DB.First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "商品不存在"})
		return
	}

	// 检查权限
	if product.MerchantID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权操作"})
		return
	}

	// 检查商品状态
	if product.Status != models.ProductApproved {
		c.JSON(http.StatusBadRequest, gin.H{"error": "只有已上架的商品才能置顶"})
		return
	}

	// 计算所需积分
	var costCredits int
	var durationHours time.Duration
	
	if req.Duration == 1 {
		costCredits = 10
		durationHours = 1 * time.Hour
	} else {
		costCredits = 50
		durationHours = 24 * time.Hour
	}

	// 检查积分是否足够
	if user.Credits < costCredits {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":          "积分不足",
			"current_credits": user.Credits,
			"required_credits": costCredits,
		})
		return
	}

	// 扣除积分
	newBalance := user.Credits - costCredits
	if err := database.DB.Model(&user).Update("credits", newBalance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "扣除积分失败"})
		return
	}

	// 记录积分流水
	creditLog := models.CreditLog{
		UserID:      user.ID,
		Type:        models.CreditTypePromotion,
		Amount:      -costCredits,
		Balance:     newBalance,
		Description: "商品置顶消耗",
		RelatedID:   product.ID,
	}
	database.DB.Create(&creditLog)

	// 设置置顶
	now := time.Now()
	expireAt := now.Add(durationHours)
	
	updates := map[string]interface{}{
		"is_top":        true,
		"top_expire_at": expireAt,
	}

	if err := database.DB.Model(&product).Updates(updates).Error; err != nil {
		// 如果置顶失败，退还积分
		database.DB.Model(&user).Update("credits", user.Credits)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "置顶失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":         "置顶成功",
		"cost_credits":    costCredits,
		"remaining_credits": newBalance,
		"expire_at":       expireAt,
		"duration_hours":  req.Duration,
	})
}

// CancelTopProduct 取消置顶
func CancelTopProduct(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)
	productID := c.Param("id")

	var product models.Product
	if err := database.DB.First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "商品不存在"})
		return
	}

	if product.MerchantID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权操作"})
		return
	}

	updates := map[string]interface{}{
		"is_top":        false,
		"top_expire_at": nil,
	}

	if err := database.DB.Model(&product).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "取消置顶失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "已取消置顶"})
}

// GetTopPricing 获取置顶价格
func GetTopPricing(c *gin.Context) {
	pricing := []map[string]interface{}{
		{
			"duration":     1,
			"duration_text": "1小时",
			"credits":      10,
			"description":  "商品在分类列表中置顶1小时",
		},
		{
			"duration":     24,
			"duration_text": "1天",
			"credits":      50,
			"description":  "商品在分类列表中置顶24小时",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"pricing": pricing,
	})
}
