@echo off
chcp 65001 >nul
echo.
echo 🚀 开始初始化Git仓库...
echo.

REM 检查是否已初始化Git
if not exist ".git" (
    git init
    echo ✅ Git仓库初始化完成
) else (
    echo ℹ️  Git仓库已存在
)

echo.
echo 📦 添加文件到暂存区...
git add .

echo.
echo 📋 当前状态：
git status

echo.
echo 💾 提交代码...
git commit -m "feat: 初始提交 - 社区邻里交易小程序后端完整实现" -m "✨ 功能特性:" -m "- 用户认证系统（微信登录、JWT认证）" -m "- 业主认证系统（邻居互助认证机制）" -m "- 商家入驻系统（申请审核流程）" -m "- 商品管理系统（5种分类、发布审核）" -m "- 订单系统（意向单、联系方式分阶段显示）" -m "- 积分系统（获取、消耗、过期机制）" -m "- 商品置顶功能（积分推广）" -m "- 文件上传系统（腾讯云COS）" -m "- 公告管理系统" -m "- 管理员功能（小程序内管理）" -m "- 定时任务（自动清理、积分发放）" -m "" -m "🛠️ 技术栈:" -m "- Go 1.21 + Gin" -m "- MySQL 8.0 + GORM" -m "- JWT认证" -m "- 腾讯云COS" -m "- Docker + Docker Compose" -m "" -m "📊 统计:" -m "- 40个API接口" -m "- 8个数据模型" -m "- 10大功能模块" -m "- 完整的权限控制体系"

echo.
echo ✅ 提交完成！
echo.
echo 📝 下一步操作：
echo 1. 在GitHub上创建新仓库
echo 2. 运行以下命令关联远程仓库：
echo.
echo    git remote add origin https://github.com/你的用户名/你的仓库名.git
echo    git branch -M main
echo    git push -u origin main
echo.
echo ⚠️  注意事项：
echo - config/config.yaml 已被忽略，不会提交敏感配置
echo - 请使用 config/config.yaml.example 作为配置模板
echo - 部署时需要手动创建 config/config.yaml 并填写真实配置
echo.
pause
