# Exchange App

一个前后端分离的汇率与资讯应用 Demo。项目包含用户注册登录、JWT 鉴权、汇率数据展示与换算、文章列表/详情、文章点赞等基础功能。

## 项目结构

```text
.
├── Exchangeapp_backend/     # Go + Gin 后端服务
│   ├── config/              # MySQL、Redis、应用端口配置
│   ├── controllers/         # 登录注册、文章、汇率等接口控制器
│   ├── middlewares/         # JWT 鉴权中间件
│   ├── models/              # GORM 数据模型
│   ├── router/              # API 路由
│   └── main.go              # 后端入口
└── Exchangeapp_frontend/    # Vue 3 + Vite 前端应用
    ├── src/components/      # 登录、注册等组件
    ├── src/views/           # 首页、汇率页、资讯页、详情页
    ├── src/router/          # 前端路由
    └── src/store/           # Pinia 状态管理
```

## 技术栈

- 后端：Go、Gin、GORM、MySQL、Redis、JWT
- 前端：Vue 3、Vite、TypeScript、Vue Router、Pinia、Axios、Element Plus、Vant

## 环境要求

- Go 1.25+
- Node.js 18+
- MySQL
- Redis

## 后端配置

后端启动时会读取 `Exchangeapp_backend/config/config.yml`。启动前需要补充 MySQL DSN 和 Redis 地址：

```yml
app:
  name: CurrencyExchangeApp
  port: :3000

datebase:
  dsn: 用户名:密码@tcp(127.0.0.1:3306)/数据库名?charset=utf8mb4&parseTime=True&loc=Local
  MaxIdleConns: 11
  MaxOpenConns: 114

redis:
  addr: 127.0.0.1:6379
  DB: 0
  Password: ""
```

说明：`datebase` 是当前代码中使用的配置键名，请保持一致。

## 启动项目

### 1. 启动后端

```bash
cd Exchangeapp_backend
go mod tidy
go run main.go
```

后端默认运行在：

```text
http://localhost:3000
```

### 2. 启动前端

```bash
cd Exchangeapp_frontend
npm install
npm run dev
```

前端默认运行在：

```text
http://localhost:5173
```

## 主要功能

- 用户注册与登录
- 登录成功后保存 token
- JWT 鉴权保护业务接口
- 查看汇率列表
- 根据已有汇率进行金额换算
- 查看文章列表与文章详情
- 创建文章
- 文章点赞与点赞数查询

## Redis 使用说明

当前项目中的 Redis 主要用于缓存和计数：

| Key | 类型 | 说明 | 过期策略 |
| --- | --- | --- | --- |
| `cache:articles:list` | String | 缓存文章列表 JSON，减少 MySQL 查询 | 10 分钟 TTL，新增文章后删除 |
| `cache:exchange_rates:list` | String | 缓存汇率列表 JSON，减少 MySQL 查询 | 10 分钟 TTL，新增汇率后删除 |
| `article:{id}:likes` | String Counter | 记录文章点赞数，使用 Redis 原子自增 | 暂不过期 |
| `rate_limit:{ip}:{path}` | String Counter | 接口固定窗口限流，防止高频请求 | 按限流窗口自动过期 |
| `auth:blacklist:{tokenHash}` | String | 登出后的 JWT 黑名单，鉴权时会拒绝黑名单 token | token 剩余有效期 |

Redis key 使用冒号分隔的层级命名，格式尽量保持为：

```text
业务域:实体:标识:属性
```

例如：

```text
cache:exchange_rates:list
article:1:likes
```

当前限流规则：

| 接口 | 限制 |
| --- | --- |
| `POST /api/auth/login` | 每个 IP 每分钟 5 次 |
| `POST /api/auth/register` | 每个 IP 每分钟 3 次 |
| `POST /api/articles` | 每个 IP 每分钟 3 次 |
| `POST /api/articles/:id/like` | 每个 IP 每分钟 30 次 |

## API 简览

认证接口：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/auth/register` | 用户注册 |
| POST | `/api/auth/login` | 用户登录 |
| POST | `/api/auth/logout` | 用户登出，并将当前 JWT 加入 Redis 黑名单 |

业务接口需要在请求头中携带：

```text
Authorization: <token>
```

业务接口：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/articles` | 获取文章列表 |
| POST | `/api/articles` | 创建文章 |
| GET | `/api/articles/:id` | 获取文章详情 |
| POST | `/api/articles/:id/like` | 点赞文章 |
| GET | `/api/articles/:id/like` | 获取文章点赞数 |
| GET | `/api/exchangeRates` | 获取汇率列表 |
| POST | `/api/exchangeRates` | 创建汇率 |

## 常用数据格式

注册/登录：

```json
{
  "username": "test",
  "password": "123456"
}
```

创建汇率：

```json
{
  "fromCurrency": "USD",
  "toCurrency": "CNY",
  "rate": 7.2
}
```

创建文章：

```json
{
  "Title": "Market News",
  "Content": "Article content",
  "Preview": "Short preview"
}
```

## 注意事项

- 后端启动时会自动迁移 `User`、`Art`、`ExchangeRate` 数据表。
- Redis 用于缓存文章列表和保存文章点赞数。
- 前端接口基础地址配置在 `Exchangeapp_frontend/src/axios.ts`。
- 当前前端汇率页面会请求 `/api/marketSnapshots`，但后端暂未实现该接口，如需完整展示该模块，需要补充对应后端路由与控制器。
