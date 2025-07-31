package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/bold-commerce/go-shopify/v4"
	"github.com/gin-gonic/gin"
	"roai-go/services"
)

// ShopifyHandler Shopify HTTP 处理器
type ShopifyHandler struct {
	shopifyService *services.ShopifyService
}

// NewShopifyHandler 创建新的 Shopify 处理器
func NewShopifyHandler(shopifyService *services.ShopifyService) *ShopifyHandler {
	return &ShopifyHandler{
		shopifyService: shopifyService,
	}
}

// InstallApp 安装应用 - 重定向到 Shopify 授权页面
func (h *ShopifyHandler) InstallApp(c *gin.Context) {
	// 从查询参数获取商店名称
	shopName := c.Query("shop")
	if shopName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少 shop 参数",
		})
		return
	}

	// 生成状态参数 (在实际应用中应该使用随机字符串)
	state := "nonce"

	// 获取授权 URL
	authURL, err := h.shopifyService.GetAuthorizationURL(shopName, state)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("生成授权URL失败: %v", err),
		})
		return
	}

	// 重定向到 Shopify 授权页面
	c.Redirect(http.StatusFound, authURL)
}

// OAuthCallback OAuth 回调处理
func (h *ShopifyHandler) OAuthCallback(c *gin.Context) {
	// 验证回调签名
	if ok, err := h.shopifyService.VerifyAuthorizationURL(c.Request); !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": fmt.Sprintf("无效的签名: %v", err),
		})
		return
	}

	// 获取查询参数
	shopName := c.Query("shop")
	code := c.Query("code")
	state := c.Query("state")

	if shopName == "" || code == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少必要参数",
		})
		return
	}

	// 获取访问令牌
	accessToken, err := h.shopifyService.GetAccessToken(shopName, code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("获取访问令牌失败: %v", err),
		})
		return
	}

	// 在实际应用中，应该将访问令牌存储到数据库中
	// 这里只是返回给客户端
	c.JSON(http.StatusOK, gin.H{
		"message":      "授权成功",
		"shop_name":    shopName,
		"access_token": accessToken,
		"state":        state,
	})
}

// GetProducts 获取产品列表
func (h *ShopifyHandler) GetProducts(c *gin.Context) {
	// 从查询参数获取商店信息和访问令牌
	shopName := c.Query("shop")
	accessToken := c.Query("access_token")

	if shopName == "" || accessToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少 shop 或 access_token 参数",
		})
		return
	}

	// 创建 Shopify 客户端
	client, err := h.shopifyService.NewClient(shopName, accessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("创建客户端失败: %v", err),
		})
		return
	}

	// 获取限制参数
	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 50
	}

	// 获取产品列表
	products, err := h.shopifyService.GetProducts(client, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("获取产品失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"count":    len(products),
	})
}

// GetProduct 获取单个产品
func (h *ShopifyHandler) GetProduct(c *gin.Context) {
	// 从查询参数获取商店信息和访问令牌
	shopName := c.Query("shop")
	accessToken := c.Query("access_token")

	if shopName == "" || accessToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少 shop 或 access_token 参数",
		})
		return
	}

	// 获取产品 ID
	productIDStr := c.Param("id")
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的产品 ID",
		})
		return
	}

	// 创建 Shopify 客户端
	client, err := h.shopifyService.NewClient(shopName, accessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("创建客户端失败: %v", err),
		})
		return
	}

	// 获取产品
	product, err := h.shopifyService.GetProduct(client, productID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("获取产品失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"product": product,
	})
}

// CreateProduct 创建新产品
func (h *ShopifyHandler) CreateProduct(c *gin.Context) {
	// 从查询参数获取商店信息和访问令牌
	shopName := c.Query("shop")
	accessToken := c.Query("access_token")

	if shopName == "" || accessToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少 shop 或 access_token 参数",
		})
		return
	}

	// 解析请求体
	var product goshopify.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("解析请求体失败: %v", err),
		})
		return
	}

	// 创建 Shopify 客户端
	client, err := h.shopifyService.NewClient(shopName, accessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("创建客户端失败: %v", err),
		})
		return
	}

	// 创建产品
	createdProduct, err := h.shopifyService.CreateProduct(client, &product)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("创建产品失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"product": createdProduct,
	})
}

// GetOrders 获取订单列表
func (h *ShopifyHandler) GetOrders(c *gin.Context) {
	// 从查询参数获取商店信息和访问令牌
	shopName := c.Query("shop")
	accessToken := c.Query("access_token")

	if shopName == "" || accessToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少 shop 或 access_token 参数",
		})
		return
	}

	// 创建 Shopify 客户端
	client, err := h.shopifyService.NewClient(shopName, accessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("创建客户端失败: %v", err),
		})
		return
	}

	// 获取限制参数
	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 50
	}

	// 获取订单列表
	orders, err := h.shopifyService.GetOrders(client, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("获取订单失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
		"count":  len(orders),
	})
}

// WebhookHandler Webhook 处理器
func (h *ShopifyHandler) WebhookHandler(c *gin.Context) {
	// 验证 Webhook 请求
	if !h.shopifyService.VerifyWebhookRequest(c.Request) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "无效的 Webhook 签名",
		})
		return
	}

	// 解析 Webhook 数据
	var webhookData map[string]interface{}
	if err := c.ShouldBindJSON(&webhookData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "解析 Webhook 数据失败",
		})
		return
	}

	// 获取 Webhook 主题
	topic := c.GetHeader("X-Shopify-Topic")

	// 根据主题处理不同的 Webhook
	switch topic {
	case "products/create":
		// 处理产品创建事件
		c.JSON(http.StatusOK, gin.H{
			"message": "产品创建 Webhook 已处理",
			"data":    webhookData,
		})
	case "orders/create":
		// 处理订单创建事件
		c.JSON(http.StatusOK, gin.H{
			"message": "订单创建 Webhook 已处理",
			"data":    webhookData,
		})
	default:
		// 处理其他 Webhook 事件
		c.JSON(http.StatusOK, gin.H{
			"message": "Webhook 已处理",
			"topic":   topic,
			"data":    webhookData,
		})
	}
}

// GetShops 获取所有商店列表
func (h *ShopifyHandler) GetShops(c *gin.Context) {
	shops, err := h.shopifyService.GetAllShops()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("获取商店列表失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"shops": shops,
		"count": len(shops),
	})
}

// GetShop 获取单个商店信息
func (h *ShopifyHandler) GetShop(c *gin.Context) {
	shopName := c.Param("shop")
	if shopName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少商店名称",
		})
		return
	}

	shop, err := h.shopifyService.GetShopFromDatabase(shopName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "商店不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"shop": shop,
	})
} 