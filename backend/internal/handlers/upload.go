package handlers

import (
	"community-marketplace/internal/config"
	"community-marketplace/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UploadImage 上传图片
func UploadImage(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择文件"})
		return
	}
	defer file.Close()

	// 验证文件大小
	if header.Size > config.AppConfig.Upload.MaxSize {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":    "文件过大",
			"max_size": config.AppConfig.Upload.MaxSize,
		})
		return
	}

	// 验证文件类型
	contentType := header.Header.Get("Content-Type")
	if !services.ValidateImageType(contentType) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":         "不支持的图片格式",
			"allowed_types": config.AppConfig.Upload.AllowedImageTypes,
		})
		return
	}

	// 上传到COS
	fileURL, err := services.UploadFile(file, header.Filename, contentType, "images")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "上传失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url":      fileURL,
		"filename": header.Filename,
		"size":     header.Size,
	})
}

// UploadVideo 上传视频
func UploadVideo(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择文件"})
		return
	}
	defer file.Close()

	// 验证文件大小
	if header.Size > config.AppConfig.Upload.MaxVideoSize {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":    "视频文件过大",
			"max_size": config.AppConfig.Upload.MaxVideoSize,
		})
		return
	}

	// 验证文件类型
	contentType := header.Header.Get("Content-Type")
	if !services.ValidateVideoType(contentType) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":         "不支持的视频格式",
			"allowed_types": config.AppConfig.Upload.AllowedVideoTypes,
		})
		return
	}

	// 上传到COS
	fileURL, err := services.UploadFile(file, header.Filename, contentType, "videos")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "上传失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url":      fileURL,
		"filename": header.Filename,
		"size":     header.Size,
	})
}

// UploadMultipleImages 批量上传图片
func UploadMultipleImages(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择文件"})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择文件"})
		return
	}

	// 验证文件数量
	if len(files) > config.AppConfig.Upload.MaxImages {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":      "图片数量超过限制",
			"max_images": config.AppConfig.Upload.MaxImages,
		})
		return
	}

	var uploadedFiles []map[string]interface{}
	var failedFiles []map[string]string

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			failedFiles = append(failedFiles, map[string]string{
				"filename": fileHeader.Filename,
				"error":    "打开文件失败",
			})
			continue
		}

		// 验证文件大小
		if fileHeader.Size > config.AppConfig.Upload.MaxSize {
			file.Close()
			failedFiles = append(failedFiles, map[string]string{
				"filename": fileHeader.Filename,
				"error":    "文件过大",
			})
			continue
		}

		// 验证文件类型
		contentType := fileHeader.Header.Get("Content-Type")
		if !services.ValidateImageType(contentType) {
			file.Close()
			failedFiles = append(failedFiles, map[string]string{
				"filename": fileHeader.Filename,
				"error":    "不支持的图片格式",
			})
			continue
		}

		// 上传到COS
		fileURL, err := services.UploadFile(file, fileHeader.Filename, contentType, "images")
		file.Close()

		if err != nil {
			failedFiles = append(failedFiles, map[string]string{
				"filename": fileHeader.Filename,
				"error":    "上传失败",
			})
			continue
		}

		uploadedFiles = append(uploadedFiles, map[string]interface{}{
			"url":      fileURL,
			"filename": fileHeader.Filename,
			"size":     fileHeader.Size,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"uploaded": uploadedFiles,
		"failed":   failedFiles,
		"total":    len(files),
		"success":  len(uploadedFiles),
	})
}

// GetUploadConfig 获取上传配置
func GetUploadConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"image": gin.H{
			"max_size":      config.AppConfig.Upload.MaxSize,
			"allowed_types": config.AppConfig.Upload.AllowedImageTypes,
			"max_count":     config.AppConfig.Upload.MaxImages,
		},
		"video": gin.H{
			"max_size":      config.AppConfig.Upload.MaxVideoSize,
			"allowed_types": config.AppConfig.Upload.AllowedVideoTypes,
		},
	})
}
