# Makefile for Shopify Go Service

# 变量定义
APP_NAME=shopify-app
DOCKER_IMAGE=roai-go
DOCKER_TAG=latest

# 默认目标
.PHONY: help
help:
	@echo "可用的命令:"
	@echo "  make build      - 构建应用"
	@echo "  make run        - 运行应用"
	@echo "  make test       - 运行测试"
	@echo "  make clean      - 清理构建文件"
	@echo "  make docker     - 构建 Docker 镜像"
	@echo "  make docker-run - 使用 Docker 运行应用"
	@echo "  make deps       - 安装依赖"
	@echo "  make fmt        - 格式化代码"
	@echo "  make lint       - 代码检查"

# 安装依赖
.PHONY: deps
deps:
	@echo "📦 安装依赖..."
	go mod download
	go mod tidy

# 构建应用
.PHONY: build
build:
	@echo "🔨 构建应用..."
	go build -o bin/$(APP_NAME) main.go

# 运行应用
.PHONY: run
run:
	@echo "🚀 运行应用..."
	go run main.go

# 运行测试
.PHONY: test
test:
	@echo "🧪 运行测试..."
	go test -v ./...

# 格式化代码
.PHONY: fmt
fmt:
	@echo "🎨 格式化代码..."
	go fmt ./...

# 代码检查
.PHONY: lint
lint:
	@echo "🔍 代码检查..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "⚠️  golangci-lint 未安装，跳过代码检查"; \
	fi

# 清理构建文件
.PHONY: clean
clean:
	@echo "🧹 清理构建文件..."
	rm -rf bin/
	go clean

# 构建 Docker 镜像
.PHONY: docker
docker:
	@echo "🐳 构建 Docker 镜像..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

# 使用 Docker 运行应用
.PHONY: docker-run
docker-run:
	@echo "🐳 使用 Docker 运行应用..."
	docker run -p 8080:8080 \
		-e SHOPIFY_API_KEY=$${SHOPIFY_API_KEY} \
		-e SHOPIFY_API_SECRET=$${SHOPIFY_API_SECRET} \
		-e SHOPIFY_REDIRECT_URL=$${SHOPIFY_REDIRECT_URL} \
		$(DOCKER_IMAGE):$(DOCKER_TAG)

# 使用 docker-compose 运行
.PHONY: compose
compose:
	@echo "🐳 使用 docker-compose 运行..."
	docker-compose up --build

# 停止 docker-compose 服务
.PHONY: compose-down
compose-down:
	@echo "🛑 停止 docker-compose 服务..."
	docker-compose down

# 开发模式 (热重载)
.PHONY: dev
dev:
	@echo "🔥 开发模式 (热重载)"
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "⚠️  air 未安装，使用普通模式运行"; \
		go run main.go; \
	fi

# 检查环境变量
.PHONY: check-env
check-env:
	@echo "🔍 检查环境变量..."
	@if [ -z "$$SHOPIFY_API_KEY" ]; then \
		echo "❌ SHOPIFY_API_KEY 未设置"; \
		exit 1; \
	fi
	@if [ -z "$$SHOPIFY_API_SECRET" ]; then \
		echo "❌ SHOPIFY_API_SECRET 未设置"; \
		exit 1; \
	fi
	@echo "✅ 环境变量检查通过"

# 生成 swagger 文档 (如果使用 swagger)
.PHONY: swagger
swagger:
	@echo "📚 生成 API 文档..."
	@if command -v swag >/dev/null 2>&1; then \
		swag init -g main.go; \
	else \
		echo "⚠️  swag 未安装，跳过文档生成"; \
	fi

# 安装开发工具
.PHONY: install-tools
install-tools:
	@echo "🛠️  安装开发工具..."
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/swaggo/swag/cmd/swag@latest

# 显示帮助信息
.PHONY: help-full
help-full:
	@echo "Shopify Go 服务 - 完整帮助"
	@echo ""
	@echo "📋 基本命令:"
	@echo "  make help        - 显示此帮助信息"
	@echo "  make deps        - 安装依赖"
	@echo "  make build       - 构建应用"
	@echo "  make run         - 运行应用"
	@echo "  make test        - 运行测试"
	@echo ""
	@echo "🔧 开发命令:"
	@echo "  make dev         - 开发模式 (热重载)"
	@echo "  make fmt         - 格式化代码"
	@echo "  make lint        - 代码检查"
	@echo "  make clean       - 清理构建文件"
	@echo ""
	@echo "🐳 Docker 命令:"
	@echo "  make docker      - 构建 Docker 镜像"
	@echo "  make docker-run  - 使用 Docker 运行"
	@echo "  make compose     - 使用 docker-compose 运行"
	@echo "  make compose-down - 停止 docker-compose 服务"
	@echo ""
	@echo "🛠️  工具命令:"
	@echo "  make install-tools - 安装开发工具"
	@echo "  make check-env   - 检查环境变量"
	@echo "  make swagger     - 生成 API 文档" 