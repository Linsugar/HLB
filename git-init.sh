#!/bin/bash

# 社区邻里交易小程序 - Git初始化和提交脚本

echo "🚀 开始初始化Git仓库..."

# 初始化Git仓库（如果还没有初始化）
if [ ! -d ".git" ]; then
    git init
    echo "✅ Git仓库初始化完成"
else
    echo "ℹ️  Git仓库已存在"
fi

# 添加所有文件
echo "📦 添加文件到暂存区..."
git add .

# 查看状态
echo "📋 当前状态："
git status

# 提交
echo "💾 提交代码..."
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
- 完整的权限控制体系

📚 文档:
- 完整的API文档
- 快速启动指南
- COS配置指南
- 功能清单文档
- 需求文档"

echo ""
echo "✅ 提交完成！"
echo ""
echo "📝 下一步操作："
echo "1. 在GitHub上创建新仓库"
echo "2. 运行以下命令关联远程仓库："
echo ""
echo "   git remote add origin https://github.com/你的用户名/你的仓库名.git"
echo "   git branch -M main"
echo "   git push -u origin main"
echo ""
echo "⚠️  注意事项："
echo "- config/config.yaml 已被忽略，不会提交敏感配置"
echo "- 请使用 config/config.yaml.example 作为配置模板"
echo "- 部署时需要手动创建 config/config.yaml 并填写真实配置"
