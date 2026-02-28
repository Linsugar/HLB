package tasks

import (
	"community-marketplace/internal/database"
	"community-marketplace/internal/models"
	"log"
	"time"
)

// StartScheduler 启动定时任务
func StartScheduler() {
	// 每5分钟清理一次过期的置顶
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			cleanExpiredTopProducts()
		}
	}()

	// 每天凌晨1点发放月度积分
	go func() {
		for {
			now := time.Now()
			// 计算到明天凌晨1点的时间
			next := time.Date(now.Year(), now.Month(), now.Day()+1, 1, 0, 0, 0, now.Location())
			duration := next.Sub(now)

			time.Sleep(duration)
			grantMonthlyCredits()
		}
	}()

	log.Println("Scheduler started")
}

// cleanExpiredTopProducts 清理过期的置顶商品
func cleanExpiredTopProducts() {
	result := database.DB.Model(&models.Product{}).
		Where("is_top = ? AND top_expire_at < ?", true, time.Now()).
		Updates(map[string]interface{}{
			"is_top":        false,
			"top_expire_at": nil,
		})

	if result.Error != nil {
		log.Printf("Failed to clean expired top products: %v", result.Error)
		return
	}

	if result.RowsAffected > 0 {
		log.Printf("Cleaned %d expired top products", result.RowsAffected)
	}
}

// grantMonthlyCredits 发放月度积分
func grantMonthlyCredits() {
	// 查询所有商家
	var merchants []models.User
	if err := database.DB.Where("is_merchant = ?", true).Find(&merchants).Error; err != nil {
		log.Printf("Failed to query merchants: %v", err)
		return
	}

	// 每月1日发放50积分
	now := time.Now()
	if now.Day() != 1 {
		return
	}

	for _, merchant := range merchants {
		newBalance := merchant.Credits + 50
		database.DB.Model(&merchant).Update("credits", newBalance)

		// 记录流水
		expiresAt := now.Add(90 * 24 * time.Hour)
		creditLog := models.CreditLog{
			UserID:      merchant.ID,
			Type:        models.CreditTypeMonthly,
			Amount:      50,
			Balance:     newBalance,
			Description: "月度积分发放",
			ExpiresAt:   &expiresAt,
		}
		database.DB.Create(&creditLog)
	}

	log.Printf("Granted monthly credits to %d merchants", len(merchants))
}

// CleanExpiredCredits 清理过期积分（可以手动调用或定时调用）
func CleanExpiredCredits() {
	// 查询过期的积分记录
	var expiredLogs []models.CreditLog
	database.DB.Where("expires_at < ? AND amount > 0", time.Now()).Find(&expiredLogs)

	for _, log := range expiredLogs {
		var user models.User
		if err := database.DB.First(&user, log.UserID).Error; err != nil {
			continue
		}

		// 扣除过期积分
		if user.Credits >= log.Amount {
			newBalance := user.Credits - log.Amount
			database.DB.Model(&user).Update("credits", newBalance)

			// 记录扣除流水
			expireLog := models.CreditLog{
				UserID:      user.ID,
				Type:        models.CreditTypeExpired,
				Amount:      -log.Amount,
				Balance:     newBalance,
				Description: "积分过期扣除",
				RelatedID:   log.ID,
			}
			database.DB.Create(&expireLog)
		}
	}

	log.Printf("Cleaned expired credits for %d records", len(expiredLogs))
}
