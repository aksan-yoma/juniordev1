package router

import (
	"github.com/aksan-yoma/juniordev1/internal/delivery/http/handler"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// SetupRoutes configures all HTTP routes
func SetupRoutes(e *echo.Echo, productHandler *handler.ProductHandler) {
	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// API v1 routes
	v1 := e.Group("/api/v1")

	// Product routes
	products := v1.Group("/products")
	products.POST("", productHandler.CreateProduct)
	products.GET("", productHandler.GetAllProducts)
	products.GET("/:id", productHandler.GetProduct)
	products.PUT("/:id", productHandler.UpdateProduct)
	products.DELETE("/:id", productHandler.DeleteProduct)

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"status": "ok",
		})
	})
}
