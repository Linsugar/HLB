# 社区邻里交易小程序

一个基于微信小程序的社区邻里交易平台，提供信息撮合服务，不参与资金交易。

## 项目简介

这是一个为封闭式社区打造的邻里交易平台，通过严格的业主实名认证和商家准入机制，建立安全、便捷的社区生活圈。平台采用纯信息撮合模式，买卖双方线下自行完成交易。

### 核心特色

- 🏘️ **邻居互助认证** - 独特的3个确认+24小时+管理员审核机制
- 🔒 **联系方式分阶段显示** - 3小时规则保护买卖双方
- 🎯 **商品置顶推广** - 简单高效的积分推广系统
- 📱 **小程序内管理** - 管理员在小程序内完成所有管理操作
- 💰 **积分激励体系** - 完善的积分获取和消耗机制
- 📦 **商品分类管理** - 水果、食物、闲置、宠物、求助5大分类

## 项目结构

```
.
├── backend/              # 后端服务（Go + Gin）
│   ├── cmd/             # 程序入口
│   ├── internal/        # 内部代码
│   │   ├── config/      # 配置管理
│   │   ├── database/    # 数据库
│   │   ├── handlers/    # 业务处理器
│   │   ├── middleware/  # 中间件
│   │   ├── models/      # 数据模型
│   │   ├── router/      # 路由
│   │   ├── services/    # 服务层
│   │   └── tasks/       # 定时任务
│   ├── config/          # 配置文件
│   └── README.md        # 后端文档
└── .kiro/
    └── specs/           # 需求文档
```

## 技术栈

### 后端
- **语言**: Go 1.21+
- **框架**: Gin Web Framework
- **数据库**: MySQL 8.0 + GORM
- **认证**: JWT
- **文件存储**: 腾讯云COS
- **配置管理**: Viper
- **部署**: Docker + Docker Compose

### 前端（待开发）
- 微信小程序原生开发 或 uni-app

## 快速开始

### 后端部署

详细文档请查看 [backend/QUICKSTART.md](backend/QUICKSTART.md)

#### 使用 Docker Compose（推荐）

```bash
cd backend
docker-compose up -d
```

#### 本地开发

```bash
cd backend

# 1. 复制配置文件
cp config/config.yaml.example config/config.yaml

# 2. 修改配置文件（数据库、微信、COS等）
vim config/config.yaml

# 3. 创建数据库
mysql -u root -p
CREATE DATABASE community_marketplace CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

# 4. 安装依赖
go mod download

# 5. 运行服务
go run cmd/main.go
```

服务将在 `http://localhost:8080` 启动。

## 核心功能

### ✅ 已实现功能

1. **用户认证系统**
   - 微信登录、JWT认证、用户资料管理

2. **业主认证系统**
   - 邻居互助认证（3个确认+24小时+管理员审核）

3. **商家入驻系统**
   - 已认证业主申请成为商家
   - 管理员审核通过后授予权限+100积分

4. **商品管理系统**
   - 5种分类、发布审核、上下架、浏览统计

5. **订单系统**
   - 意向单、联系方式分阶段显示、3小时取消规则

6. **积分系统**
   - 获取（注册、月度、交易、邀请）
   - 消耗（置顶）、90天过期

7. **商品置顶**
   - 1小时10积分、1天50积分、自动清理过期

8. **文件上传**
   - 腾讯云COS对接、图片（最多9张）、视频上传

9. **公告管理**
   - 发布、编辑、删除、跑马灯显示

10. **管理员功能（小程序内）**
    - 数据统计、用户认证审核、商家审核、商品审核
    - 公告管理、用户拉黑/解封、强制下架商品

### ⏳ 待实现功能

- 评价系统（模型已创建）
- 数据统计报表
- 微信小程序前端

## API文档

完整API文档请查看 [backend/README.md](backend/README.md)

### 主要接口

- 认证相关：`/api/v1/auth/*`
- 用户管理：`/api/v1/user/*`
- 文件上传：`/api/v1/upload/*`
- 业主认证：`/api/v1/verification/*`
- 商家入驻：`/api/v1/merchant/*`
- 商品管理：`/api/v1/products/*`
- 订单管理：`/api/v1/orders/*`
- 公告管理：`/api/v1/announcements/*`
- 管理员功能：`/api/v1/admin/*`

## 配置说明

### 必需配置

1. **数据库配置** - MySQL连接信息
2. **微信小程序配置** - AppID和AppSecret
3. **腾讯云COS配置** - 文件存储（参考 [backend/COS_SETUP.md](backend/COS_SETUP.md)）
4. **JWT密钥** - 用于token签名
5. **管理员OpenID** - 管理员身份识别

配置文件模板：`backend/config/config.yaml.example`

## 数据模型

- **User** - 用户表（含商家信息）
- **NeighborConfirmation** - 邻居确认记录
- **VerificationReview** - 认证审查记录
- **Product** - 商品表
- **IntentionOrder** - 意向单表
- **Review** - 评价表
- **Announcement** - 公告表
- **CreditLog** - 积分流水表

## 业务流程

### 用户认证流程

```
用户微信登录 → 申请业主认证 → 3个邻居确认 → 等待24小时 
→ 管理员未拒绝 → 自动通过 → 成为已认证业主
```

### 商家入驻流程

```
已认证业主 → 申请成为商家 → 填写店铺信息 → 管理员审核 
→ 审核通过 → 获得商家权限 + 100积分
```

### 商品发布流程

```
商家发布商品 → 管理员审核 → 审核通过 → 商品上架 
→ 用户浏览购买 → 商家接单 → 线下交易 → 确认收货 → 完成
```

### 订单联系方式显示规则

- **待接单（3小时内）**：商家看到买家手机号，买家看不到商家微信
- **待接单（超过3小时）**：买家看到商家微信号（用于协商取消）
- **进行中**：双方都能看到对方微信号
- **已完成**：订单完成，商家获得10积分

## 开发文档

- [后端完整文档](backend/README.md)
- [快速启动指南](backend/QUICKSTART.md)
- [腾讯云COS配置](backend/COS_SETUP.md)
- [完整功能清单](backend/FEATURES.md)
- [需求文档](.kiro/specs/community-marketplace/requirements.md)

## 部署

### Docker部署

```bash
cd backend
docker-compose up -d
```

### 生产环境部署

1. 修改配置文件中的数据库、微信、COS等配置
2. 设置 `server.mode` 为 `release`
3. 使用强密钥替换 `jwt.secret`
4. 配置管理员OpenID列表
5. 编译并运行

```bash
cd backend
go build -o server cmd/main.go
./server
```

## 安全建议

- ✅ 使用环境变量存储敏感配置
- ✅ 不要将 `config/config.yaml` 提交到代码仓库
- ✅ 定期更换JWT密钥
- ✅ 使用HTTPS协议
- ✅ 定期备份数据库
- ✅ 开启COS防盗链
- ✅ 监控异常访问

## 贡献指南

欢迎提交Issue和Pull Request！

## 许可证

MIT License

## 联系方式

如有问题，请提交Issue。

---

**注意**：本项目为MVP版本，使用个人微信小程序主体，不支持支付功能。如需完整功能，请升级为企业主体。
