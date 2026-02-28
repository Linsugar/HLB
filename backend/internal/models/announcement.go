package models

import (
	"time"
)

// Announcement 公告模型
type Announcement struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Title      string `gorm:"size:256;not null" json:"title"`
	Summary    string `gorm:"size:512" json:"summary"`
	Content    string `gorm:"type:text;not null" json:"content"`
	CoverImage string `gorm:"size:512" json:"cover_image,omitempty"`
	Contact    string `gorm:"size:256" json:"contact,omitempty"` // 联系人信息
	
	ShowInMarquee bool `gorm:"default:false" json:"show_in_marquee"` // 是否在跑马灯显示
	IsPublished   bool `gorm:"default:true" json:"is_published"`
	
	PublishedBy uint `gorm:"not null" json:"published_by"` // 发布人（管理员）
	Publisher   User `gorm:"foreignKey:PublishedBy" json:"publisher,omitempty"`
}
