package handlers

import (
	"net/http"
	"time"

	"shopping-cart/config"
	"shopping-cart/models"

	"github.com/gin-gonic/gin"
)

func CreateCart(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req models.CartCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDUint := userID.(uint)

	// Check if user already has an active cart
	var existingCart models.Cart
	if err := config.DB.Where("user_id = ? AND status = ?", userIDUint, "active").First(&existingCart).Error; err == nil {
		// User has existing cart, update it
		// Clear existing cart items
		config.DB.Where("cart_id = ?", existingCart.ID).Delete(&models.CartItem{})

		// Add new items
		for _, itemID := range req.ItemIDs {
			// Verify item exists
			var item models.Item
			if err := config.DB.First(&item, itemID).Error; err != nil {
				continue
			}

			cartItem := models.CartItem{
				CartID:    existingCart.ID,
				ItemID:    itemID,
				CreatedAt: time.Now(),
			}
			config.DB.Create(&cartItem)
		}

		// Update user's cart_id
		var user models.User
		config.DB.First(&user, userIDUint)
		user.CartID = existingCart.ID
		config.DB.Save(&user)

		// Fetch cart with items
		config.DB.Preload("CartItems.Item").First(&existingCart, existingCart.ID)

		c.JSON(http.StatusOK, existingCart)
		return
	}

	// Create new cart
	cart := models.Cart{
		UserID:    userIDUint,
		Name:      "Cart",
		Status:    "active",
		CreatedAt: time.Now(),
	}

	if err := config.DB.Create(&cart).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create cart"})
		return
	}

	// Add items to cart
	for _, itemID := range req.ItemIDs {
		// Verify item exists
		var item models.Item
		if err := config.DB.First(&item, itemID).Error; err != nil {
			continue
		}

		cartItem := models.CartItem{
			CartID:    cart.ID,
			ItemID:    itemID,
			CreatedAt: time.Now(),
		}
		config.DB.Create(&cartItem)
	}

	// Update user's cart_id
	var user models.User
	config.DB.First(&user, userIDUint)
	user.CartID = cart.ID
	config.DB.Save(&user)

	// Fetch cart with items
	config.DB.Preload("CartItems.Item").First(&cart, cart.ID)

	c.JSON(http.StatusCreated, cart)
}

func ListCarts(c *gin.Context) {
	var carts []models.Cart
	if err := config.DB.Preload("CartItems.Item").Find(&carts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch carts"})
		return
	}

	c.JSON(http.StatusOK, carts)
}

func GetUserCart(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userIDUint := userID.(uint)

	var cart models.Cart
	if err := config.DB.Preload("CartItems.Item").Where("user_id = ? AND status = ?", userIDUint, "active").First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart not found"})
		return
	}

	c.JSON(http.StatusOK, cart)
}
