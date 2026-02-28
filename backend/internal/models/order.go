package models

import (
	"time"
)

// OrderStatus 订单状态
type OrderStatus string

const (
	OrderPending   OrderStatus = "pending"   // 待接单
	OrderInProgress OrderStatus = "in_progress" // 进行中
	OrderCompleted OrderStatus = "completed" // 已完成
	OrderCancelled OrderStatus = "cancelled" // 已取消
)

// IntentionOrder 意向单（非真实订单）
type IntentionOrder struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 买家信息
	BuyerID     uint   `gorm:"not null;index" json:"buyer_id"`
	BuyerName   string `gorm:"size:64;not null" json:"buyer_name"`
	BuyerPhone  string `gorm:"size:32;not null" json:"buyer_phone"`
	BuyerWechat string `gorm:"size:128" json:"buyer_wechat"` // 买家微信号
	Remark      string `gorm:"type:text" json:"remark,omitempty"`
	
	// 商品信息
	ProductID uint    `gorm:"not null;index" json:"product_id"`
	Quantity  int     `gorm:"not null" json:"quantity"`
	Price     float64 `gorm:"not null" json:"price"` // 下单时的价格
	
	// 商家信息
	MerchantID     uint   `gorm:"not null;index" json:"merchant_id"`
	MerchantWechat string `gorm:"size:128" json:"merchant_wechat"` // 商家微信号
	
	// 订单状态
	Status         OrderStatus `gorm:"size:32;default:'pending'" json:"status"`
	AcceptedAt     *time.Time  `json:"accepted_at,omitempty"`     // 接单时间
	CompletedAt    *time.Time  `json:"completed_at,omitempty"`    // 完成时间
	CancelledAt    *time.Time  `json:"cancelled_at,omitempty"`    // 取消时间
	CancelledBy    string      `gorm:"size:32" json:"cancelled_by,omitempty"` // buyer, merchant
	
	// 关联
	Buyer    User    `gorm:"foreignKey:BuyerID" json:"buyer,omitempty"`
	Merchant User    `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	Product  Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

// CanCancelByBuyer 买家是否可以取消订单（3小时内）
func (o *IntentionOrder) CanCancelByBuyer() bool {
	if o.Status != OrderPending {
		return false
	}
	return time.Since(o.CreatedAt) < 3*time.Hour
}

// ShouldShowMerchantWechat 是否应该显示商家微信号给买家
func (o *IntentionOrder) ShouldShowMerchantWechat() bool {
	// 超过3小时或订单进行中/已完成
	return time.Since(o.CreatedAt) >= 3*time.Hour || 
		o.Status == OrderInProgress || 
		o.Status == OrderCompleted
}
