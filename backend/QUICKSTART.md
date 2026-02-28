# 快速启动指南

## 方式一：使用 Docker Compose（推荐）

这是最简单的方式，会自动启动 MySQL、Redis 和后端服务。

```bash
cd backend

# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f backend

# 停止服务
docker-compose down
```

服务将在 `http://localhost:8080` 启动。

## 方式二：本地开发

### 1. 安装依赖

确保已安装：
- Go 1.21+
- MySQL 8.0+
- Redis (可选)

### 2. 创建数据库

```sql
CREATE DATABASE community_marketplace CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 3. 配置文件

编辑 `config/config.yaml`：

```yaml
database:
  host: localhost
  port: 3306
  username: root
  password: your_password  # 修改为你的密码
  dbname: community_marketplace

wechat:
  app_id: your_wechat_app_id      # 修改为你的小程序AppID
  app_secret: your_wechat_app_secret  # 修改为你的小程序AppSecret

cos:
  secret_id: your_tencent_cloud_secret_id      # 腾讯云密钥ID
  secret_key: your_tencent_cloud_secret_key    # 腾讯云密钥Key
  bucket_url: https://your-bucket.cos.ap-guangzhou.myqcloud.com
  region: ap-guangzhou
  bucket: your-bucket-name
  base_path: community-marketplace

admin:
  openids:
    - your_admin_openid  # 修改为管理员的OpenID
```

**重要**：请参考 `COS_SETUP.md` 配置腾讯云COS存储。
### 4. 安装Go依赖

```bash
go mod download
```

### 5. 运行服务

```bash
# 方式1：直接运行
go run cmd/main.go

# 方式2：使用Makefile
make run

# 方式3：编译后运行
make build
./bin/server
```

## 测试API

### 健康检查

```bash
curl http://localhost:8080/health
```

应该返回：
```json
{"status":"ok"}
```

### 测试微信登录（需要真实的微信code）

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"code":"your_wechat_code"}'
```

## 常见问题

### 1. 数据库连接失败

检查：
- MySQL是否已启动
- 配置文件中的数据库密码是否正确
- 数据库是否已创建

### 2. 端口被占用

修改 `config/config.yaml` 中的端口：
```yaml
server:
  port: 8081  # 改为其他端口
```

### 3. 微信登录失败

确保：
- 已在微信公众平台配置小程序
- AppID 和 AppSecret 正确
- 使用真实的微信登录code（从小程序端获取）

## 开发工具推荐

### API测试工具
- Postman
- Insomnia
- curl

### 数据库管理工具
- MySQL Workbench
- DBeaver
- Navicat

### Go开发工具
- VS Code + Go插件
- GoLand
- Vim + vim-go

## 下一步

1. 配置微信小程序AppID和AppSecret
2. 添加管理员OpenID到配置文件
3. 开发前端小程序
4. 实现文件上传功能
5. 添加定时任务（自动认证、积分过期等）

## 项目结构说明

```
backend/
├── cmd/main.go              # 程序入口
├── internal/
│   ├── config/              # 配置管理
│   │   └── config.go
│   ├── database/            # 数据库
│   │   └── database.go
│   ├── models/              # 数据模型
│   │   ├── user.go          # 用户模型
│   │   ├── product.go       # 商品模型
│   │   ├── order.go         # 订单模型
│   │   ├── review.go        # 评价模型
│   │   ├── announcement.go  # 公告模型
│   │   └── credit.go        # 积分模型
│   ├── handlers/            # 业务逻辑
│   │   ├── auth.go          # 认证相关
│   │   ├── verification.go  # 用户认证
│   │   ├── product.go       # 商品管理
│   │   └── order.go         # 订单管理
│   ├── middleware/          # 中间件
│   │   └── auth.go          # JWT认证
│   └── router/              # 路由
│       └── router.go
├── config/
│   └── config.yaml          # 配置文件
├── go.mod                   # 依赖管理
├── Makefile                 # 构建脚本
├── Dockerfile               # Docker镜像
└── docker-compose.yml       # Docker编排
```

