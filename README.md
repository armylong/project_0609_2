# E-Commerce Platform - 电商平台

## 项目简介

一个功能完整的电商平台后端服务，支持多店铺运营模式，涵盖商品管理、购物车、订单处理、支付发货、优惠券、促销活动、商品评价、收藏夹、通知系统、搜索等核心电商业务场景。采用 Go 语言开发，基于 Gin 框架构建 RESTful API，使用 SQLite 作为持久化存储，无需外部中间件依赖，可通过 Dockerfile 独立启动运行。

## 技术栈

- **语言**: Go 1.22
- **Web 框架**: Gin
- **数据库**: SQLite (modernc.org/sqlite - 纯 Go 实现，无 CGO 依赖)
- **认证**: JWT (golang-jwt/jwt/v5)
- **缓存**: 内存缓存 (LRU + TTL)
- **参数校验**: validator/v10
- **配置**: YAML

## 项目结构

```
ecommerce-platform/
├── main.go                          # 应用入口，依赖注入与启动
├── config.yaml                      # 应用配置文件
├── Dockerfile                       # Docker 构建文件
├── go.mod / go.sum                  # Go 模块依赖
├── cmd/                             # 辅助工具
│   └── hash/                        # 密码哈希生成工具
├── config/                          # 配置加载
│   └── config.go
├── internal/                        # 核心业务代码
│   ├── handler/                     # HTTP 请求处理层
│   │   ├── auth.go                  # 认证相关 (注册/登录/个人信息)
│   │   ├── category.go              # 商品分类管理
│   │   ├── product.go               # 商品/品牌/规格管理
│   │   ├── order.go                 # 订单/退款处理
│   │   └── other.go                 # 购物车/优惠券/评价/收藏/通知/搜索/促销/Banner/仪表盘
│   ├── middleware/                   # 中间件
│   │   └── middleware.go            # JWT认证/管理员权限/CORS/请求日志
│   ├── model/                       # 数据模型定义
│   │   ├── user.go                  # 用户/地址模型
│   │   ├── category.go              # 分类模型
│   │   ├── product.go               # 商品/规格/SKU/品牌模型
│   │   ├── cart.go                  # 购物车模型
│   │   ├── order.go                 # 订单/订单项/退款/订单日志模型
│   │   ├── promotion.go             # 优惠券/促销/Banner模型
│   │   ├── review.go                # 评价/收藏/通知模型
│   │   ├── shop.go                  # 店铺模型
│   │   └── common.go                # 通用分页/响应模型
│   ├── repository/                  # 数据访问层
│   │   ├── user.go                  # 用户/地址数据访问
│   │   ├── category.go              # 分类数据访问
│   │   ├── product.go               # 商品/规格/SKU/品牌数据访问
│   │   ├── cart.go                  # 购物车数据访问
│   │   ├── order.go                 # 订单/退款/订单日志数据访问
│   │   ├── shop.go                  # 店铺数据访问
│   │   └── other.go                 # 优惠券/评价/收藏/通知/搜索/促销/Banner数据访问
│   ├── router/                      # 路由定义
│   │   └── router.go
│   └── service/                     # 业务逻辑层
│       ├── auth.go                  # 认证服务 (JWT生成/密码校验)
│       ├── user.go                  # 用户服务
│       ├── category.go              # 分类服务
│       ├── product.go               # 商品/品牌服务
│       ├── cart.go                  # 购物车服务
│       ├── order.go                 # 订单服务 (创建/支付/发货/收货/取消/退款)
│       └── other.go                 # 优惠券/评价/收藏/通知/搜索/促销/Banner/仪表盘服务
└── pkg/                             # 公共工具包
    ├── cache/                       # 内存缓存 (LRU + TTL)
    ├── database/                    # 数据库初始化与迁移
    │   ├── sqlite.go                # 数据库连接与种子数据
    │   └── migrations.go            # 数据库表结构迁移
    ├── pagination/                  # 分页工具
    ├── response/                    # 统一响应格式
    ├── utils/                       # 工具函数 (密码哈希/订单号生成)
    └── validator/                   # 参数校验器
```

## 功能模块

### 1. 用户与认证
- 用户注册/登录 (JWT Token)
- 个人信息查看/修改
- 密码修改
- 收货地址管理 (增删改查/默认地址)
- 管理员用户管理 (列表/状态变更)

### 2. 店铺管理
- 店铺入驻申请
- 店铺信息管理
- 店铺列表/详情查看

### 3. 商品分类
- 多级分类树结构
- 分类增删改查 (管理员)
- 分类图标/排序/导航显示控制

### 4. 品牌管理
- 品牌增删改查 (管理员)
- 品牌列表/详情

### 5. 商品管理
- 商品发布/编辑/删除 (含多规格/SKU)
- 商品列表 (分页/筛选/搜索)
- 商品详情 (含规格/SKU信息)
- 上下架控制
- 新品/热销/推荐标记

### 6. 购物车
- 添加商品到购物车
- 修改数量/删除
- 全选/取消选择
- 购物车汇总 (总数量/总金额)

### 7. 订单系统
- 创建订单 (直接购买/购物车结算)
- 订单支付 (模拟支付)
- 订单发货 (物流单号)
- 确认收货
- 取消订单
- 订单状态流转日志
- 退款申请/处理

### 8. 优惠券
- 优惠券创建 (管理员)
- 用户领取优惠券
- 用户优惠券列表
- 可用优惠券查询

### 9. 促销活动
- 促销活动创建/管理 (管理员)
- 限时折扣/满减活动
- 进行中的促销列表

