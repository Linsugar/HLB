package services

import (
	"community-marketplace/internal/config"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/tencentyun/cos-go-sdk-v5"
)

var cosClient *cos.Client

// InitCOS 初始化COS客户端
func InitCOS() error {
	u, err := url.Parse(config.AppConfig.COS.BucketURL)
	if err != nil {
		return fmt.Errorf("invalid bucket URL: %w", err)
	}

	b := &cos.BaseURL{BucketURL: u}
	cosClient = cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  config.AppConfig.COS.SecretID,
			SecretKey: config.AppConfig.COS.SecretKey,
		},
	})

	return nil
}

// UploadFile 上传文件到COS
func UploadFile(file io.Reader, filename string, contentType string, folder string) (string, error) {
	if cosClient == nil {
		return "", fmt.Errorf("COS client not initialized")
	}

	// 生成唯一文件名
	ext := path.Ext(filename)
	uniqueFilename := fmt.Sprintf("%s%s", uuid.New().String(), ext)

	// 构建COS路径
	cosPath := path.Join(config.AppConfig.COS.BasePath, folder, time.Now().Format("2006/01/02"), uniqueFilename)

	// 上传文件
	_, err := cosClient.Object.Put(context.Background(), cosPath, file, &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType: contentType,
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	// 返回完整URL
	fileURL := fmt.Sprintf("%s/%s", config.AppConfig.COS.BucketURL, cosPath)
	return fileURL, nil
}

// DeleteFile 从COS删除文件
func DeleteFile(fileURL string) error {
	if cosClient == nil {
		return fmt.Errorf("COS client not initialized")
	}

	// 从URL中提取COS路径
	u, err := url.Parse(fileURL)
	if err != nil {
		return fmt.Errorf("invalid file URL: %w", err)
	}

	cosPath := strings.TrimPrefix(u.Path, "/")

	// 删除文件
	_, err = cosClient.Object.Delete(context.Background(), cosPath)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// ValidateImageType 验证图片类型
func ValidateImageType(contentType string) bool {
	for _, allowedType := range config.AppConfig.Upload.AllowedImageTypes {
		if contentType == allowedType {
			return true
		}
	}
	return false
}

// ValidateVideoType 验证视频类型
func ValidateVideoType(contentType string) bool {
	for _, allowedType := range config.AppConfig.Upload.AllowedVideoTypes {
		if contentType == allowedType {
			return true
		}
	}
	return false
}
