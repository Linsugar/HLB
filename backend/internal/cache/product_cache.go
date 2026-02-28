package cache

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	ProductListPrefix  = "product:list:"     // 商品列表缓存
	ProductDetailPrefix = "product:detail:"  // 商品详情缓存
	HotProductsKey     = "product:hot"       // 热门商品缓存
	CacheDuration      = 5 * time.Minute     // 缓存5分钟
)

// SetProductList 缓存商品列表
func SetProductList(category string, page int, data interface{}) error {
	key := fmt.Sprintf("%s%s:%d", ProductListPrefix, category, page)
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return Set(key, jsonData, CacheDuration)
}

// GetProductList 获取商品列表缓存
func GetProductList(category string, page int) (string, error) {
	key := fmt.Sprintf("%s%s:%d", ProductListPrefix, category, page)
	return Get(key)
}

// DelProductListCache 删除商品列表缓存（商品变更时调用）
func DelProductListCache() error {
	keys, err := Keys(ProductListPrefix + "*")
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return Del(keys...)
	}
	return nil
}

// SetProductDetail 缓存商品详情
func SetProductDetail(productID uint, data interface{}) error {
	key := fmt.Sprintf("%s%d", ProductDetailPrefix, productID)
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return Set(key, jsonData, CacheDuration)
}

// GetProductDetail 获取商品详情缓存
func GetProductDetail(productID uint) (string, error) {
	key := fmt.Sprintf("%s%d", ProductDetailPrefix, productID)
	return Get(key)
}

// DelProductDetail 删除商品详情缓存
func DelProductDetail(productID uint) error {
	key := fmt.Sprintf("%s%d", ProductDetailPrefix, productID)
	return Del(key)
}

// IncrProductView 增加商品浏览量（用于统计热门商品）
func IncrProductView(productID uint) error {
	key := fmt.Sprintf("product:view:%d", productID)
	_, err := Incr(key)
	if err != nil {
		return err
	}
	// 设置7天过期
	return Expire(key, 7*24*time.Hour)
}
