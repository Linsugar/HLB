package handlers

import (
	"community-marketplace/internal/database"
	"community-marketplace/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ApplyVerificationRequest 申请认证请求
type ApplyVerificationRequest struct {
	RealName           string `json:"real_name" binding:"required"`
	BuildingNumber     string `json:"building_number" binding:"required"`
	Phone              string `json:"phone" binding:"required"`
	NicknameScreenshot string `json:"nickname_screenshot" binding:"required"`
}

// ApplyVerification 申请业主认证
func ApplyVerification(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req ApplyVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 更新用户信息
	updates := map[string]interface{}{
		"real_name":           req.RealName,
		"building_number":     req.BuildingNumber,
		"phone":               req.Phone,
		"nickname_screenshot": req.NicknameScreenshot,
		"status":              models.VerificationPending,
	}

	if err := database.DB.Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交失败"})
		return
	}

	// 创建审查记录
	review := models.VerificationReview{
		UserID:            userID.(uint),
		ConfirmationCount: 0,
	}
	database.DB.Create(&review)

	c.JSON(http.StatusOK, gin.H{"message": "认证申请已提交"})
}

// GetPendingVerifications 获取待认证列表
func GetPendingVerifications(c *gin.Context) {
	var users []models.User
	
	// 查询待认证和待审查状态的用户
	if err := database.DB.Where("status IN ?", []models.VerificationStatus{
		models.VerificationPending,
		models.VerificationReviewing,
	}).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	// 获取每个用户的确认数量
	type UserWithConfirmations struct {
		models.User
		ConfirmationCount int        `json:"confirmation_count"`
		ReviewStartTime   *time.Time `json:"review_start_time,omitempty"`
		AutoApproveTime   *time.Time `json:"auto_approve_time,omitempty"`
	}

	var result []UserWithConfirmations
	for _, user := range users {
		var review models.VerificationReview
		database.DB.Where("user_id = ?", user.ID).First(&review)

		result = append(result, UserWithConfirmations{
			User:              user,
			ConfirmationCount: review.ConfirmationCount,
			ReviewStartTime:   review.ReviewStartTime,
			AutoApproveTime:   review.AutoApproveTime,
		})
	}

	c.JSON(http.StatusOK, result)
}

// ConfirmNeighborRequest 确认邻居请求
type ConfirmNeighborRequest struct {
	ApplicantID uint   `json:"applicant_id" binding:"required"`
	Action      string `json:"action" binding:"required,oneof=confirm reject"`
}

// ConfirmNeighbor 确认邻居认证
func ConfirmNeighbor(c *gin.Context) {
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)

	var req ConfirmNeighborRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 检查是否已经确认过
	var existing models.NeighborConfirmation
	if err := database.DB.Where("applicant_id = ? AND confirmer_id = ?", req.ApplicantID, user.ID).First(&existing).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "您已确认过该用户"})
		return
	}

	// 创建确认记录
	confirmation := models.NeighborConfirmation{
		ApplicantID: req.ApplicantID,
		ConfirmerID: user.ID,
		Action:      req.Action,
	}

	if err := database.DB.Create(&confirmation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
		return
	}

	// 如果是拒绝，标记为存疑
	if req.Action == "reject" {
		database.DB.Model(&models.User{}).Where("id = ?", req.ApplicantID).Update("status", models.VerificationSuspicious)
		c.JSON(http.StatusOK, gin.H{"message": "已标记为存疑，转管理员审核"})
		return
	}

	// 统计确认数量
	var count int64
	database.DB.Model(&models.NeighborConfirmation{}).
		Where("applicant_id = ? AND action = ?", req.ApplicantID, "confirm").
		Count(&count)

	// 更新审查记录
	var review models.VerificationReview
	database.DB.Where("user_id = ?", req.ApplicantID).First(&review)
	review.ConfirmationCount = int(count)

	// 如果达到3个确认，开始24小时倒计时
	if count >= 3 && review.ReviewStartTime == nil {
		now := time.Now()
		autoApproveTime := now.Add(24 * time.Hour)
		review.ReviewStartTime = &now
		review.AutoApproveTime = &autoApproveTime

		// 更新用户状态为待审查
		database.DB.Model(&models.User{}).Where("id = ?", req.ApplicantID).Update("status", models.VerificationReviewing)
	}

	database.DB.Save(&review)

	c.JSON(http.StatusOK, gin.H{
		"message":            "确认成功",
		"confirmation_count": count,
	})
}

// GetMyVerificationStatus 获取我的认证状态
func GetMyVerificationStatus(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	var review models.VerificationReview
	database.DB.Where("user_id = ?", userID).First(&review)

	c.JSON(http.StatusOK, gin.H{
		"status":             user.Status,
		"confirmation_count": review.ConfirmationCount,
		"review_start_time":  review.ReviewStartTime,
		"auto_approve_time":  review.AutoApproveTime,
	})
}
