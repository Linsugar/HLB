package handlers

import (
	"community-marketplace/internal/cache"
	"community-marketplace/internal/database"
	"community-marketplace/internal/models"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CreateProductRequest 创建商品请求
type CreateProductRequest struct {
	Title        string                  `json:"title" binding:"required"`
	Description  string                  `json:"description"`
	Price        float64                 `json:"price" binding:"required,gt=0"`
	Stock        int                     `json:"stock" binding:"required,gte=0"`
	Category     models.ProductCategory  `json:"category" binding:"required"`
	DeliveryInfo string                  `json:"delivery_info" binding:"required"`
	Images       string                  `json:"images"`
	Video        string                  `json:"video"`
}

// CreateProduct 创建商品
func CreateProduct(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)

	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	product := models.Product{
		Title:        req.Title,
		Description:  req.Description,
		Price:        req.Price,
		Stock:        req.Stock,
		Category:     req.Category,
		DeliveryInfo: req.DeliveryInfo,
		Images:       req.Images,
		Video:        req.Video,
		MerchantID:   user.ID,
		Status:       models.ProductPending,
	}

	if err := database.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	// 清除商品列表缓存
	cache.DelProductListCache()

	c.JSON(http.StatusOK, gin.H{
		"message": "商品已提交审核",
		"product": product,
	})
}

// GetProducts 获取商品列表
func GetProducts(c *gin.Context) {
	category := c.Query("category")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	// 尝试从缓存获取
	cacheKey := category
	if cacheKey == "" {
		cacheKey = "all"
	}
	
	cachedData, err := cache.GetProductList(cacheKey, page)
	if err == nil && cachedData != "" {
		// 缓存命中，直接返回
		var result map[string]interface{}
		if json.Unmarshal([]byte(cachedData), &result) == nil {
			c.JSON(http.StatusOK, result)
			return
		}
	}

	// 缓存未命中，查询数据库
	query := database.DB.Model(&models.Product{}).Where("status = ?", models.ProductApproved)

	// 分类筛选
	if category != "" && category != "all" {
		query = query.Where("category = ?", category)
	}

	// 分页
	var total int64
	query.Count(&total)

	var products []models.Product
	offset := (page - 1) * pageSize
	
	// 排序：置顶且未过期的商品在前，然后按创建时间倒序
	if err := query.Preload("Merchant").
		Order("CASE WHEN is_top = true AND top_expire_at > NOW() THEN 0 ELSE 1 END").
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	// 标记置顶商品
	type ProductWithTop struct {
		models.Product
		IsTopActive bool `json:"is_top_active"`
	}

	var result []ProductWithTop
	for _, p := range products {
		result = append(result, ProductWithTop{
			Product:     p,
			IsTopActive: p.IsTopActive(),
		})
	}

	response := gin.H{
		"products":  result,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}

	// 缓存结果
	cache.SetProductList(cacheKey, page, response)

	c.JSON(http.StatusOK, response)
}

// GetProductDetail 获取商品详情
func GetProductDetail(c *gin.Context) {
	productID := c.Param("id")
	productIDUint, _ := strconv.ParseUint(productID, 10, 32)

	// 尝试从缓存获取
	cachedData, err := cache.GetProductDetail(uint(productIDUint))
	if err == nil && cachedData != "" {
		var product models.Product
		if json.Unmarshal([]byte(cachedData), &product) == nil {
			// 增加浏览量（异步，不影响响应）
			go func() {
				database.DB.Model(&models.Product{}).Where("id = ?", productID).
					Update("view_count", gorm.Expr("view_count + 1"))
				cache.IncrProductView(uint(productIDUint))
			}()
			
			c.JSON(http.StatusOK, product)
			return
		}
	}

	// 缓存未命中，查询数据库
	var product models.Product
	if err := database.DB.Preload("Merchant").First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "商品不存在"})
		return
	}

	// 增加浏览量
	database.DB.Model(&product).Update("view_count", product.ViewCount+1)
	product.ViewCount++

	// 缓存商品详情
	cache.SetProductDetail(uint(productIDUint), product)
	
	// 记录浏览量到Redis（用于统计热门商品）
	cache.IncrProductView(uint(productIDUint))

	c.JSON(http.StatusOK, product)
}

// UpdateProduct 更新商品
func UpdateProduct(c *gin.Context) {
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

	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	updates := map[string]interface{}{
		"title":         req.Title,
		"description":   req.Description,
		"price":         req.Price,
		"stock":         req.Stock,
		"category":      req.Category,
		"delivery_info": req.DeliveryInfo,
		"images":        req.Images,
		"video":         req.Video,
	}

	if err := database.DB.Model(&product).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	// 清除缓存
	cache.DelProductDetail(product.ID)
	cache.DelProductListCache()

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// ToggleProductStatus 上架/下架商品
func ToggleProductStatus(c *gin.Context) {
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

	var newStatus models.ProductStatus
	if product.Status == models.ProductApproved {
		newStatus = models.ProductOffline
	} else if product.Status == models.ProductOffline {
		newStatus = models.ProductApproved
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "商品状态不允许此操作"})
		return
	}

	if err := database.DB.Model(&product).Update("status", newStatus).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
		return
	}

	// 清除缓存
	cache.DelProductDetail(product.ID)
	cache.DelProductListCache()

	c.JSON(http.StatusOK, gin.H{
		"message": "操作成功",
		"status":  newStatus,
	})
}

// GetMyProducts 获取我的商品列表
func GetMyProducts(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)

	var products []models.Product
	if err := database.DB.Where("merchant_id = ?", user.ID).
		Order("created_at DESC").
		Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, products)
}
