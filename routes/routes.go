package routes

import (
	"roai-go/handlers"
	"roai-go/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(shopifyHandler *handlers.ShopifyHandler) *gin.Engine {
	// 创建 Gin 路由器
	router := gin.New()

	// 添加中间件
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(gin.Recovery())

	// 健康检查端点
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Shopify Go 服务运行正常!~~~!!",
		})
	})
	router.GET("/monitor", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Shopify Go monitor is running!!!",
		})
	})

	// API 版本组
	api := router.Group("/api/v1")
	{
		// Shopify OAuth 相关路由
		shopify := api.Group("/shopify")
		{
			// 安装应用 - 重定向到 Shopify 授权页面
			// GET /api/v1/shopify/install?shop=your-store.myshopify.com
			shopify.GET("/install", shopifyHandler.InstallApp)

			// OAuth 回调 - 处理 Shopify 授权回调
			// GET /api/v1/shopify/callback?shop=...&code=...&state=...
			shopify.GET("/callback", shopifyHandler.OAuthCallback)

			// Webhook 端点 - 接收 Shopify Webhook 事件
			// POST /api/v1/shopify/webhook
			shopify.POST("/webhook", shopifyHandler.WebhookHandler)
		}

		// 产品相关路由
		products := api.Group("/products")
		{
			// 获取产品列表
			// GET /api/v1/products?shop=...&access_token=...&limit=50
			products.GET("", shopifyHandler.GetProducts)

			// 获取单个产品
			// GET /api/v1/products/:id?shop=...&access_token=...
			products.GET("/:id", shopifyHandler.GetProduct)

			// 创建新产品
			// POST /api/v1/products?shop=...&access_token=...
			products.POST("", shopifyHandler.CreateProduct)
		}

		// 订单相关路由
		orders := api.Group("/orders")
		{
			// 获取订单列表
			// GET /api/v1/orders?shop=...&access_token=...&limit=50
			orders.GET("", shopifyHandler.GetOrders)
		}

		// 商店管理路由
		shops := api.Group("/shops")
		{
			// 获取所有商店
			// GET /api/v1/shops
			shops.GET("", shopifyHandler.GetShops)

			// 获取单个商店信息
			// GET /api/v1/shops/:shop
			shops.GET("/:shop", shopifyHandler.GetShop)
		}

		monitor := api.Group("/monitor")
		{
			monitor.GET("/health", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"status":  "ok",
					"message": "Monitor service is running",
				})
			})
		}
	}

	// 根路径重定向到健康检查
	router.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/health")
	})

	return router
}
