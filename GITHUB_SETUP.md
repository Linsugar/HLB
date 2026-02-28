# GitHub 提交指南

## 方式一：使用自动化脚本（推荐）

### Windows系统

双击运行 `git-init.bat` 或在命令行中执行：

```cmd
git-init.bat
```

### Linux/Mac系统

```bash
chmod +x git-init.sh
./git-init.sh
```

脚本会自动完成：
1. 初始化Git仓库
2. 添加所有文件到暂存区
3. 创建初始提交

## 方式二：手动操作

### 1. 初始化Git仓库

```bash
git init
```

### 2. 添加文件

```bash
git add .
```

### 3. 查看状态（可选）

```bash
git status
```

确认 `config/config.yaml` 没有被添加（已在.gitignore中）

### 4. 提交代码

```bash
git commit -m "feat: 初始提交 - 社区邻里交易小程序后端完整实现

✨ 功能特性:
- 用户认证系统（微信登录、JWT认证）
- 业主认证系统（邻居互助认证机制）
- 商家入驻系统（申请审核流程）
- 商品管理系统（5种分类、发布审核）
- 订单系统（意向单、联系方式分阶段显示）
- 积分系统（获取、消耗、过期机制）
- 商品置顶功能（积分推广）
- 文件上传系统（腾讯云COS）
- 公告管理系统
- 管理员功能（小程序内管理）
- 定时任务（自动清理、积分发放）

🛠️ 技术栈:
- Go 1.21 + Gin
- MySQL 8.0 + GORM
- JWT认证
- 腾讯云COS
- Docker + Docker Compose

📊 统计:
- 40个API接口
- 8个数据模型
- 10大功能模块
- 完整的权限控制体系"
```

## 关联GitHub远程仓库

### 1. 在GitHub上创建新仓库

1. 访问 https://github.com/new
2. 填写仓库名称，例如：`community-marketplace`
3. 选择 Public 或 Private
4. **不要**勾选 "Initialize this repository with a README"
5. 点击 "Create repository"

### 2. 关联远程仓库

```bash
git remote add origin https://github.com/你的用户名/你的仓库名.git
```

例如：
```bash
git remote add origin https://github.com/zhangsan/community-marketplace.git
```

### 3. 设置主分支名称

```bash
git branch -M main
```

### 4. 推送到GitHub

```bash
git push -u origin main
```

首次推送可能需要输入GitHub用户名和密码（或Personal Access Token）。

## 使用SSH方式（推荐）

如果你配置了SSH密钥，可以使用SSH方式：

```bash
git remote add origin git@github.com:你的用户名/你的仓库名.git
git branch -M main
git push -u origin main
```

## 验证推送成功

访问你的GitHub仓库页面，应该能看到所有文件已经上传。

## 后续提交

完成初始提交后，后续的代码更新可以使用：

```bash
# 添加修改的文件
git add .

# 提交
git commit -m "描述你的修改"

# 推送
git push
```

## 注意事项

### ✅ 已被忽略的文件（不会提交）

- `backend/config/config.yaml` - 包含敏感配置
- `backend/bin/` - 编译后的二进制文件
- `.idea/`, `.vscode/` - IDE配置文件
- `*.log` - 日志文件
- `.env` - 环境变量文件

### ⚠️ 重要提醒

1. **永远不要提交包含敏感信息的配置文件**
   - 数据库密码
   - 微信AppSecret
   - 腾讯云密钥
   - JWT密钥

2. **使用配置模板**
   - 已提供 `config/config.yaml.example` 作为模板
   - 部署时复制并修改为 `config/config.yaml`

3. **如果不小心提交了敏感信息**
   ```bash
   # 从Git历史中删除文件
   git filter-branch --force --index-filter \
     "git rm --cached --ignore-unmatch backend/config/config.yaml" \
     --prune-empty --tag-name-filter cat -- --all
   
   # 强制推送
   git push origin --force --all
   
   # 立即更换所有密钥！
   ```

## 设置仓库描述

在GitHub仓库页面：

1. 点击右上角的 "Settings"
2. 在 "About" 部分添加描述：
   ```
   社区邻里交易小程序 - 基于Go+Gin的后端服务，提供信息撮合平台
   ```
3. 添加标签（Topics）：
   ```
   golang, gin, wechat-miniprogram, marketplace, community, mysql, jwt, cos
   ```

## 添加README徽章（可选）

在README.md顶部添加：

```markdown
![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/license-MIT-green)
![Status](https://img.shields.io/badge/status-active-success)
```

## 常见问题

### Q: 推送时提示权限错误

A: 需要配置GitHub认证：
- 使用Personal Access Token
- 或配置SSH密钥

### Q: 如何查看远程仓库地址

```bash
git remote -v
```

### Q: 如何修改远程仓库地址

```bash
git remote set-url origin 新的仓库地址
```

### Q: 推送失败，提示冲突

```bash
# 先拉取远程代码
git pull origin main --rebase

# 解决冲突后再推送
git push origin main
```

## 完成！

现在你的代码已经成功提交到GitHub了！🎉

可以分享你的仓库链接给其他人，或者继续开发新功能。
