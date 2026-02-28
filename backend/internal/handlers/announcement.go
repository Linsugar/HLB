package handlers

import (
	"community-marketplace/internal/database"
	"community-marketplace/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateAnnouncementRequest 创建公告请求
type CreateAnnouncementRequest struct {
	Title         string `json:"title" binding:"required"`
	Summary       string `json:"summary"`
	Content       string `json:"content" binding:"required"`
	CoverImage    string `json:"cover_image"`
	Contact       string `json:"contact"`
	ShowInMarquee bool   `json:"show_in_marquee"`
}

// CreateAnnouncement 创建公告（管理员）
func CreateAnnouncement(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req CreateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	announcement := models.Announcement{
		Title:         req.Title,
		Summary:       req.Summary,
		Content:       req.Content,
		CoverImage:    req.CoverImage,
		Contact:       req.Contact,
		ShowInMarquee: req.ShowInMarquee,
		IsPublished:   true,
		PublishedBy:   userID.(uint),
	}

	if err := database.DB.Create(&announcement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "公告发布成功",
		"announcement": announcement,
	})
}

// GetAnnouncements 获取公告列表
func GetAnnouncements(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var total int64
	query := database.DB.Model(&models.Announcement{}).Where("is_published = ?", true)
	query.Count(&total)

	var announcements []models.Announcement
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&announcements).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"announcements": announcements,
		"total":         total,
		"page":          page,
		"page_size":     pageSize,
	})
}

// GetAnnouncementDetail 获取公告详情
func GetAnnouncementDetail(c *gin.Context) {
	announcementID := c.Param("id")

	var announcement models.Announcement
	if err := database.DB.Preload("Publisher").First(&announcement, announcementID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "公告不存在"})
		return
	}

	c.JSON(http.StatusOK, announcement)
}

// GetMarqueeAnnouncements 获取跑马灯公告
func GetMarqueeAnnouncements(c *gin.Context) {
	var announcements []models.Announcement
	if err := database.DB.Where("is_published = ? AND show_in_marquee = ?", true, true).
		Order("created_at DESC").
		Limit(10).
		Find(&announcements).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, announcements)
}

// UpdateAnnouncement 更新公告（管理员）
func UpdateAnnouncement(c *gin.Context) {
	announcementID := c.Param("id")

	var announcement models.Announcement
	if err := database.DB.First(&announcement, announcementID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "公告不存在"})
		return
	}

	var req CreateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	updates := map[string]interface{}{
		"title":           req.Title,
		"summary":         req.Summary,
		"content":         req.Content,
		"cover_image":     req.CoverImage,
		"contact":         req.Contact,
		"show_in_marquee": req.ShowInMarquee,
	}

	if err := database.DB.Model(&announcement).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteAnnouncement 删除公告（管理员）
func DeleteAnnouncement(c *gin.Context) {
	announcementID := c.Param("id")

	if err := database.DB.Delete(&models.Announcement{}, announcementID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