### 10. 商品评价
- 用户发表评价 (评分/内容/图片)
- 管理员回复评价
- 商品评价列表

### 11. 收藏夹
- 添加/取消收藏
- 收藏列表
- 收藏状态检查

### 12. 通知系统
- 系统通知列表
- 标记已读/全部已读
- 未读数量统计

### 13. 搜索功能
- 商品搜索
- 搜索历史记录
- 热门搜索关键词

### 14. Banner 管理
- 首页 Banner 创建/管理 (管理员)
- 活跃 Banner 列表

### 15. 数据仪表盘
- 总用户数/商品数/订单数/店铺数
- 今日/本月订单统计
- 待处理退款数

## 数据库设计

共 18 张数据表：

| 表名 | 说明 |
|------|------|
| users | 用户表 |
| user_addresses | 收货地址表 |
| categories | 商品分类表 |
| brands | 品牌表 |
| shops | 店铺表 |
| products | 商品表 |
| product_specs | 商品规格表 |
| product_skus | 商品SKU表 |
| cart_items | 购物车表 |
| orders | 订单表 |
| order_items | 订单项表 |
| order_logs | 订单日志表 |
| coupons | 优惠券表 |
| user_coupons | 用户优惠券关联表 |
| reviews | 评价表 |
| favorites | 收藏表 |
| notifications | 通知表 |
| banners | Banner表 |
| promotions | 促销活动表 |
| search_history | 搜索历史表 |

## API 概览

### 公开接口
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/auth/register | 用户注册 |
| POST | /api/v1/auth/login | 用户登录 |
| GET | /api/v1/products | 商品列表 |
| GET | /api/v1/products/:id | 商品详情 |
| GET | /api/v1/categories | 分类列表 |
| GET | /api/v1/categories/tree | 分类树 |
| GET | /api/v1/brands | 品牌列表 |
| GET | /api/v1/shops | 店铺列表 |
| GET | /api/v1/coupons/available | 可用优惠券 |
| GET | /api/v1/reviews | 评价列表 |
| GET | /api/v1/banners/active | 活跃Banner |
| GET | /api/v1/promotions/active | 进行中促销 |
| GET | /api/v1/search/hot | 热门搜索词 |
| GET | /api/v1/dashboard/stats | 仪表盘统计 |

### 认证接口 (需 JWT)
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/auth/profile | 个人信息 |
| PUT | /api/v1/auth/profile | 更新信息 |
| PUT | /api/v1/auth/password | 修改密码 |
| POST | /api/v1/cart/items | 加入购物车 |
| GET | /api/v1/cart | 购物车汇总 |
| POST | /api/v1/orders | 创建订单 |
| PUT | /api/v1/orders/:id/pay | 支付订单 |
| PUT | /api/v1/orders/:id/receive | 确认收货 |
| PUT | /api/v1/orders/:id/cancel | 取消订单 |
| POST | /api/v1/coupons/:id/receive | 领取优惠券 |
| POST | /api/v1/reviews | 发表评价 |
| POST | /api/v1/favorites/:product_id | 收藏商品 |
| GET | /api/v1/notifications | 通知列表 |
| GET | /api/v1/search/history | 搜索历史 |

### 管理员接口 (需 JWT + Admin 角色)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/admin/categories | 创建分类 |
| POST | /api/v1/admin/brands | 创建品牌 |
| POST | /api/v1/admin/products | 创建商品 |
| PUT | /api/v1/admin/orders/:id/ship | 订单发货 |
| POST | /api/v1/admin/coupons | 创建优惠券 |
| POST | /api/v1/admin/banners | 创建Banner |
| POST | /api/v1/admin/promotions | 创建促销 |
| POST | /api/v1/admin/refunds/:id/process | 处理退款 |

## 快速开始

### 环境要求
- Go 1.22+

### 本地运行

```bash
# 克隆项目
cd ecommerce-platform

# 安装依赖
go mod tidy

# 启动服务
go run main.go
```

服务默认启动在 `http://localhost:8081`

### Docker 运行

```bash
docker build -t ecommerce-platform .
docker run -d -p 8081:8081 ecommerce-platform
```

### 默认账号
- 管理员: `admin` / `admin123`

### 配置说明

配置文件 `config.yaml`：

```yaml
server:
  port: 8081          # 服务端口
  mode: release       # 运行模式 (debug/release)

database:
  driver: sqlite      # 数据库驱动
  dsn: data/ecommerce.db  # 数据库文件路径

jwt:
  secret: ecommerce-platform-secret-2024  # JWT签名密钥
  expire_hour: 24     # Token过期时间(小时)
  issuer: ecommerce-platform  # 签发者

cache:
  type: memory        # 缓存类型
  capacity: 10000     # 缓存容量
  ttl: 300            # 缓存过期时间(秒)

log:
  level: info         # 日志级别
  format: json        # 日志格式
```

## 订单状态流转

```
待支付(0) → 已支付(1) → 已发货(2) → 已完成(3)
   ↓           ↓
已取消(4)    退款中(5) → 已退款(6)
```

## 可构造的开发任务示例

1. 为订单添加物流跟踪查询功能
2. 实现商品库存预警通知
3. 新增拼团/秒杀促销类型
4. 添加商品搜索的全文检索支持
5. 实现优惠券自动最优匹配算法
6. 为订单添加评价后才能再次购买的限制
7. 新增商品多图上传与管理功能
8. 实现购物车过期自动清理
9. 添加用户等级与积分系统
10. 实现数据导出 (Excel/CSV) 功能
