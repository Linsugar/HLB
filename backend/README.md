# 社区邻里交易小程序 - 后端API

基于 Go + Gin 框架的社区邻里交易平台后端服务。

## 技术栈

- Go 1.21+
- Gin Web Framework
- GORM (MySQL)
- JWT 认证
- Redis (可选)

## 项目结构

```
backend/
├── cmd/
│   └── main.go              # 程序入口
├── internal/
│   ├── config/              # 配置管理
│   ├── database/            # 数据库连接
│   ├── models/              # 数据模型
│   ├── handlers/            # 请求处理器
│   ├── middleware/          # 中间件
│   └── router/              # 路由配置
├── config/
│   └── config.yaml          # 配置文件
└── go.mod                   # 依赖管理
```

## 快速开始

### 1. 安装依赖

```bash
cd backend
go mod download
```

### 2. 配置数据库

创建MySQL数据库：

```sql
CREATE DATABASE community_marketplace CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 3. 修改配置文件

编辑 `config/config.yaml`，修改数据库连接信息和微信小程序配置。

### 4. 运行服务

```bash
go run cmd/main.go
```

服务将在 `http://localhost:8080` 启动。

## API文档

### 认证相关

#### 微信登录
```
POST /api/v1/auth/login
Content-Type: application/json

{
  "code": "微信登录code"
}

Response:
{
  "token": "JWT token",
  "user": {...},
  "is_admin": false
}
```

### 用户相关

#### 获取用户信息
```
GET /api/v1/user/info
Authorization: Bearer {token}
```

#### 更新用户资料
```
PUT /api/v1/user/profile
Authorization: Bearer {token}
Content-Type: application/json

{
  "nickname": "昵称",
  "phone": "手机号",
  "wechat_id": "微信号"
}
```

### 认证相关

#### 申请业主认证
```
POST /api/v1/verification/apply
Authorization: Bearer {token}
Content-Type: application/json

{
  "real_name": "真实姓名",
  "building_number": "3栋2单元",
  "phone": "13800138000",
  "nickname_screenshot": "截图URL"
}
```

### 文件上传

#### 获取上传配置
```
GET /api/v1/upload/config

Response:
{
  "image": {
    "max_size": 10485760,
    "allowed_types": ["image/jpeg", "image/png", "image/gif", "image/webp"],
    "max_count": 9
  },
  "video": {
    "max_size": 52428800,
    "allowed_types": ["video/mp4", "video/quicktime"]
  }
}
```

#### 上传单张图片
```
POST /api/v1/upload/image
Authorization: Bearer {token}
Content-Type: multipart/form-data

file: (binary)

Response:
{
  "url": "https://your-bucket.cos.ap-guangzhou.myqcloud.com/...",
  "filename": "image.jpg",
  "size": 123456
}
```

#### 上传视频
```
POST /api/v1/upload/video
Authorization: Bearer {token}
Content-Type: multipart/form-data

file: (binary)

Response:
{
  "url": "https://your-bucket.cos.ap-guangzhou.myqcloud.com/...",
  "filename": "video.mp4",
  "size": 1234567
}
```

#### 批量上传图片（最多9张）
```
POST /api/v1/upload/images
Authorization: Bearer {token}
Content-Type: multipart/form-data

files: (binary)
files: (binary)
...

Response:
{
  "uploaded": [
    {
      "url": "https://...",
      "filename": "image1.jpg",
      "size": 123456
    }
  ],
  "failed": [
    {
      "filename": "image2.jpg",
      "error": "文件过大"
    }
  ],
  "total": 2,
  "success": 1
}
```

#### 获取待认证列表
```
GET /api/v1/verification/pending
Authorization: Bearer {token}
```

#### 确认邻居认证
```
POST /api/v1/verification/confirm
Authorization: Bearer {token}
Content-Type: application/json

{
  "applicant_id": 1,
  "action": "confirm" // 或 "reject"
}
```

### 商品相关

#### 获取商品列表
```
GET /api/v1/products?category=fruit&page=1&page_size=20
Authorization: Bearer {token}
```

#### 获取商品详情
```
GET /api/v1/products/:id
Authorization: Bearer {token}
```

#### 创建商品（商家）
```
POST /api/v1/merchant/products
Authorization: Bearer {token}
Content-Type: application/json

{
  "title": "新鲜草莓",
  "description": "描述",
  "price": 25.00,
  "stock": 100,
  "category": "fruit",
  "delivery_info": "每天下午3点小区门口",
  "images": "[\"url1\", \"url2\"]"
}
```

### 订单相关

#### 创建意向单
```
POST /api/v1/orders
Authorization: Bearer {token}
Content-Type: application/json

{
  "product_id": 1,
  "quantity": 2,
  "buyer_name": "张三",
  "phone": "13800138000",
  "remark": "备注"
}
```

#### 获取我的订单（买家）
```
GET /api/v1/orders/my
Authorization: Bearer {token}
```

#### 获取商家订单
```
GET /api/v1/merchant/orders
Authorization: Bearer {token}
```

#### 商家接单
```
POST /api/v1/merchant/orders/:id/accept
Authorization: Bearer {token}
```

#### 买家确认收货
```
POST /api/v1/orders/:id/confirm
Authorization: Bearer {token}
```

#### 取消订单
```
POST /api/v1/orders/:id/cancel
Authorization: Bearer {token}
```

### 商家入驻