## 已实现的功能

✅ 用户认证系统
- 微信登录
- JWT认证
- 用户资料管理

✅ 业主认证系统
- 邻居互助认证（3个确认+24小时）
- 管理员审核
- 认证状态管理

✅ 商家入驻系统
- 已认证业主申请成为商家
- 填写店铺信息（店铺名称、经营类目、商家微信号）
- 管理员审核通过后授予商家权限
- 初始化100积分

✅ 商品管理
- 商品发布（需审核）
- 商品分类（5种）
- 商品上架/下架
- 商品浏览

✅ 订单系统
- 意向单创建
- 商家接单
- 买家确认收货
- 订单取消（3小时规则）
- 联系方式分阶段显示

✅ 积分系统
- 积分获取（注册、月度、交易）
- 积分流水记录
- 90天过期机制

✅ 商品置顶
- 消耗积分置顶商品
- 置顶1小时（10积分）
- 置顶1天（50积分）
- 置顶商品在分类列表中排在最前面
- 自动清理过期置顶

✅ 公告管理
- 管理员发布公告
- 公告列表和详情
- 跑马灯公告
- 公告编辑和删除

✅ 管理员功能（小程序内）
- 数据统计面板
- 用户认证审核
- 商家申请审核
- 商品审核
- 公告管理
- 用户拉黑/解封
- 强制下架商品

✅ 定时任务
- 自动清理过期置顶
- 月度积分发放

✅ 文件上传
- 腾讯云COS对接
- 图片上传（支持批量，最多9张）
- 视频上传
- 文件类型和大小验证
- 自动生成唯一文件名
- 按日期分类存储

## 待实现的功能

⏳ 评价系统
⏳ 数据统计报表

## 文件上传功能说明

### 支持的文件类型

**图片**
- JPEG (.jpg, .jpeg)
- PNG (.png)
- GIF (.gif)
- WebP (.webp)
- 单张最大：10MB
- 批量上传：最多9张

**视频**
- MP4 (.mp4)
- QuickTime (.mov)
- 最大：50MB

### 上传接口

1. **单张图片上传**
   ```bash
   POST /api/v1/upload/image
   ```

2. **视频上传**
   ```bash
   POST /api/v1/upload/video
   ```

3. **批量图片上传**
   ```bash
   POST /api/v1/upload/images
   ```

### 文件存储结构

```
COS存储桶/
└── community-marketplace/
    ├── images/
    │   └── 2024/01/01/
    │       ├── uuid1.jpg
    │       └── uuid2.png
    └── videos/
        └── 2024/01/01/
            └── uuid1.mp4
```

### 配置COS

请参考 `COS_SETUP.md` 文档配置腾讯云COS：
1. 创建COS存储桶
2. 获取SecretId和SecretKey
3. 配置CORS跨域
4. 更新config.yaml配置文件

## 商品置顶功能说明

### 置顶价格
- 置顶1小时：消耗10积分
- 置顶1天（24小时）：消耗50积分

### 置顶效果
- 置顶的商品会在对应分类列表中排在最前面
- 多个置顶商品按创建时间倒序排列
- 置顶过期后自动恢复普通排序

### 使用流程
1. 商家查看置顶价格：`GET /api/v1/merchant/top/pricing`
2. 选择置顶时长并支付积分：`POST /api/v1/merchant/products/:id/top`
3. 商品立即在列表中置顶显示
4. 可随时取消置顶：`DELETE /api/v1/merchant/products/:id/top`（不退还积分）

### 注意事项
- 只有已上架的商品才能置顶
- 积分不足时无法置顶
- 置顶过期后系统自动清理（每5分钟检查一次）
- 取消置顶不退还已消耗的积分

## 技术支持

如有问题，请查看：
- README.md - 完整文档
- API文档 - 接口说明
- 代码注释 - 实现细节
