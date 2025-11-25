package routes

import (
	"shopping-cart/handlers"
	"shopping-cart/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// User endpoints
	r.POST("/users", handlers.CreateUser)
	r.GET("/users", handlers.ListUsers)
	r.POST("/users/login", handlers.LoginUser)

	// Item endpoints
	r.POST("/items", handlers.CreateItem)
	r.GET("/items", handlers.ListItems)

	// Cart endpoints (require authentication)
	cartRoutes := r.Group("/carts")
	cartRoutes.Use(middleware.AuthMiddleware())
	{
		cartRoutes.POST("", handlers.CreateCart)
		cartRoutes.GET("/me", handlers.GetUserCart)
	}
	r.GET("/carts", handlers.ListCarts) // Admin endpoint, no auth for listing

	// Order endpoints (require authentication)
	orderRoutes := r.Group("/orders")
	orderRoutes.Use(middleware.AuthMiddleware())
	{
		orderRoutes.POST("", handlers.CreateOrder)
		orderRoutes.GET("/me", handlers.GetUserOrders)
	}
	r.GET("/orders", handlers.ListOrders) // Admin endpoint, no auth for listing
}



