package main

import (
	"fmt"
	"log"
	"net/http"

	"roai-go/config"
	"roai-go/database"
	"roai-go/handlers"
	"roai-go/routes"
	"roai-go/services"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 验证必要的配置
	if cfg.Shopify.APIKey == "" || cfg.Shopify.APISecret == "" {
		log.Fatal("错误: 缺少 Shopify API 配置。请设置 SHOPIFY_API_KEY 和 SHOPIFY_API_SECRET 环境变量")
	}

	// 初始化数据库 (可选)
	if cfg.Database.Password != "" && cfg.Database.Password != "password" {
		if err := database.InitDatabase(cfg); err != nil {
			log.Printf("⚠️  数据库初始化失败: %v", err)
			log.Printf("⚠️  应用将在无数据库模式下运行")
		} else {
			log.Printf("✅ 数据库连接成功")
		}
	} else {
		log.Printf("ℹ️  未配置数据库，应用将在无数据库模式下运行")
	}

	// 创建 Shopify 服务
	shopifyService := services.NewShopifyService(cfg)

	// 创建 Shopify 处理器
	shopifyHandler := handlers.NewShopifyHandler(shopifyService)

	// 设置路由
	router := routes.SetupRoutes(shopifyHandler)

	// 构建服务器地址
	serverAddr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)

	// 启动服务器
	log.Printf("🚀 Shopify Go 服务启动中...")
	log.Printf("📍 服务器地址: http://%s", serverAddr)
	log.Printf("🔗 健康检查: http://%s/health", serverAddr)
	log.Printf("📋 API 文档:")
	log.Printf("   - 安装应用: GET http://%s/api/v1/shopify/install?shop=your-store.myshopify.com", serverAddr)
	log.Printf("   - 获取产品: GET http://%s/api/v1/products?shop=...&access_token=...", serverAddr)
	log.Printf("   - 获取订单: GET http://%s/api/v1/orders?shop=...&access_token=...", serverAddr)
	log.Printf("   - 获取商店: GET http://%s/api/v1/shops", serverAddr)

	// 启动 HTTP 服务器
	if err := http.ListenAndServe(serverAddr, router); err != nil {
		log.Fatalf("❌ 服务器启动失败: %v", err)
	}
} 