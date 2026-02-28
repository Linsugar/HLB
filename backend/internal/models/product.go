package models

import (
	"time"
)

// ProductStatus 商品状态
type ProductStatus string

const (
	ProductPending  ProductStatus = "pending"  // 待审核
	ProductApproved ProductStatus = "approved" // 已上架
	ProductOffline  ProductStatus = "offline"  // 已下架
	ProductRejected ProductStatus = "rejected" // 审核失败
)

// ProductCategory 商品分类
type ProductCategory string

const (
	CategoryFruit    ProductCategory = "fruit"    // 水果类
	CategoryFood     ProductCategory = "food"     // 食物类
	CategoryIdle     ProductCategory = "idle"     // 闲置类
	CategoryPet      ProductCategory = "pet"      // 宠物类
	CategoryHelp     ProductCategory = "help"     // 求助类
)

// Product 商品模型
type Product struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 基本信息
	Title       string          `gorm:"size:256;not null" json:"title"`
	Description string          `gorm:"type:text" json:"description"`
	Price       float64         `gorm:"not null" json:"price"`
	Stock       int             `gorm:"not null;default:0" json:"stock"`
	Category    ProductCategory `gorm:"size:32;not null" json:"category"`
	Status      ProductStatus   `gorm:"size:32;default:'pending'" json:"status"`
	
	// 送货说明
	DeliveryInfo string `gorm:"type:text;not null" json:"delivery_info"`
	
	// 媒体文件
	Images string `gorm:"type:text" json:"images"` // JSON数组存储图片URL
	Video  string `gorm:"size:512" json:"video,omitempty"`
	
	// 商家信息
	MerchantID uint `gorm:"not null;index" json:"merchant_id"`
	Merchant User `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	
	// 统计数据
	ViewCount  int `gorm:"default:0" json:"view_count"`  // 曝光量
	ClickCount int `gorm:"default:0" json:"click_count"` // 点击量
	
	// 置顶信息
	IsTop       bool       `gorm:"default:false" json:"is_top"`        // 是否置顶
	TopExpireAt *time.Time `json:"top_expire_at,omitempty"`            // 置顶过期时间
	
	// 审核信息
	RejectReason string `gorm:"type:text" json:"reject_reason,omitempty"`
}

// IsTopActive 检查置顶是否有效
func (p *Product) IsTopActive() bool {
	if !p.IsTop {
		return false
	}
	if p.TopExpireAt == nil {
		return false
	}
	return p.TopExpireAt.After(time.Now())
}
