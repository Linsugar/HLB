package models

import (
	"time"
)

// VerificationStatus 认证状态
type VerificationStatus string

const (
	VerificationPending   VerificationStatus = "pending"    // 待认证
	VerificationReviewing VerificationStatus = "reviewing"  // 待审查（已获得3个确认）
	VerificationApproved  VerificationStatus = "approved"   // 已认证
	VerificationRejected  VerificationStatus = "rejected"   // 认证失败
	VerificationSuspicious VerificationStatus = "suspicious" // 存疑
)

// User 用户模型
type User struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 微信信息
	OpenID    string `gorm:"uniqueIndex;size:128;not null" json:"openid"`
	Nickname  string `gorm:"size:128" json:"nickname"`
	AvatarURL string `gorm:"size:512" json:"avatar_url"`

	// 认证信息
	RealName       string             `gorm:"size:64" json:"real_name"`
	BuildingNumber string             `gorm:"size:64" json:"building_number"` // 楼栋号
	Phone          string             `gorm:"size:32" json:"phone"`
	WechatID       string             `gorm:"size:128" json:"wechat_id"` // 用户微信号
	Status         VerificationStatus `gorm:"size:32;default:'pending'" json:"status"`
	
	// 认证截图（审核通过后删除）
	NicknameScreenshot string `gorm:"size:512" json:"nickname_screenshot,omitempty"`
	
	// 商家信息
	IsMerchant     bool   `gorm:"default:false" json:"is_merchant"`
	ShopName       string `gorm:"size:128" json:"shop_name,omitempty"`
	BusinessType   string `gorm:"size:64" json:"business_type,omitempty"`
	MerchantWechat string `gorm:"size:128" json:"merchant_wechat,omitempty"` // 商家微信号
	Credits        int    `gorm:"default:0" json:"credits"`                   // 积分
	CreditScore    int    `gorm:"default:100" json:"credit_score"`            // 信用分
	
	// 状态
	IsBlacklisted bool `gorm:"default:false" json:"is_blacklisted"`
}

// NeighborConfirmation 邻居确认记录
type NeighborConfirmation struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`

	ApplicantID uint `gorm:"not null;index" json:"applicant_id"` // 申请人ID
	ConfirmerID uint `gorm:"not null;index" json:"confirmer_id"` // 确认人ID
	Action      string `gorm:"size:32;not null" json:"action"` // confirm, reject

	Applicant User `gorm:"foreignKey:ApplicantID" json:"applicant,omitempty"`
	Confirmer User `gorm:"foreignKey:ConfirmerID" json:"confirmer,omitempty"`
}

// VerificationReview 认证审查记录（获得3个确认后的24小时等待期）
type VerificationReview struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	UserID           uint       `gorm:"not null;uniqueIndex" json:"user_id"`
	ConfirmationCount int       `gorm:"default:0" json:"confirmation_count"`
	ReviewStartTime  *time.Time `json:"review_start_time,omitempty"` // 开始24小时倒计时的时间
	AutoApproveTime  *time.Time `json:"auto_approve_time,omitempty"` // 自动通过时间
	AdminRejected    bool       `gorm:"default:false" json:"admin_rejected"`
	
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
