package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config 应用配置结构体
type Config struct {
	// Shopify 配置
	Shopify ShopifyConfig
	// 服务器配置
	Server ServerConfig
	// 日志配置
	Log LogConfig
	// 数据库配置
	Database DatabaseConfig
}

// ShopifyConfig Shopify 相关配置
type ShopifyConfig struct {
	APIKey      string
	APISecret   string
	RedirectURL string
	Scope       string
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port string
	Host string
}

// LogConfig 日志配置
type LogConfig struct {
	Level string
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
}

// Load 加载配置文件
func Load() *Config {
	// 尝试加载 .env 文件
	if err := godotenv.Load(); err != nil {
		log.Println("警告: 未找到 .env 文件，使用环境变量")
	}

	return &Config{
		Shopify: ShopifyConfig{
			APIKey:      getEnv("SHOPIFY_API_KEY", ""),
			APISecret:   getEnv("SHOPIFY_API_SECRET", ""),
			RedirectURL: getEnv("SHOPIFY_REDIRECT_URL", ""),
			Scope:       getEnv("SHOPIFY_SCOPE", "read_products,read_orders"),
		},
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
		},
		Log: LogConfig{
			Level: getEnv("LOG_LEVEL", "info"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			Name:     getEnv("DB_NAME", "shopify_app"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
		},
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetPort 获取服务器端口号
func (c *Config) GetPort() int {
	port, err := strconv.Atoi(c.Server.Port)
	if err != nil {
		return 8080
	}
	return port
} 