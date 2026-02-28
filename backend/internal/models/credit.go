package models

import (
	"time"
)

// CreditType 积分类型
type CreditType string

const (
	CreditTypeRegister   CreditType = "register"   // 注册奖励
	CreditTypeMonthly    CreditType = "monthly"    // 月度发放
	CreditTypeOrder      CreditType = "order"      // 完成交易
	CreditTypeInvite     CreditType = "invite"     // 邀请奖励
	CreditTypePromotion  CreditType = "promotion"  // 推广消耗
	CreditTypeExpired    CreditType = "expired"    // 过期扣除
)

// CreditLog 积分流水
type CreditLog struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`

	UserID      uint       `gorm:"not null;index" json:"user_id"`
	Type        CreditType `gorm:"size:32;not null" json:"type"`
	Amount      int        `gorm:"not null" json:"amount"` // 正数为增加，负数为减少
	Balance     int        `gorm:"not null" json:"balance"` // 操作后余额
	Description string     `gorm:"size:512" json:"description"`
	RelatedID   uint       `json:"related_id,omitempty"` // 关联ID（如订单ID、推广ID）
	ExpiresAt   *time.Time `json:"expires_at,omitempty"` // 过期时间（90天）
	
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
