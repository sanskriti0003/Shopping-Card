package config

import (
	"fmt"
	"log"

	"shopping-cart/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() error {
	var err error

	// Use SQLite - no external database server needed (pure Go implementation)
	DB, err = gorm.Open(sqlite.Open("shopping_cart.db"), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %v", err)
	}

	log.Println("Connected to SQLite database: shopping_cart.db")

	// Auto migrate all models
	if err := models.AutoMigrateUser(DB); err != nil {
		return fmt.Errorf("failed to migrate User: %v", err)
	}
	if err := models.AutoMigrateItem(DB); err != nil {
		return fmt.Errorf("failed to migrate Item: %v", err)
	}
	if err := models.AutoMigrateCart(DB); err != nil {
		return fmt.Errorf("failed to migrate Cart: %v", err)
	}
	if err := models.AutoMigrateOrder(DB); err != nil {
		return fmt.Errorf("failed to migrate Order: %v", err)
	}

	log.Println("Database migration completed successfully")

	// Seed some initial items if no items exist
	var itemCount int64
	DB.Model(&models.Item{}).Count(&itemCount)
	if itemCount == 0 {
		seedItems()
	}

	return nil
}

func seedItems() {
	items := []models.Item{
		{Name: "Laptop", Status: "active"},
		{Name: "Mouse", Status: "active"},
		{Name: "Keyboard", Status: "active"},
		{Name: "Monitor", Status: "active"},
		{Name: "Headphones", Status: "active"},
		{Name: "Webcam", Status: "active"},
		{Name: "USB Cable", Status: "active"},
		{Name: "Phone Stand", Status: "active"},
	}

	for _, item := range items {
		DB.Create(&item)
	}
	log.Println("Seeded initial items into database")
}

func GetDB() *gorm.DB {
	return DB
}
