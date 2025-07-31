package models

import (
	"time"
)

// Shop 商店模型
type Shop struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ShopName    string    `json:"shop_name" gorm:"uniqueIndex;not null"`
	AccessToken string    `json:"access_token" gorm:"not null"`
	Scope       string    `json:"scope"`
	Email       string    `json:"email"`
	Domain      string    `json:"domain"`
	Province    string    `json:"province"`
	Country     string    `json:"country"`
	Phone       string    `json:"phone"`
	Address1    string    `json:"address1"`
	Zip         string    `json:"zip"`
	City        string    `json:"city"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	PrimaryLocale string  `json:"primary_locale"`
	Address2    string    `json:"address2"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Shop) TableName() string {
	return "shops"
} 