#### 申请成为商家
```
POST /api/v1/merchant/apply
Authorization: Bearer {token}
Content-Type: application/json

{
  "shop_name": "小明水果店",
  "business_type": "水果零售",
  "merchant_wechat": "xiaoming123",
  "contact_info": "13800138000"
}
```

#### 获取我的商家状态
```
GET /api/v1/merchant/status
Authorization: Bearer {token}

Response:
{
  "is_merchant": true,
  "shop_name": "小明水果店",
  "business_type": "水果零售",
  "merchant_wechat": "xiaoming123",
  "credits": 100,
  "credit_score": 100
}
```

### 公告管理

#### 获取公告列表
```
GET /api/v1/announcements?page=1&page_size=20
Authorization: Bearer {token}
```

#### 获取公告详情
```
GET /api/v1/announcements/:id
Authorization: Bearer {token}
```

#### 获取跑马灯公告
```
GET /api/v1/announcements/marquee
Authorization: Bearer {token}
```

#### 创建公告（管理员）
```
POST /api/v1/admin/announcements
Authorization: Bearer {token}
Content-Type: application/json

{
  "title": "停水通知",
  "summary": "明天上午停水",
  "content": "详细内容...",
  "cover_image": "图片URL",
  "contact": "物业电话：12345678",
  "show_in_marquee": true
}
```

#### 更新公告（管理员）
```
PUT /api/v1/admin/announcements/:id
Authorization: Bearer {token}
Content-Type: application/json
```

#### 删除公告（管理员）
```
DELETE /api/v1/admin/announcements/:id
Authorization: Bearer {token}
```

### 管理员功能（小程序内）

#### 获取管理后台统计数据
```
GET /api/v1/admin/dashboard
Authorization: Bearer {token}

Response:
{
  "total_users": 100,
  "verified_users": 80,
  "pending_verifications": 5,
  "total_merchants": 20,
  "pending_merchants": 3,
  "total_products": 50,
  "pending_products": 8,
  "total_orders": 200,
  "completed_orders": 150,
  "total_announcements": 10
}
```

#### 审核用户认证（管理员）
```
POST /api/v1/admin/verifications/:id/approve
Authorization: Bearer {token}
Content-Type: application/json

{
  "approved": true,
  "reject_reason": "信息不符"  // 拒绝时填写
}
```

#### 获取待审核商家列表（管理员）
```
GET /api/v1/admin/merchants/pending
Authorization: Bearer {token}
```

#### 审核商家申请（管理员）
```
POST /api/v1/admin/merchants/:id/approve
Authorization: Bearer {token}
Content-Type: application/json

{
  "approved": true,
  "reason": "不符合要求"  // 拒绝时填写
}
```

#### 获取待审核商品列表（管理员）
```
GET /api/v1/admin/products/pending
Authorization: Bearer {token}
```

#### 审核商品（管理员）
```
POST /api/v1/admin/products/:id/approve
Authorization: Bearer {token}
Content-Type: application/json

{
  "approved": true,
  "reject_reason": "商品描述不规范"  // 拒绝时填写
}
```

#### 强制下架商品（管理员）
```
POST /api/v1/admin/products/:id/offline
Authorization: Bearer {token}
```

#### 拉黑/解除拉黑用户（管理员）
```
POST /api/v1/admin/users/:id/blacklist
Authorization: Bearer {token}
Content-Type: application/json

{
  "blacklist": true,
  "reason": "恶意行为"
}
```

### 商品置顶

#### 获取置顶价格
```
GET /api/v1/merchant/top/pricing
Authorization: Bearer {token}

Response:
{
  "pricing": [
    {
      "duration": 1,
      "duration_text": "1小时",
      "credits": 10,
      "description": "商品在分类列表中置顶1小时"
    },
    {
      "duration": 24,
      "duration_text": "1天",
      "credits": 50,
      "description": "商品在分类列表中置顶24小时"
    }
  ]
}
```

#### 置顶商品
```
POST /api/v1/merchant/products/:id/top
Authorization: Bearer {token}
Content-Type: application/json

{
  "duration": 1  // 1小时或24小时
}

Response:
{
  "message": "置顶成功",
  "cost_credits": 10,
  "remaining_credits": 90,
  "expire_at": "2024-01-01T15:00:00Z",
  "duration_hours": 1
}
```

#### 取消置顶
```
DELETE /api/v1/merchant/products/:id/top
Authorization: Bearer {token}
```

## 商品分类

- `fruit` - 水果类
- `food` - 食物类
- `idle` - 闲置类
- `pet` - 宠物类
- `help` - 求助类

## 订单状态

- `pending` - 待接单
- `in_progress` - 进行中
- `completed` - 已完成
- `cancelled` - 已取消

## 认证状态

- `pending` - 待认证
- `reviewing` - 待审查（已获得3个确认）
- `approved` - 已认证
- `rejected` - 认证失败
- `suspicious` - 存疑

## 开发说明

### 添加新功能

1. 在 `internal/models/` 中定义数据模型
2. 在 `internal/handlers/` 中实现业务逻辑
3. 在 `internal/router/router.go` 中注册路由

### 数据库迁移

程序启动时会自动执行数据库迁移，创建所需的表结构。

## 部署

### 使用Docker部署

```bash
# 构建镜像
docker build -t community-marketplace-backend .

# 运行容器
docker run -d -p 8080:8080 \
  -v $(pwd)/config:/app/config \
  community-marketplace-backend
```

### 直接部署

```bash
# 编译
go build -o server cmd/main.go

# 运行
./server
```

## 许可证

MIT
