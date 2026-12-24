# Shopify Go 服务

[![License: MITNC-1.0](https://img.shields.io/badge/License-MITNC--1.0-red.svg)](https://github.com/the-shop/mitnc/blob/main/LICENSE)

基于 [go-shopify](https://github.com/bold-commerce/go-shopify) 库构建的 Shopify Go 服务，提供完整的 Shopify API 集成功能。

## 功能特性

- ✅ Shopify OAuth 授权流程
- ✅ 产品管理 (获取、创建、更新、删除)
- ✅ 订单管理 (获取订单列表)
- ✅ Webhook 事件处理
- ✅ 自动重试机制
- ✅ 完整的错误处理
- ✅ RESTful API 设计

## 快速开始

### 1. 环境要求

- Go 1.21 或更高版本
- Shopify Partner 账户

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 配置环境变量

复制环境变量示例文件：

```bash
cp env.example .env
```

编辑 `.env` 文件，填入你的 Shopify 应用配置：

```env
# Shopify 应用配置
SHOPIFY_API_KEY=your_api_key_here
SHOPIFY_API_SECRET=your_api_secret_here
SHOPIFY_REDIRECT_URL=https://your-domain.com/shopify/callback
SHOPIFY_SCOPE=read_products,read_orders,write_products

# 服务器配置
SERVER_PORT=8080
SERVER_HOST=0.0.0.0
```

### 4. 运行服务

```bash
go run main.go
```

服务将在 `http://localhost:8080` 启动。

## API 文档

### 健康检查

```
GET /health
```

### OAuth 授权

#### 1. 安装应用

```
GET /api/v1/shopify/install?shop=your-store.myshopify.com
```

重定向到 Shopify 授权页面。

#### 2. OAuth 回调

```
GET /api/v1/shopify/callback?shop=...&code=...&state=...
```

处理 Shopify 授权回调，返回访问令牌。

### 产品管理

#### 获取产品列表

```
GET /api/v1/products?shop=your-store.myshopify.com&access_token=your_access_token&limit=50
```

#### 获取单个产品

```
GET /api/v1/products/:id?shop=your-store.myshopify.com&access_token=your_access_token
```

#### 创建新产品

```
POST /api/v1/products?shop=your-store.myshopify.com&access_token=your_access_token
Content-Type: application/json

{
  "title": "新产品",
  "body_html": "<p>产品描述</p>",
  "vendor": "供应商",
  "product_type": "产品类型",
  "tags": "标签1,标签2",
  "status": "active"
}
```

### 订单管理

#### 获取订单列表

```
GET /api/v1/orders?shop=your-store.myshopify.com&access_token=your_access_token&limit=50
```

### Webhook 处理

```
POST /api/v1/shopify/webhook
```

接收 Shopify Webhook 事件，支持以下主题：
- `products/create` - 产品创建事件
- `orders/create` - 订单创建事件

## Shopify 应用设置

### 1. 创建 Shopify Partner 应用

1. 登录 [Shopify Partners](https://partners.shopify.com)
2. 创建新应用
3. 配置应用 URL 和回调 URL

### 2. 配置应用权限

在 Shopify Partner Dashboard 中设置应用权限：

- `read_products` - 读取产品
- `write_products` - 写入产品
- `read_orders` - 读取订单

### 3. 配置 Webhook

设置 Webhook 端点：
- URL: `https://your-domain.com/api/v1/shopify/webhook`
- 主题: `products/create`, `orders/create`

## 项目结构

```
roai-go/
├── config/          # 配置管理
│   └── config.go
├── services/        # 业务服务层
│   └── shopify.go
├── handlers/        # HTTP 处理器
│   └── shopify.go
├── routes/          # 路由配置
│   └── routes.go
├── main.go          # 主应用入口
├── go.mod           # Go 模块文件
├── env.example      # 环境变量示例
└── README.md        # 项目文档
```

## 开发指南

### 添加新的 API 端点

1. 在 `services/shopify.go` 中添加新的服务方法
2. 在 `handlers/shopify.go` 中添加新的处理器方法
3. 在 `routes/routes.go` 中注册新的路由

### 错误处理

所有 API 端点都包含完整的错误处理，返回标准化的 JSON 响应：

```json
{
  "error": "错误描述"
}
```

### 日志记录

服务使用标准库的 `log` 包进行日志记录，包括：
- 服务器启动信息
- API 请求日志
- 错误日志

## 部署

### Docker 部署

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
CMD ["./main"]
```

### 环境变量

确保在生产环境中设置所有必要的环境变量：

```bash
export SHOPIFY_API_KEY=your_api_key
export SHOPIFY_API_SECRET=your_api_secret
export SHOPIFY_REDIRECT_URL=https://your-domain.com/shopify/callback
export SERVER_PORT=8080
```

## 故障排除

### 常见问题

1. **OAuth 授权失败**
   - 检查 API Key 和 Secret 是否正确
   - 确认回调 URL 配置正确

2. **API 请求失败**
   - 验证访问令牌是否有效
   - 检查商店名称格式是否正确

3. **Webhook 验证失败**
   - 确认 API Secret 配置正确
   - 检查 Webhook URL 是否可访问

## 许可证

[MITNC-1.0（MIT + NO CLAUDE）](LICENSE)

## 贡献

欢迎提交 Issue 和 Pull Request！ 