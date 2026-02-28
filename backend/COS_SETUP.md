# 腾讯云COS配置指南

## 1. 创建COS存储桶

### 登录腾讯云控制台
1. 访问 https://console.cloud.tencent.com/cos
2. 点击"存储桶列表" -> "创建存储桶"

### 配置存储桶
- **名称**：例如 `community-marketplace-1234567890`
- **所属地域**：选择离你最近的地域，如 `广州(ap-guangzhou)`
- **访问权限**：选择"公有读私有写"（允许公开访问图片）
- **其他配置**：保持默认

## 2. 获取密钥信息

### 获取SecretId和SecretKey
1. 访问 https://console.cloud.tencent.com/cam/capi
2. 点击"新建密钥"
3. 记录下 `SecretId` 和 `SecretKey`

⚠️ **重要**：密钥信息非常重要，请妥善保管，不要泄露！

## 3. 配置跨域访问（CORS）

为了让小程序能够访问COS中的图片和视频，需要配置CORS。

1. 进入存储桶详情页
2. 点击"安全管理" -> "跨域访问CORS设置"
3. 点击"添加规则"，配置如下：

```
来源 Origin: *
操作 Methods: GET, HEAD
Allow-Headers: *
Expose-Headers: ETag
超时 Max-Age: 600
```

## 4. 更新配置文件

编辑 `config/config.yaml`：

```yaml
cos:
  secret_id: YOUR_TENCENT_CLOUD_SECRET_ID
  secret_key: YOUR_TENCENT_CLOUD_SECRET_KEY
  bucket_url: https://your-bucket-name.cos.ap-guangzhou.myqcloud.com
  region: ap-guangzhou
  bucket: your-bucket-name
  base_path: community-marketplace
```

### 配置说明

- `secret_id`: 腾讯云API密钥ID
- `secret_key`: 腾讯云API密钥Key
- `bucket_url`: 存储桶访问域名（在存储桶概览页可以看到）
- `region`: 存储桶所在地域
- `bucket`: 存储桶名称
- `base_path`: 文件在COS中的基础路径（可自定义）

## 5. 文件存储结构

上传的文件会按以下结构存储：

```
community-marketplace/
├── images/
│   ├── 2024/
│   │   ├── 01/
│   │   │   ├── 01/
│   │   │   │   ├── uuid1.jpg
│   │   │   │   ├── uuid2.png
│   │   │   │   └── ...
│   │   │   └── 02/
│   │   └── 02/
│   └── ...
└── videos/
    ├── 2024/
    │   ├── 01/
    │   │   ├── 01/
    │   │   │   ├── uuid1.mp4
    │   │   │   └── ...
    │   │   └── 02/
    │   └── 02/
    └── ...
```

## 6. 测试上传

### 使用curl测试

```bash
# 1. 先登录获取token
TOKEN=$(curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"code":"your_wechat_code"}' | jq -r '.token')

# 2. 上传图片
curl -X POST http://localhost:8080/api/v1/upload/image \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/path/to/image.jpg"

# 3. 上传视频
curl -X POST http://localhost:8080/api/v1/upload/video \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/path/to/video.mp4"

# 4. 批量上传图片
curl -X POST http://localhost:8080/api/v1/upload/images \
  -H "Authorization: Bearer $TOKEN" \
  -F "files=@/path/to/image1.jpg" \
  -F "files=@/path/to/image2.jpg"
```

## 7. 费用说明

### COS计费项
- **存储费用**：按实际存储量计费，约 0.118元/GB/月
- **流量费用**：外网下行流量 0.5元/GB
- **请求费用**：读请求 0.01元/万次，写请求 0.05元/万次

### 免费额度（新用户）
- 标准存储容量：50GB，6个月
- 外网下行流量：10GB，6个月
- 请求次数：100万次读请求，10万次写请求，6个月

### 成本优化建议
1. 开启CDN加速，降低流量费用
2. 定期清理无用文件
3. 使用图片压缩，减少存储和流量
4. 设置生命周期规则，自动删除过期文件

## 8. 安全建议

### 密钥安全
- ✅ 使用环境变量存储密钥
- ✅ 不要将密钥提交到代码仓库
- ✅ 定期更换密钥
- ✅ 使用子账号密钥，限制权限

### 访问控制
- ✅ 存储桶设置为"公有读私有写"
- ✅ 使用防盗链功能
- ✅ 开启日志记录
- ✅ 监控异常访问

### 内容安全
- ✅ 接入腾讯云内容审核服务
- ✅ 过滤违规图片和视频
- ✅ 设置文件大小限制
- ✅ 限制文件类型

## 9. 常见问题

### Q: 上传失败，提示"NoSuchBucket"
A: 检查bucket_url和bucket配置是否正确，确保存储桶已创建。

### Q: 图片上传成功但无法访问
A: 检查存储桶访问权限是否设置为"公有读"，检查CORS配置。

### Q: 上传速度慢
A: 选择离用户更近的地域，或开启CDN加速。

### Q: 如何删除已上传的文件
A: 目前后端已实现DeleteFile函数，可以在需要时调用。

## 10. 进阶配置

### 开启CDN加速
1. 在存储桶详情页点击"域名与传输管理"
2. 点击"默认CDN加速域名"后的"编辑"
3. 开启CDN加速
4. 更新配置文件中的bucket_url为CDN域名

### 图片处理
腾讯云COS支持实时图片处理，可以在URL后添加参数：

```
# 缩放图片
https://bucket.cos.region.myqcloud.com/image.jpg?imageMogr2/thumbnail/!50p

# 裁剪图片
https://bucket.cos.region.myqcloud.com/image.jpg?imageMogr2/crop/300x300

# 添加水印
https://bucket.cos.region.myqcloud.com/image.jpg?watermark/1/...
```

### 视频处理
可以接入腾讯云视频处理服务，实现视频转码、截图等功能。

## 参考文档

- [腾讯云COS官方文档](https://cloud.tencent.com/document/product/436)
- [COS Go SDK文档](https://cloud.tencent.com/document/product/436/31215)
- [COS定价说明](https://cloud.tencent.com/document/product/436/6239)
