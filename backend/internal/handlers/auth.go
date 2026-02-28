package handlers

import (
	"community-marketplace/internal/cache"
	"community-marketplace/internal/config"
	"community-marketplace/internal/database"
	"community-marketplace/internal/middleware"
	"community-marketplace/internal/models"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// WechatLoginRequest 微信登录请求
type WechatLoginRequest struct {
	Code string `json:"code" binding:"required"`
}

// WechatSession 微信会话信息
type WechatSession struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// WechatLogin 微信登录
func WechatLogin(c *gin.Context) {
	var req WechatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 调用微信API获取openid
	url := fmt.Sprintf("https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		config.AppConfig.Wechat.AppID,
		config.AppConfig.Wechat.AppSecret,
		req.Code,
	)

	resp, err := http.Get(url)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "微信登录失败"})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取响应失败"})
		return
	}

	var session WechatSession
	if err := json.Unmarshal(body, &session); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "解析响应失败"})
		return
	}

	if session.ErrCode != 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": session.ErrMsg})
		return
	}

	// 查找或创建用户
	var user models.User
	result := database.DB.Where("open_id = ?", session.OpenID).First(&user)
	
	if result.Error != nil {
		// 创建新用户
		user = models.User{
			OpenID: session.OpenID,
			Status: models.VerificationPending,
		}
		if err := database.DB.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败"})
			return
		}
	}

	// 生成JWT token
	token, err := generateToken(user.ID, user.OpenID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成令牌失败"})
		return
	}

	// 检查是否为管理员
	isAdmin := config.AppConfig.IsAdmin(user.OpenID)

	c.JSON(http.StatusOK, gin.H{
		"token":    token,
		"user":     user,
		"is_admin": isAdmin,
	})
}

// Logout 用户登出
func Logout(c *gin.Context) {
	tokenString, exists := c.Get("token")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未找到token"})
		return
	}

	// 解析token获取过期时间
	token, err := jwt.ParseWithClaims(tokenString.(string), &middleware.Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.AppConfig.JWT.Secret), nil
	})

	if err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "登出成功"})
		return
	}

	claims, ok := token.Claims.(*middleware.Claims)
	if !ok {
		c.JSON(http.StatusOK, gin.H{"message": "登出成功"})
		return
	}

	// 计算token剩余有效期
	expiration := time.Until(claims.ExpiresAt.Time)
	if expiration > 0 {
		// 将token加入黑名单，过期时间为token的剩余有效期
		cache.AddTokenToBlacklist(tokenString.(string), expiration)
	}

	c.JSON(http.StatusOK, gin.H{"message": "登出成功"})
}

// generateToken 生成JWT token
func generateToken(userID uint, openID string) (string, error) {
	claims := middleware.Claims{
		UserID: userID,
		OpenID: openID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(config.AppConfig.JWT.ExpireHours))),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.AppConfig.JWT.Secret))
}

// GetUserInfo 获取用户信息
func GetUserInfo(c *gin.Context) {
	userID, _ := c.Get("user_id")
	openID, _ := c.Get("openid")

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	isAdmin := config.AppConfig.IsAdmin(openID.(string))

	c.JSON(http.StatusOK, gin.H{
		"user":     user,
		"is_admin": isAdmin,
	})
}

// UpdateUserProfile 更新用户资料
type UpdateUserProfileRequest struct {
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Phone     string `json:"phone"`
	WechatID  string `json:"wechat_id"`
}

func UpdateUserProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req UpdateUserProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	updates := map[string]interface{}{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.AvatarURL != "" {
		updates["avatar_url"] = req.AvatarURL
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.WechatID != "" {
		updates["wechat_id"] = req.WechatID
	}

	if err := database.DB.Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}
