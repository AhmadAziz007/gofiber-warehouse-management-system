package models

import (
	"time"
)

type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Status      string    `json:"status"`
	Barcode     string    `json:"barcode"    gorm:"uniqueIndex;size:20"`
	Title       string    `json:"title"`
	Stock       float64   `json:"stock"      validate:"gte=0"`
	Location    string    `json:"location"   validate:"max=50"`
	Price       float64   `json:"price"      validate:"gte=0"`
	SellPrice   float64   `json:"sell_price" validate:"gte=0"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Product) TableName() string {
	return "products"
}