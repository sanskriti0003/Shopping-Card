package models

import (
	"time"

	"gorm.io/gorm"
)

type Item struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null"`
	Status    string    `json:"status" gorm:"default:'active'"`
	CreatedAt time.Time `json:"created_at"`
}

type ItemCreateRequest struct {
	Name string `json:"name" binding:"required"`
}

func (Item) TableName() string {
	return "items"
}

func AutoMigrateItem(db *gorm.DB) error {
	return db.AutoMigrate(&Item{})
}
