# Gin + GORM 企业级示例项目

这是一个企业级的 Gin 框架和 GORM ORM 结合的示例项目，展示了企业开发中常用的 GORM 方法和最佳实践。

## 项目结构

```
gorm/
├── config/              # 配置文件
│   ├── config.yaml      # YAML配置文件
│   └── config.go        # 配置加载
├── controller/          # 控制器层
│   ├── user_controller.go
│   ├── order_controller.go
│   └── product_controller.go
├── dao/                 # 数据访问层
│   ├── user_dao.go
│   ├── order_dao.go
│   └── product_dao.go
├── middleware/          # 中间件
│   ├── logger.go
│   ├── recovery.go
│   └── cors.go
├── models/              # 数据模型
│   ├── base.go
│   ├── user.go
│   ├── address.go
│   ├── product.go
│   ├── order.go
│   ├── order_item.go
│   └── role.go
├── pkg/                 # 工具包
│   ├── database/
│   │   └── database.go  # 数据库初始化
│   └── logger/
│       └── logger.go    # 日志配置
├── routes/              # 路由配置
│   └── routes.go
├── service/             # 业务逻辑层
│   ├── user_service.go
│   ├── order_service.go
│   └── product_service.go
├── main.go              # 程序入口
├── go.mod               # Go模块文件
└── README.md            # 项目说明
```

## 功能特性

### 1. 配置管理
- YAML 配置文件支持
- 数据库连接池配置
- 日志配置

### 2. 日志系统
- 基于 Zap 的高性能日志
- 日志轮转（按大小、时间）
- 控制台和文件双输出
- 结构化日志

### 3. 数据库配置
- 连接池管理
- 自定义 GORM 日志
- 自动迁移

### 4. 模型特性
- 软删除（Soft Delete）
- 时间戳自动管理
- GORM 钩子（BeforeCreate, AfterCreate 等）
- 关联关系（一对一、一对多、多对多）
- 索引和约束
- 数据验证

### 5. GORM 企业级方法示例

#### 基础 CRUD
- Create / CreateBatch
- Find / FindAll
- Update / UpdateSelective
- Delete / DeletePermanent

#### 高级查询
- 条件查询（Where, Or, Not）
- 链式查询
- 预加载（Preload）
- 分页查询
- 排序（Order）
- 去重（Distinct）
- 分组（Group）
- 聚合（Count, Sum, Avg）
- 子查询
- JOIN 查询

#### 事务处理
- 事务（Transaction）
- 嵌套事务（NestedTransaction）
- 事务回滚

#### 高级特性
- Upsert（CreateWithUpsert）
- FirstOrCreate / FindOrCreate
- Attrs / Assign
- Scopes（查询作用域）
- 原生 SQL（Raw, Exec）
- Pluck（查询单列）
- 悲观锁（LockForUpdate）
- 软删除恢复（Restore）
- 条件更新（UpdateWithCondition）

### 6. 中间件
- 日志中间件（记录请求信息）
- 错误恢复中间件（Panic 恢复）
- CORS 跨域中间件

### 7. API 接口

#### 用户接口
- POST /api/v1/users/register - 用户注册
- POST /api/v1/users/login - 用户登录
- GET /api/v1/users - 获取用户列表
- GET /api/v1/users/search - 搜索用户
- GET /api/v1/users/statistics - 用户统计
- GET /api/v1/users/:id - 获取用户详情
- GET /api/v1/users/:id/details - 获取用户详细信息（含关联）
- PUT /api/v1/users/:id - 更新用户
- DELETE /api/v1/users/:id - 删除用户

#### 产品接口
- POST /api/v1/products - 创建产品
- GET /api/v1/products - 获取产品列表
- GET /api/v1/products/search - 搜索产品
- GET /api/v1/products/category - 按分类获取产品
- GET /api/v1/products/in-stock - 获取有库存产品
- GET /api/v1/products/price-range - 按价格范围获取产品
- GET /api/v1/products/popular - 获取热门产品
- GET /api/v1/products/sku/:sku - 根据SKU获取产品
- GET /api/v1/products/:id - 获取产品详情
- PUT /api/v1/products/:id - 更新产品
- PUT /api/v1/products/:id/stock - 更新产品库存
- DELETE /api/v1/products/:id - 删除产品

#### 订单接口
- POST /api/v1/orders - 创建订单
- GET /api/v1/orders/statistics - 订单统计
- GET /api/v1/orders/status - 按状态获取订单
- GET /api/v1/orders/user/:user_id - 获取用户订单
- GET /api/v1/orders/:id - 获取订单详情
- GET /api/v1/orders/:id/details - 获取订单详细信息
- PUT /api/v1/orders/:id/pay - 支付订单
- PUT /api/v1/orders/:id/ship - 发货
- PUT /api/v1/orders/:id/complete - 完成订单
- PUT /api/v1/orders/:id/cancel - 取消订单

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 配置数据库

编辑 `config/config.yaml` 文件，修改数据库连接信息：

```yaml
database:
  driver: mysql
  host: localhost
  port: 3306
  username: root
  password: your_password
  database: gorm_demo
```

### 3. 创建数据库

```sql
CREATE DATABASE gorm_demo CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 4. 运行项目

```bash
go run main.go
```

### 5. 测试接口

使用 Postman 或 curl 测试接口：

```bash
# 健康检查
curl http://localhost:8080/health

# 用户注册
curl -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'

# 创建产品
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "iPhone 15",
    "description": "Apple iPhone 15",
    "price": 5999.00,
    "stock": 100,
    "category": "Phone",
    "sku": "IPHONE15-001"
  }'
```

## GORM 学习要点

### 1. 模型定义
- 使用 `gorm` tag 定义字段属性
- 实现钩子方法（BeforeCreate, AfterCreate 等）
- 定义关联关系

### 2. 查询方法
- `First` / `Last` / `Take` - 获取单条记录
- `Find` - 获取多条记录
- `Where` - 条件查询
- `Preload` - 预加载关联
- `Joins` - JOIN 查询

### 3. 更新方法
- `Save` - 保存所有字段
- `Updates` - 更新非零值字段
- `Update` - 更新单个字段
- `Expr` - 使用表达式更新

### 4. 删除方法
- `Delete` - 软删除
- `Unscoped().Delete` - 永久删除
- `Unscoped().Find` - 查询已删除记录

### 5. 事务
- `Transaction` - 事务处理
- 嵌套事务支持
- 自动回滚

### 6. 高级特性
- `Scopes` - 查询作用域复用
- `Raw` / `Exec` - 原生 SQL
- `Pluck` - 查询单列
- `Count` - 统计
- `Group` / `Having` - 分组查询

## 最佳实践

1. **分层架构**：Controller -> Service -> DAO -> Model
2. **事务处理**：在 Service 层处理事务
3. **错误处理**：统一错误处理和日志记录
4. **参数验证**：使用 Gin 的 binding 验证
5. **日志记录**：关键操作记录日志
6. **软删除**：使用软删除而非物理删除
7. **连接池**：合理配置数据库连接池
8. **预加载**：使用 Preload 避免 N+1 查询

## 技术栈

- Gin - Web 框架
- GORM - ORM 框架
- Zap - 日志库
- MySQL - 数据库
- YAML - 配置文件

## 注意事项

1. 运行前请确保 MySQL 服务已启动
2. 修改 `config/config.yaml` 中的数据库连接信息
3. 首次运行会自动创建数据库表
4. 密码使用 bcrypt 加密存储

## 许可证

MIT License
