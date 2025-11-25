package models

import (
	"time"

	"gorm.io/gorm"
)

type Order struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CartID    uint      `json:"cart_id" gorm:"not null"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	Cart      Cart      `json:"cart" gorm:"foreignKey:CartID"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
	CreatedAt time.Time `json:"created_at"`
}

type OrderCreateRequest struct {
	CartID uint `json:"cart_id" binding:"required"`
}

func (Order) TableName() string {
	return "orders"
}

func AutoMigrateOrder(db *gorm.DB) error {
	return db.AutoMigrate(&Order{})
}
