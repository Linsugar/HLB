package models

import (
	"time"
)

// Review 评价模型
type Review struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	OrderID    uint   `gorm:"not null;uniqueIndex" json:"order_id"` // 一个订单只能评价一次
	BuyerID    uint   `gorm:"not null;index" json:"buyer_id"`
	MerchantID uint   `gorm:"not null;index" json:"merchant_id"`
	ProductID  uint   `gorm:"not null;index" json:"product_id"`
	
	Rating  int    `gorm:"not null" json:"rating"` // 1-5星
	Content string `gorm:"type:text" json:"content"`
	Images  string `gorm:"type:text" json:"images,omitempty"` // JSON数组存储图片URL
	
	IsHidden bool `gorm:"default:false" json:"is_hidden"` // 管理员隐藏违规评价
	
	Buyer    User           `gorm:"foreignKey:BuyerID" json:"buyer,omitempty"`
	Merchant User           `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	Product  Product        `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Order    IntentionOrder `gorm:"foreignKey:OrderID" json:"order,omitempty"`
}
