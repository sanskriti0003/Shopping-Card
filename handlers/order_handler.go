package handlers

import (
	"net/http"
	"time"

	"shopping-cart/config"
	"shopping-cart/models"

	"github.com/gin-gonic/gin"
)

func CreateOrder(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req models.OrderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDUint := userID.(uint)

	// Verify cart exists and belongs to user
	var cart models.Cart
	if err := config.DB.Where("id = ? AND user_id = ?", req.CartID, userIDUint).First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart not found or doesn't belong to user"})
		return
	}

	// Check if cart has items
	var cartItemsCount int64
	config.DB.Model(&models.CartItem{}).Where("cart_id = ?", cart.ID).Count(&cartItemsCount)
	if cartItemsCount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cart is empty"})
		return
	}

	// Create order
	order := models.Order{
		CartID:    cart.ID,
		UserID:    userIDUint,
		CreatedAt: time.Now(),
	}

	if err := config.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	// Mark cart as completed
	cart.Status = "completed"
	config.DB.Save(&cart)

	// Fetch order with relations
	config.DB.Preload("Cart").Preload("Cart.CartItems.Item").Preload("User").First(&order, order.ID)

	c.JSON(http.StatusCreated, order)
}

func ListOrders(c *gin.Context) {
	var orders []models.Order
	if err := config.DB.Preload("Cart").Preload("Cart.CartItems.Item").Preload("User").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch orders"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

func GetUserOrders(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userIDUint := userID.(uint)

	var orders []models.Order
	if err := config.DB.Preload("Cart").Preload("Cart.CartItems.Item").Where("user_id = ?", userIDUint).Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch orders"})
		return
	}

	c.JSON(http.StatusOK, orders)
}
