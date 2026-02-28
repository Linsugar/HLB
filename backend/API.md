# 社区邻里交易小程序 API 文档

## 目录

- [1. 认证模块](#1-认证模块)
- [2. 用户模块](#2-用户模块)
- [3. 文件上传模块](#3-文件上传模块)
- [4. 业主认证模块](#4-业主认证模块)
- [5. 商家入驻模块](#5-商家入驻模块)
- [6. 商品管理模块](#6-商品管理模块)
- [7. 订单管理模块](#7-订单管理模块)
- [8. 商品置顶模块](#8-商品置顶模块)
- [9. 公告管理模块](#9-公告管理模块)
- [10. 管理员功能模块](#10-管理员功能模块)

---

## 基础信息

### 接口地址
```
开发环境: http://localhost:8080/api/v1
生产环境: https://your-domain.com/api/v1
```

### 认证方式
大部分接口需要在请求头中携带 JWT Token：
```
Authorization: Bearer <token>
```

### 响应格式
成功响应：
```json
{
  "data": {},
  "message": "操作成功"
}
```

错误响应：
```json
{
  "error": "错误信息"
}
```

---

## 1. 认证模块

### 1.1 微信登录

**接口路径**: `POST /auth/login`

**认证要求**: 无

**请求参数**:
```json
{
  "code": "微信登录凭证code"
}
```

**响应示例**:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "open_id": "oxxxxxx",
    "nickname": "用户昵称",
    "avatar_url": "头像URL",
    "phone": "手机号",
    "wechat_id": "微信号",
    "status": "pending",
    "is_merchant": false,
    "credits": 0,
    "created_at": "2024-01-01T00:00:00Z"
  },
  "is_admin": false
}
```

**使用场景**: 小程序启动时调用 `wx.login()` 获取 code，然后调用此接口完成登录，获取 token 后保存到本地存储，后续请求都需要携带此 token。

### 1.2 用户登出

**接口路径**: `POST /auth/logout`

**认证要求**: 需要登录

**请求参数**: 无

**响应示例**:
```json
{
  "message": "登出成功"
}
```

**使用场景**: 用户退出登录时调用，token 会被加入黑名单，无法再次使用。建议同时清除本地存储的 token。

---

## 2. 用户模块

### 2.1 获取用户信息

**接口路径**: `GET /user/info`

**认证要求**: 需要登录

**请求参数**: 无

**响应示例**:
```json
{
  "user": {
    "id": 1,
    "open_id": "oxxxxxx",
    "nickname": "用户昵称",
    "avatar_url": "头像URL",
    "phone": "13800138000",
    "wechat_id": "wxid_xxx",
    "real_name": "张三",
    "building_number": "1栋101",
    "status": "approved",
    "is_merchant": true,
    "shop_name": "水果店",
    "business_type": "水果零售",
    "merchant_wechat": "merchant_wx",
    "credits": 150,
    "credit_score": 100,
    "is_blacklisted": false
  },
  "is_admin": false
}
```

**使用场景**: 进入"我的"页面时调用，展示用户完整信息和状态。

### 2.2 更新用户资料

**接口路径**: `PUT /user/profile`

**认证要求**: 需要登录

**请求参数**:
```json
{
  "nickname": "新昵称",
  "avatar_url": "新头像URL",
  "phone": "13800138000",
  "wechat_id": "wxid_xxx"
}
```

**响应示例**:
```json
{
  "message": "更新成功"
}
```

**使用场景**: 用户编辑个人资料时调用，所有字段都是可选的，只传需要更新的字段。

---

## 3. 文件上传模块

### 3.1 获取上传配置

**接口路径**: `GET /upload/config`

**认证要求**: 无

**请求参数**: 无

**响应示例**:
```json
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

**使用场景**: 小程序启动时调用，获取文件上传限制配置，用于前端验证。

### 3.2 上传单张图片

**接口路径**: `POST /upload/image`

**认证要求**: 需要登录

**请求参数**: FormData
- `file`: 图片文件

**响应示例**:
```json
{
  "url": "https://your-cos-domain.com/images/2024/01/01/uuid.jpg",
  "filename": "image.jpg",
  "size": 102400
}
```

**使用场景**: 用户上传头像、商品主图等单张图片时使用。

### 3.3 批量上传图片

**接口路径**: `POST /upload/images`

**认证要求**: 需要登录

**请求参数**: FormData
- `files`: 多个图片文件（最多9张）

**响应示例**:
```json
{
  "uploaded": [
    {
      "url": "https://your-cos-domain.com/images/2024/01/01/uuid1.jpg",
      "filename": "image1.jpg",
      "size": 102400
    },
    {
      "url": "https://your-cos-domain.com/images/2024/01/01/uuid2.jpg",
      "filename": "image2.jpg",
      "size": 204800
    }
  ],
  "failed": [],
  "total": 2,
  "success": 2
}
```

**使用场景**: 发布商品时上传多张商品图片。

### 3.4 上传视频

**接口路径**: `POST /upload/video`

**认证要求**: 需要登录

**请求参数**: FormData
- `file`: 视频文件

**响应示例**:
```json
{
  "url": "https://your-cos-domain.com/videos/2024/01/01/uuid.mp4",
  "filename": "video.mp4",
  "size": 5242880
}
```

**使用场景**: 发布商品时上传商品视频。

---

## 4. 业主认证模块

### 4.1 申请业主认证

**接口路径**: `POST /verification/apply`

**认证要求**: 需要登录

**请求参数**:
```json
{
  "real_name": "张三",
  "building_number": "1栋101",
  "phone": "13800138000",
  "nickname_screenshot": "https://your-cos-domain.com/images/xxx.jpg"
}
```

**响应示例**:
```json
{
  "message": "认证申请已提交"
}
```

**使用场景**: 新用户首次使用时，填写真实姓名、楼栋号、手机号，并上传微信昵称截图后提交认证申请。

### 4.2 获取我的认证状态

**接口路径**: `GET /verification/status`

**认证要求**: 需要登录

**请求参数**: 无

**响应示例**:
```json
{
  "status": "reviewing",
  "confirmation_count": 3,
  "review_start_time": "2024-01-01T10:00:00Z",
  "auto_approve_time": "2024-01-02T10:00:00Z"
}
```

**字段说明**:
- `status`: 认证状态 (pending/reviewing/approved/rejected/suspicious)
- `confirmation_count`: 已获得的邻居确认数
- `review_start_time`: 进入24小时审查期的开始时间
- `auto_approve_time`: 自动通过的时间点

**使用场景**: 用户查看自己的认证进度。

### 4.3 获取待认证列表

**接口路径**: `GET /verification/pending`

**认证要求**: 需要登录且已认证

**请求参数**: 无

**响应示例**:
```json
[
  {
    "id": 2,
    "nickname": "新用户",
    "avatar_url": "头像URL",
    "real_name": "李四",
    "building_number": "2栋202",
    "phone": "13900139000",
    "nickname_screenshot": "截图URL",
    "status": "pending",
    "confirmation_count": 1,
    "review_start_time": null,
    "auto_approve_time": null,
    "created_at": "2024-01-01T00:00:00Z"
  }
]
```

**使用场景**: 已认证用户进入"邻居认证"页面，查看需要确认的新用户列表。

### 4.4 确认/拒绝邻居认证

**接口路径**: `POST /verification/confirm`

**认证要求**: 需要登录且已认证

**请求参数**:
```json
{
  "applicant_id": 2,
  "action": "confirm"
}
```

**字段说明**:
- `action`: "confirm" 确认 或 "reject" 拒绝

**响应示例**:
```json
{
  "message": "确认成功",
  "confirmation_count": 2
}
```

**使用场景**: 已认证用户确认或拒绝新用户的认证申请。拒绝会将用户标记为"存疑"状态，转管理员审核。

---

## 5. 商家入驻模块

### 5.1 申请成为商家

**接口路径**: `POST /merchant/apply`

**认证要求**: 需要登录且已认证

**请求参数**:
```json
{
  "shop_name": "张三水果店",
  "business_type": "水果零售",
  "merchant_wechat": "merchant_wx123",
  "contact_info": "联系方式备注"
}
```

**响应示例**:
```json
{
  "message": "商家申请已提交，等待管理员审核"
}
```

**使用场景**: 已认证用户想要发布商品时，需要先申请成为商家，填写店铺名称、经营类型、商家微信号等信息。

### 5.2 获取我的商家状态

**接口路径**: `GET /merchant/status`

**认证要求**: 需要登录且已认证

**请求参数**: 无

**响应示例**:
```json
{
  "is_merchant": true,
  "shop_name": "张三水果店",
  "business_type": "水果零售",
  "merchant_wechat": "merchant_wx123",
  "credits": 150,
  "credit_score": 100
}
```

**使用场景**: 查看商家申请状态和商家信息，展示积分余额。

---

## 6. 商品管理模块

### 6.1 创建商品

**接口路径**: `POST /merchant/products`

**认证要求**: 需要登录、已认证、且是商家

**请求参数**:
```json
{
  "title": "新鲜苹果",
  "description": "红富士苹果，新鲜采摘",
  "price": 5.5,
  "stock": 100,
  "category": "水果类",
  "delivery_info": "自提或配送",
  "images": "url1,url2,url3",
  "video": "video_url"
}
```

**字段说明**:
- `category`: 商品分类，可选值: "水果类"/"食物类"/"闲置类"/"宠物类"/"求助类"
- `images`: 多个图片URL用逗号分隔
- `video`: 可选，商品视频URL

**响应示例**:
```json
{
  "message": "商品已提交审核",
  "product": {
    "id": 1,
    "title": "新鲜苹果",
    "price": 5.5,
    "status": "pending",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

**使用场景**: 商家发布新商品，提交后需要等待管理员审核通过才能上架。

### 6.2 获取商品列表

**接口路径**: `GET /products`

**认证要求**: 需要登录且已认证

**请求参数** (Query):
- `category`: 商品分类，可选，不传或传"all"表示全部
- `page`: 页码，默认1
- `page_size`: 每页数量，默认20

**响应示例**:
```json
{
  "products": [
    {
      "id": 1,
      "title": "新鲜苹果",
      "description": "红富士苹果",
      "price": 5.5,
      "stock": 100,
      "category": "水果类",
      "images": "url1,url2",
      "video": "",
      "view_count": 50,
      "status": "approved",
      "merchant_id": 1,
      "merchant": {
        "id": 1,
        "nickname": "张三",
        "shop_name": "张三水果店"
      },
      "is_top_active": true,
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 100,
  "page": 1,
  "page_size": 20
}
```

**使用场景**: 首页商品列表，支持按分类筛选，置顶商品会排在前面。

### 6.3 获取商品详情

**接口路径**: `GET /products/:id`

**认证要求**: 需要登录且已认证

**请求参数**: 路径参数 `id` (商品ID)

**响应示例**:
```json
{
  "id": 1,
  "title": "新鲜苹果",
  "description": "红富士苹果，新鲜采摘",
  "price": 5.5,
  "stock": 100,
  "category": "水果类",
  "delivery_info": "自提或配送",
  "images": "url1,url2,url3",
  "video": "video_url",
  "view_count": 51,
  "status": "approved",
  "merchant_id": 1,
  "merchant": {
    "id": 1,
    "nickname": "张三",
    "avatar_url": "头像URL",
    "shop_name": "张三水果店",
    "business_type": "水果零售",
    "credit_score": 100
  },
  "created_at": "2024-01-01T00:00:00Z"
}
```

**使用场景**: 用户点击商品进入详情页，会自动增加浏览量。

### 6.4 获取我的商品列表

**接口路径**: `GET /merchant/products`

**认证要求**: 需要登录、已认证、且是商家

**请求参数**: 无

**响应示例**:
```json
[
  {
    "id": 1,
    "title": "新鲜苹果",
    "price": 5.5,
    "stock": 100,
    "category": "水果类",
    "status": "approved",
    "view_count": 50,
    "is_top": true,
    "top_expire_at": "2024-01-02T10:00:00Z",
    "created_at": "2024-01-01T00:00:00Z"
  }
]
```

**使用场景**: 商家管理自己的商品，查看商品状态、库存、置顶情况等。

### 6.5 更新商品

**接口路径**: `PUT /merchant/products/:id`

**认证要求**: 需要登录、已认证、且是商家

**请求参数**: 路径参数 `id` (商品ID)
```json
{
  "title": "更新后的标题",
  "description": "更新后的描述",
  "price": 6.0,
  "stock": 80,
  "category": "水果类",
  "delivery_info": "仅自提",
  "images": "new_url1,new_url2",
  "video": "new_video_url"
}
```

**响应示例**:
```json
{
  "message": "更新成功"
}
```

**使用场景**: 商家编辑商品信息，更新价格、库存、描述等。

### 6.6 上架/下架商品

**接口路径**: `POST /merchant/products/:id/toggle`

**认证要求**: 需要登录、已认证、且是商家

**请求参数**: 路径参数 `id` (商品ID)

**响应示例**:
```json
{
  "message": "操作成功",
  "status": "offline"
}
```

**使用场景**: 商家手动下架商品（如暂时缺货），或重新上架已下架的商品。注意：下架后重新上架不需要再次审核。

---

## 7. 订单管理模块

### 7.1 创建意向单

**接口路径**: `POST /orders`

**认证要求**: 需要登录且已认证

**请求参数**:
```json
{
  "product_id": 1,
  "quantity": 2,
  "buyer_name": "李四",
  "phone": "13900139000",
  "remark": "下午3点后送货"
}
```

**响应示例**:
```json
{
  "message": "订单已提交，等待商家接单",
  "order": {
    "id": 1,
    "buyer_id": 2,
    "buyer_name": "李四",
    "buyer_phone": "13900139000",
    "product_id": 1,
    "quantity": 2,
    "price": 5.5,
    "merchant_id": 1,
    "status": "pending",
    "created_at": "2024-01-01T10:00:00Z"
  }
}
```

**使用场景**: 买家在商品详情页点击"我要购买"，填写购买数量、姓名、电话、备注后提交订单。

### 7.2 获取我的订单（买家）

**接口路径**: `GET /orders/my`

**认证要求**: 需要登录且已认证

**请求参数**: 无

**响应示例**:
```json
[
  {
    "id": 1,
    "buyer_id": 2,
    "buyer_name": "李四",
    "buyer_phone": "13900139000",
    "buyer_wechat": "buyer_wx",
    "product_id": 1,
    "product": {
      "id": 1,
      "title": "新鲜苹果",
      "images": "url1,url2"
    },
    "quantity": 2,
    "price": 5.5,
    "merchant_id": 1,
    "merchant": {
      "id": 1,
      "nickname": "张三",
      "shop_name": "张三水果店"
    },
    "merchant_wechat": "merchant_wx",
    "status": "in_progress",
    "show_merchant_wechat": true,
    "can_cancel": false,
    "accepted_at": "2024-01-01T10:30:00Z",
    "created_at": "2024-01-01T10:00:00Z"
  }
]
```

**字段说明**:
- `show_merchant_wechat`: 是否显示商家微信（商家接单后才显示）
- `can_cancel`: 买家是否可以取消（3小时内且待接单状态）

**使用场景**: 买家查看自己的订单列表和状态。

### 7.3 获取商家订单

**接口路径**: `GET /merchant/orders`

**认证要求**: 需要登录、已认证、且是商家

**请求参数**: 无

**响应示例**:
```json
[
  {
    "id": 1,
    "buyer_id": 2,
    "buyer_name": "李四",
    "buyer_phone": "13900139000",
    "buyer_wechat": "buyer_wx",
    "buyer": {
      "id": 2,
      "nickname": "李四",
      "avatar_url": "头像URL"
    },
    "product_id": 1,
    "product": {
      "id": 1,
      "title": "新鲜苹果"
    },
    "quantity": 2,
    "price": 5.5,
    "remark": "下午3点后送货",
    "status": "pending",
    "created_at": "2024-01-01T10:00:00Z"
  }
]
```

**使用场景**: 商家查看收到的订单，包括待接单、进行中、已完成、已取消的所有订单。

### 7.4 商家接单

**接口路径**: `POST /merchant/orders/:id/accept`

**认证要求**: 需要登录、已认证、且是商家

**请求参数**: 路径参数 `id` (订单ID)

**响应示例**:
```json
{
  "message": "接单成功",
  "buyer_wechat": "buyer_wx"
}
```

**使用场景**: 商家接受买家的订单，接单后买家可以看到商家微信号，双方可以通过微信联系交易细节。

### 7.5 买家确认收货

**接口路径**: `POST /orders/:id/confirm`

**认证要求**: 需要登录且已认证

**请求参数**: 路径参数 `id` (订单ID)

**响应示例**:
```json
{
  "message": "确认收货成功",
  "merchant_wechat": "merchant_wx"
}
```

**使用场景**: 买家收到商品后确认收货，订单完成，商家获得10积分奖励。

### 7.6 取消订单

**接口路径**: `POST /orders/:id/cancel`

**认证要求**: 需要登录且已认证

**请求参数**: 路径参数 `id` (订单ID)

**响应示例**:
```json
{
  "message": "订单已取消"
}
```

**使用场景**: 
- 买家：只能在订单创建3小时内且待接单状态下取消
- 商家：可以随时取消待接单或进行中的订单

---

## 8. 商品置顶模块

### 8.1 获取置顶价格

**接口路径**: `GET /merchant/top/pricing`

**认证要求**: 需要登录、已认证、且是商家

**请求参数**: 无

**响应示例**:
```json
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

**使用场景**: 商家查看置顶功能的价格表。

### 8.2 置顶商品

**接口路径**: `POST /merchant/products/:id/top`

**认证要求**: 需要登录、已认证、且是商家

**请求参数**: 路径参数 `id` (商品ID)
```json
{
  "duration": 1
}
```

**字段说明**:
- `duration`: 置顶时长，只能是 1（1小时）或 24（24小时）

**响应示例**:
```json
{
  "message": "置顶成功",
  "cost_credits": 10,
  "remaining_credits": 140,
  "expire_at": "2024-01-01T11:00:00Z",
  "duration_hours": 1
}
```

**使用场景**: 商家消耗积分将商品置顶，置顶后商品会在对应分类列表中排在最前面。

### 8.3 取消置顶

**接口路径**: `DELETE /merchant/products/:id/top`

**认证要求**: 需要登录、已认证、且是商家

**请求参数**: 路径参数 `id` (商品ID)

**响应示例**:
```json
{
  "message": "已取消置顶"
}
```

**使用场景**: 商家手动取消商品置顶，注意：已消耗的积分不会退还。

---

## 9. 公告管理模块

### 9.1 获取公告列表

**接口路径**: `GET /announcements`

**认证要求**: 需要登录且已认证

**请求参数** (Query):
- `page`: 页码，默认1
- `page_size`: 每页数量，默认20

**响应示例**:
```json
{
  "announcements": [
    {
      "id": 1,
      "title": "社区活动通知",
      "summary": "本周六举办社区活动",
      "content": "详细内容...",
      "cover_image": "封面图URL",
      "contact": "联系方式",
      "show_in_marquee": true,
      "is_published": true,
      "published_by": 1,
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 10,
  "page": 1,
  "page_size": 20
}
```

**使用场景**: 首页展示公告列表，用户可以浏览社区公告。

### 9.2 获取公告详情

**接口路径**: `GET /announcements/:id`

**认证要求**: 需要登录且已认证

**请求参数**: 路径参数 `id` (公告ID)

**响应示例**:
```json
{
  "id": 1,
  "title": "社区活动通知",
  "summary": "本周六举办社区活动",
  "content": "详细内容...",
  "cover_image": "封面图URL",
  "contact": "联系方式",
  "show_in_marquee": true,
  "is_published": true,
  "published_by": 1,
  "publisher": {
    "id": 1,
    "nickname": "管理员",
    "avatar_url": "头像URL"
  },
  "created_at": "2024-01-01T00:00:00Z"
}
```

**使用场景**: 用户点击公告查看详细内容。

### 9.3 获取跑马灯公告

**接口路径**: `GET /announcements/marquee`

**认证要求**: 需要登录且已认证

**请求参数**: 无

**响应示例**:
```json
[
  {
    "id": 1,
    "title": "重要通知",
    "summary": "简短摘要",
    "created_at": "2024-01-01T00:00:00Z"
  }
]
```

**使用场景**: 首页顶部跑马灯展示重要公告，最多显示10条。

### 9.4 创建公告（管理员）

**接口路径**: `POST /admin/announcements`

**认证要求**: 需要登录且是管理员

**请求参数**:
```json
{
  "title": "公告标题",
  "summary": "公告摘要",
  "content": "公告详细内容",
  "cover_image": "封面图URL",
  "contact": "联系方式",
  "show_in_marquee": true
}
```

**响应示例**:
```json
{
  "message": "公告发布成功",
  "announcement": {
    "id": 1,
    "title": "公告标题",
    "is_published": true,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

**使用场景**: 管理员在小程序内发布社区公告。

### 9.5 更新公告（管理员）

**接口路径**: `PUT /admin/announcements/:id`

**认证要求**: 需要登录且是管理员

**请求参数**: 路径参数 `id` (公告ID)
```json
{
  "title": "更新后的标题",
  "summary": "更新后的摘要",
  "content": "更新后的内容",
  "cover_image": "新封面图URL",
  "contact": "新联系方式",
  "show_in_marquee": false
}
```

**响应示例**:
```json
{
  "message": "更新成功"
}
```

**使用场景**: 管理员编辑已发布的公告。

### 9.6 删除公告（管理员）

**接口路径**: `DELETE /admin/announcements/:id`

**认证要求**: 需要登录且是管理员

**请求参数**: 路径参数 `id` (公告ID)

**响应示例**:
```json
{
  "message": "删除成功"
}
```

**使用场景**: 管理员删除过期或错误的公告。

---

## 10. 管理员功能模块

### 10.1 获取管理后台统计数据

**接口路径**: `GET /admin/dashboard`

**认证要求**: 需要登录且是管理员

**请求参数**: 无

**响应示例**:
```json
{
  "total_users": 500,
  "verified_users": 450,
  "pending_verifications": 10,
  "total_merchants": 50,
  "pending_merchants": 5,
  "total_products": 200,
  "pending_products": 8,
  "total_orders": 1000,
  "completed_orders": 800,
  "total_announcements": 20
}
```

**使用场景**: 管理员进入管理页面时查看平台整体数据统计。

### 10.2 审核用户认证

**接口路径**: `POST /admin/verifications/:id/approve`

**认证要求**: 需要登录且是管理员

**请求参数**: 路径参数 `id` (用户ID)
```json
{
  "approved": true,
  "reject_reason": "拒绝原因（拒绝时填写）"
}
```

**响应示例**:
```json
{
  "message": "审核通过"
}
```

**使用场景**: 管理员审核用户的业主认证申请，特别是被标记为"存疑"的用户，或24小时倒计时期间需要人工干预的情况。

### 10.3 获取待审核商家列表

**接口路径**: `GET /admin/merchants/pending`

**认证要求**: 需要登录且是管理员

**请求参数**: 无

**响应示例**:
```json
[
  {
    "id": 2,
    "nickname": "张三",
    "real_name": "张三",
    "phone": "13800138000",
    "shop_name": "张三水果店",
    "business_type": "水果零售",
    "merchant_wechat": "merchant_wx",
    "is_merchant": false,
    "updated_at": "2024-01-01T10:00:00Z"
  }
]
```

**使用场景**: 管理员查看待审核的商家申请列表。

### 10.4 审核商家申请

**接口路径**: `POST /admin/merchants/:id/approve`

**认证要求**: 需要登录且是管理员

**请求参数**: 路径参数 `id` (用户ID)
```json
{
  "approved": true,
  "reason": "拒绝原因（拒绝时填写）"
}
```

**响应示例**:
```json
{
  "message": "审核通过，商家权限已开通"
}
```

**使用场景**: 管理员审核商家入驻申请，通过后用户获得商家权限并获得100初始积分。

### 10.5 获取待审核商品列表

**接口路径**: `GET /admin/products/pending`

**认证要求**: 需要登录且是管理员

**请求参数**: 无

**响应示例**:
```json
[
  {
    "id": 1,
    "title": "新鲜苹果",
    "description": "红富士苹果",
    "price": 5.5,
    "stock": 100,
    "category": "水果类",
    "images": "url1,url2",
    "status": "pending",
    "merchant_id": 2,
    "merchant": {
      "id": 2,
      "nickname": "张三",
      "shop_name": "张三水果店"
    },
    "created_at": "2024-01-01T10:00:00Z"
  }
]
```

**使用场景**: 管理员查看待审核的商品列表。

### 10.6 审核商品

**接口路径**: `POST /admin/products/:id/approve`

**认证要求**: 需要登录且是管理员

**请求参数**: 路径参数 `id` (商品ID)
```json
{
  "approved": true,
  "reject_reason": "拒绝原因（拒绝时填写）"
}
```

**响应示例**:
```json
{
  "message": "审核通过，商品已上架"
}
```

**使用场景**: 管理员审核商家发布的商品，通过后商品自动上架。

### 10.7 强制下架商品

**接口路径**: `POST /admin/products/:id/offline`

**认证要求**: 需要登录且是管理员

**请求参数**: 路径参数 `id` (商品ID)

**响应示例**:
```json
{
  "message": "商品已强制下架"
}
```

**使用场景**: 管理员发现违规商品时强制下架。

### 10.8 拉黑/解除拉黑用户

**接口路径**: `POST /admin/users/:id/blacklist`

**认证要求**: 需要登录且是管理员

**请求参数**: 路径参数 `id` (用户ID)
```json
{
  "blacklist": true,
  "reason": "违规原因"
}
```

**响应示例**:
```json
{
  "message": "用户已拉黑",
  "reason": "违规原因"
}
```

**使用场景**: 管理员对违规用户进行拉黑处理，拉黑后用户无法使用平台功能。

---

## 附录

### A. 数据状态说明

#### 用户认证状态 (status)
- `pending`: 待认证（刚提交申请）
- `reviewing`: 审查中（已获得3个确认，进入24小时倒计时）
- `approved`: 已认证
- `rejected`: 已拒绝
- `suspicious`: 存疑（被邻居拒绝）

#### 商品状态 (status)
- `pending`: 待审核
- `approved`: 已上架
- `rejected`: 已拒绝
- `offline`: 已下架

#### 订单状态 (status)
- `pending`: 待接单
- `in_progress`: 进行中（商家已接单）
- `completed`: 已完成
- `cancelled`: 已取消

### B. 商品分类
- `水果类`: 水果相关商品
- `食物类`: 食品相关商品
- `闲置类`: 二手闲置物品
- `宠物类`: 宠物相关
- `求助类`: 求助信息

### C. 积分规则
- 商家注册奖励: 100积分
- 完成交易奖励: 10积分
- 商品置顶消耗: 1小时10积分，24小时50积分
- 积分有效期: 90天

### D. 错误码说明
- `400`: 请求参数错误
- `401`: 未登录或token无效
- `403`: 无权限访问
- `404`: 资源不存在
- `500`: 服务器内部错误

---

## 开发建议

1. 所有接口调用前先检查 token 是否存在和有效
2. 文件上传前先调用 `/upload/config` 获取限制配置
3. 用户状态变更（认证、商家申请）后需要重新获取用户信息
4. 商品列表建议实现下拉刷新和上拉加载更多
5. 订单状态变更后建议刷新订单列表
6. 管理员功能建议单独做一个管理页面入口
7. 建议在本地缓存用户信息和 token，减少接口调用
8. 图片上传建议先压缩再上传，提升用户体验
9. 敏感操作（取消订单、拉黑用户等）建议二次确认
10. 建议实现全局错误处理，统一处理 401、403 等错误

---

**文档版本**: v1.0  
**最后更新**: 2024-01-01  
**维护者**: 后端开发团队
