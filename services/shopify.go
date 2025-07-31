package services

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bold-commerce/go-shopify/v4"
	"roai-go/config"
	"roai-go/database"
	"roai-go/models"
	"gorm.io/gorm"
)

// ShopifyService Shopify 服务结构体
type ShopifyService struct {
	app    *goshopify.App
	config *config.Config
}

// NewShopifyService 创建新的 Shopify 服务实例
func NewShopifyService(cfg *config.Config) *ShopifyService {
	// 创建 Shopify 应用配置
	app := &goshopify.App{
		ApiKey:      cfg.Shopify.APIKey,
		ApiSecret:   cfg.Shopify.APISecret,
		RedirectUrl: cfg.Shopify.RedirectURL,
		Scope:       cfg.Shopify.Scope,
	}

	return &ShopifyService{
		app:    app,
		config: cfg,
	}
}

// GetAuthorizationURL 获取授权 URL
// shopName: 商店名称 (例如: my-store.myshopify.com)
// state: 状态参数，用于防止 CSRF 攻击
func (s *ShopifyService) GetAuthorizationURL(shopName, state string) (string, error) {
	return s.app.AuthorizeUrl(shopName, state)
}

// VerifyAuthorizationURL 验证授权 URL 的签名
func (s *ShopifyService) VerifyAuthorizationURL(r *http.Request) (bool, error) {
	return s.app.VerifyAuthorizationURL(r.URL)
}

// GetAccessToken 获取访问令牌
// shopName: 商店名称
// code: 授权码
func (s *ShopifyService) GetAccessToken(shopName, code string) (string, error) {
	ctx := context.Background()
	accessToken, err := s.app.GetAccessToken(ctx, shopName, code)
	if err != nil {
		return "", err
	}

	// 保存或更新商店信息到数据库
	if err := s.saveShopToDatabase(shopName, accessToken); err != nil {
		return "", fmt.Errorf("保存商店信息失败: %w", err)
	}

	return accessToken, nil
}

// saveShopToDatabase 保存商店信息到数据库
func (s *ShopifyService) saveShopToDatabase(shopName, accessToken string) error {
	db := database.GetDB()
	if db == nil {
		// 数据库未连接，跳过保存
		return nil
	}
	
	// 检查商店是否已存在
	var shop models.Shop
	result := db.Where("shop_name = ?", shopName).First(&shop)
	
	if result.Error == gorm.ErrRecordNotFound {
		// 创建新商店记录
		shop = models.Shop{
			ShopName:    shopName,
			AccessToken: accessToken,
			Scope:       s.config.Shopify.Scope,
		}
		return db.Create(&shop).Error
	} else if result.Error != nil {
		return result.Error
	}
	
	// 更新现有商店记录
	shop.AccessToken = accessToken
	shop.Scope = s.config.Shopify.Scope
	return db.Save(&shop).Error
}

// NewClient 创建新的 Shopify API 客户端
// shopName: 商店名称
// accessToken: 访问令牌
func (s *ShopifyService) NewClient(shopName, accessToken string) (*goshopify.Client, error) {
	// 创建客户端，支持重试机制
	client, err := goshopify.NewClient(*s.app, shopName, accessToken, goshopify.WithRetry(3))
	if err != nil {
		return nil, fmt.Errorf("创建 Shopify 客户端失败: %w", err)
	}
	return client, nil
}

// GetProductCount 获取产品数量
func (s *ShopifyService) GetProductCount(client *goshopify.Client) (int, error) {
	ctx := context.Background()
	return client.Product.Count(ctx, nil)
}

// GetProducts 获取产品列表
// limit: 限制返回的产品数量
func (s *ShopifyService) GetProducts(client *goshopify.Client, limit int) ([]goshopify.Product, error) {
	ctx := context.Background()
	options := goshopify.ProductListOptions{
		ListOptions: goshopify.ListOptions{
			Limit: limit,
		},
	}
	return client.Product.List(ctx, options)
}

// GetProduct 根据 ID 获取单个产品
func (s *ShopifyService) GetProduct(client *goshopify.Client, productID int) (*goshopify.Product, error) {
	ctx := context.Background()
	return client.Product.Get(ctx, uint64(productID), nil)
}

// CreateProduct 创建新产品
func (s *ShopifyService) CreateProduct(client *goshopify.Client, product *goshopify.Product) (*goshopify.Product, error) {
	ctx := context.Background()
	return client.Product.Create(ctx, *product)
}

// UpdateProduct 更新产品
func (s *ShopifyService) UpdateProduct(client *goshopify.Client, product *goshopify.Product) (*goshopify.Product, error) {
	ctx := context.Background()
	return client.Product.Update(ctx, *product)
}

// DeleteProduct 删除产品
func (s *ShopifyService) DeleteProduct(client *goshopify.Client, productID int) error {
	ctx := context.Background()
	return client.Product.Delete(ctx, uint64(productID))
}

// GetOrderCount 获取订单数量
func (s *ShopifyService) GetOrderCount(client *goshopify.Client) (int, error) {
	ctx := context.Background()
	return client.Order.Count(ctx, nil)
}

// GetOrders 获取订单列表
// limit: 限制返回的订单数量
func (s *ShopifyService) GetOrders(client *goshopify.Client, limit int) ([]goshopify.Order, error) {
	ctx := context.Background()
	options := goshopify.OrderListOptions{
		ListOptions: goshopify.ListOptions{
			Limit: limit,
		},
	}
	return client.Order.List(ctx, options)
}

// GetOrder 根据 ID 获取单个订单
func (s *ShopifyService) GetOrder(client *goshopify.Client, orderID int) (*goshopify.Order, error) {
	ctx := context.Background()
	return client.Order.Get(ctx, uint64(orderID), nil)
}

// VerifyWebhookRequest 验证 Webhook 请求
func (s *ShopifyService) VerifyWebhookRequest(r *http.Request) bool {
	return s.app.VerifyWebhookRequest(r)
}

// GetShopFromDatabase 从数据库获取商店信息
func (s *ShopifyService) GetShopFromDatabase(shopName string) (*models.Shop, error) {
	db := database.GetDB()
	if db == nil {
		return nil, fmt.Errorf("数据库未连接")
	}
	var shop models.Shop
	result := db.Where("shop_name = ?", shopName).First(&shop)
	if result.Error != nil {
		return nil, result.Error
	}
	return &shop, nil
}

// GetAllShops 获取所有商店
func (s *ShopifyService) GetAllShops() ([]models.Shop, error) {
	db := database.GetDB()
	if db == nil {
		return nil, fmt.Errorf("数据库未连接")
	}
	var shops []models.Shop
	result := db.Find(&shops)
	if result.Error != nil {
		return nil, result.Error
	}
	return shops, nil
} 