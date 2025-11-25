package models

import (
	"time"

	"gorm.io/gorm"
)

type Cart struct {
	ID        uint       `json:"id" gorm:"primaryKey"`
	UserID    uint       `json:"user_id" gorm:"not null"`
	Name      string     `json:"name"`
	Status    string     `json:"status" gorm:"default:'active'"`
	CartItems []CartItem `json:"cart_items" gorm:"foreignKey:CartID"`
	CreatedAt time.Time  `json:"created_at"`
}

type CartItem struct {
	CartID    uint      `json:"cart_id" gorm:"primaryKey"`
	ItemID    uint      `json:"item_id" gorm:"primaryKey"`
	Item      Item      `json:"item" gorm:"foreignKey:ItemID"`
	CreatedAt time.Time `json:"created_at"`
}

type CartCreateRequest struct {
	ItemIDs []uint `json:"item_ids" binding:"required"`
}

func (Cart) TableName() string {
	return "carts"
}

func (CartItem) TableName() string {
	return "cart_items"
}

func AutoMigrateCart(db *gorm.DB) error {
	if err := db.AutoMigrate(&Cart{}); err != nil {
		return err
	}
	return db.AutoMigrate(&CartItem{})
}
