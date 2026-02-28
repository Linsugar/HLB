# Redis 功能说明

本项目已集成 Redis，提供以下增强功能：

## 1. 商品缓存

### 商品列表缓存
- **缓存时间**: 5分钟
- **缓存键**: `product:list:{category}:{page}`
- **触发清除**: 商品创建、更新、上下架时自动清除
- **作用**: 减少数据库查询，提升首页加载速度

### 商品详情缓存
- **缓存时间**: 5分钟
- **缓存键**: `product:detail:{product_id}`
- **触发清除**: 商品更新时自动清除
- **作用**: 减少商品详情页的数据库查询

### 商品浏览量统计
- **缓存键**: `product:view:{product_id}`
- **有效期**: 7天
- **作用**: 统计热门商品，用于后续推荐功能

## 2. JWT Token 黑名单

### 功能说明
用户登出时，将 token 加入黑名单，防止已登出的 token 继续使用。

### 实现细节
- **缓存键**: `token:blacklist:{token}`
- **过期时间**: token 的剩余有效期
- **检查时机**: 每次请求认证时检查

### 使用方式
```bash
# 用户登出
POST /api/v1/auth/logout
Authorization: Bearer {token}
```

## 3. 接口限流

### 默认限流
- **限制**: 每分钟 60 次请求
- **应用范围**: 所有需要登录的接口
- **标识方式**: 优先使用 user_id，否则使用 IP

### 登录接口限流
- **限制**: 每分钟 10 次请求
- **应用范围**: `/api/v1/auth/login`
- **标识方式**: IP 地址
- **作用**: 防止暴力破解和恶意登录

### 响应头
```
X-RateLimit-Limit: 60          # 限制次数
X-RateLimit-Remaining: 45      # 剩余次数
```

### 超限响应
```json
{
  "error": "请求过于频繁，请稍后再试",
  "retry_after": 60
}
```

## 4. Redis 配置

### 配置文件 (config/config.yaml)
```yaml
redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
```

### Docker Compose
Redis 已包含在 `docker-compose.yml` 中：
```yaml
redis:
  image: redis:7-alpine
  ports:
    - "6379:6379"
  volumes:
    - redis_data:/data
```

## 5. 性能优化建议

### 缓存命中率监控
可以通过 Redis 命令监控缓存效果：
```bash
# 查看所有商品缓存key
redis-cli KEYS "product:*"

# 查看缓存命中情况
redis-cli INFO stats
```

### 缓存预热
系统启动后，可以预先加载热门商品到缓存：
```bash
# 访问首页，触发缓存
curl http://localhost:8080/api/v1/products?category=all&page=1
```

### 缓存清理
定期清理过期的缓存数据：
```bash
# Redis 会自动清理过期key，无需手动操作
```

## 6. 故障处理

### Redis 连接失败
如果 Redis 连接失败，系统会：
- 启动时报错并退出
- 建议检查 Redis 服务是否启动
- 检查配置文件中的连接信息

### Redis 操作失败
在运行时，如果 Redis 操作失败：
- 缓存读取失败：直接查询数据库
- 限流检查失败：放行请求，不影响业务
- Token 黑名单检查失败：继续验证 JWT

## 7. 开发调试

### 查看 Redis 数据
```bash
# 连接 Redis
redis-cli

# 查看所有key
KEYS *

# 查看商品列表缓存
GET "product:list:all:1"

# 查看token黑名单
KEYS "token:blacklist:*"

# 查看限流记录
KEYS "ratelimit:*"

# 查看商品浏览量
KEYS "product:view:*"
```

### 清空所有缓存
```bash
# 清空当前数据库
redis-cli FLUSHDB

# 清空所有数据库
redis-cli FLUSHALL
```

## 8. 未来扩展

### 可以添加的功能
1. **热门商品排行榜**: 基于浏览量统计
2. **用户行为分析**: 记录用户浏览、购买行为
3. **实时消息推送**: 使用 Redis Pub/Sub
4. **分布式锁**: 处理并发下单等场景
5. **会话管理**: 存储用户会话信息
6. **验证码缓存**: 手机验证码功能
7. **搜索历史**: 缓存用户搜索记录
8. **购物车**: 使用 Redis Hash 存储

## 9. 监控指标

### 关键指标
- **缓存命中率**: 应该 > 80%
- **平均响应时间**: 应该 < 10ms
- **内存使用**: 根据业务量调整
- **连接数**: 监控连接池使用情况

### 监控命令
```bash
# 查看 Redis 信息
redis-cli INFO

# 查看内存使用
redis-cli INFO memory

# 查看连接数
redis-cli INFO clients

# 实时监控命令
redis-cli MONITOR
```

## 10. 生产环境建议

### 安全配置
1. 设置 Redis 密码
2. 绑定内网 IP
3. 禁用危险命令 (FLUSHALL, FLUSHDB, KEYS)
4. 启用 AOF 持久化

### 性能优化
1. 使用 Redis Cluster 实现高可用
2. 配置合理的内存淘汰策略
3. 监控慢查询日志
4. 定期备份数据

### 配置示例
```yaml
# 生产环境配置
redis:
  host: redis-cluster.internal
  port: 6379
  password: "strong_password_here"
  db: 0
  max_retries: 3
  pool_size: 10
  min_idle_conns: 5
```

---

**注意**: Redis 是可选组件，如果不需要这些功能，可以移除 Redis 相关代码，系统仍然可以正常运行。
