package handlers

import (
	"community-marketplace/internal/database"
	"community-marketplace/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// CreateOrderRequest 创建订单请求
type CreateOrderRequest struct {
	ProductID uint   `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,gt=0"`
	BuyerName string `json:"buyer_name" binding:"required"`
	Phone     string `json:"phone" binding:"required"`
	Remark    string `json:"remark"`
}

// CreateOrder 创建意向单
func CreateOrder(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)

	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 查询商品
	var product models.Product
	if err := database.DB.Preload("Merchant").First(&product, req.ProductID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "商品不存在"})
		return
	}

	if product.Status != models.ProductApproved {
		c.JSON(http.StatusBadRequest, gin.H{"error": "商品不可购买"})
		return
	}

	// 创建意向单
	order := models.IntentionOrder{
		BuyerID:        user.ID,
		BuyerName:      req.BuyerName,
		BuyerPhone:     req.Phone,
		BuyerWechat:    user.WechatID,
		ProductID:      product.ID,
		Quantity:       req.Quantity,
		Price:          product.Price,
		MerchantID:     product.MerchantID,
		MerchantWechat: product.Merchant.MerchantWechat,
		Remark:         req.Remark,
		Status:         models.OrderPending,
	}

	if err := database.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建订单失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "订单已提交，等待商家接单",
		"order":   order,
	})
}

// GetMyOrders 获取我的订单（买家视角）
func GetMyOrders(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)

	var orders []models.IntentionOrder
	if err := database.DB.Where("buyer_id = ?", user.ID).
		Preload("Product").
		Preload("Merchant").
		Order("created_at DESC").
		Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	// 处理联系方式显示逻辑
	type OrderResponse struct {
		models.IntentionOrder
		ShowMerchantWechat bool `json:"show_merchant_wechat"`
		CanCancel          bool `json:"can_cancel"`
	}

	var result []OrderResponse
	for _, order := range orders {
		result = append(result, OrderResponse{
			IntentionOrder:     order,
			ShowMerchantWechat: order.ShouldShowMerchantWechat(),
			CanCancel:          order.CanCancelByBuyer(),
		})
	}

	c.JSON(http.StatusOK, result)
}

// GetMerchantOrders 获取商家订单
func GetMerchantOrders(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)

	var orders []models.IntentionOrder
	if err := database.DB.Where("merchant_id = ?", user.ID).
		Preload("Product").
		Preload("Buyer").
		Order("created_at DESC").
		Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// AcceptOrder 商家接单
func AcceptOrder(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)
	orderID := c.Param("id")

	var order models.IntentionOrder
	if err := database.DB.First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "订单不存在"})
		return
	}

	if order.MerchantID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权操作"})
		return
	}

	if order.Status != models.OrderPending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "订单状态不允许此操作"})
		return
	}

	now := time.Now()
	order.Status = models.OrderInProgress
	order.AcceptedAt = &now

	if err := database.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "接单成功",
		"buyer_wechat": order.BuyerWechat,
	})
}

// ConfirmReceipt 买家确认收货
func ConfirmReceipt(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)
	orderID := c.Param("id")

	var order models.IntentionOrder
	if err := database.DB.Preload("Merchant").First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "订单不存在"})
		return
	}

	if order.BuyerID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权操作"})
		return
	}

	if order.Status != models.OrderInProgress {
		c.JSON(http.StatusBadRequest, gin.H{"error": "订单状态不允许此操作"})
		return
	}

	now := time.Now()
	order.Status = models.OrderCompleted
	order.CompletedAt = &now

	if err := database.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
		return
	}

	// 奖励商家积分
	addCredits(order.MerchantID, 10, models.CreditTypeOrder, "完成交易奖励", order.ID)

	c.JSON(http.StatusOK, gin.H{
		"message":         "确认收货成功",
		"merchant_wechat": order.MerchantWechat,
	})
}

// CancelOrder 取消订单
func CancelOrder(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)
	orderID := c.Param("id")

	var order models.IntentionOrder
	if err := database.DB.First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "订单不存在"})
		return
	}

	// 判断是买家还是商家
	isBuyer := order.BuyerID == user.ID
	isMerchant := order.MerchantID == user.ID

	if !isBuyer && !isMerchant {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权操作"})
		return
	}

	// 买家取消：只能在待接单且3小时内
	if isBuyer {
		if !order.CanCancelByBuyer() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "超过取消时限，请联系商家"})
			return
		}
	}

	// 商家可以随时取消待接单或进行中的订单
	if order.Status != models.OrderPending && order.Status != models.OrderInProgress {
		c.JSON(http.StatusBadRequest, gin.H{"error": "订单状态不允许取消"})
		return
	}

	now := time.Now()
	order.Status = models.OrderCancelled
	order.CancelledAt = &now
	if isBuyer {
		order.CancelledBy = "buyer"
	} else {
		order.CancelledBy = "merchant"
	}

	if err := database.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "订单已取消"})
}

// addCredits 添加积分（辅助函数）
func addCredits(userID uint, amount int, creditType models.CreditType, description string, relatedID uint) error {
	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return err
	}

	// 更新用户积分
	newBalance := user.Credits + amount
	database.DB.Model(&user).Update("credits", newBalance)

	// 记录流水
	expiresAt := time.Now().Add(90 * 24 * time.Hour) // 90天后过期
	log := models.CreditLog{
		UserID:      userID,
		Type:        creditType,
		Amount:      amount,
		Balance:     newBalance,
		Description: description,
		RelatedID:   relatedID,
		ExpiresAt:   &expiresAt,
	}
	return database.DB.Create(&log).Error
}
