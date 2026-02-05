package router

import (
	"pos-gin-api/internal/module/category"
	"pos-gin-api/internal/module/inventory"
	"pos-gin-api/internal/module/products"

	"github.com/gin-gonic/gin"
)

type Container struct {
	CategoryHandler  *category.Handler
	InventoryHandler *inventory.Handler
	ProductsHandler  *products.Handler
}

type Server struct {
	Engine *gin.Engine
}

func NewServer() *Server {
	return &Server{
		Engine: gin.Default(),
	}
}

func RegisterRoutes(engine *gin.Engine, container *Container) {
	// Health check
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API routes
	api := engine.Group("/api/v1")
	{
		categories := api.Group("/categories")
		{
			categories.POST("", container.CategoryHandler.Create)
			categories.GET("", container.CategoryHandler.GetAll)
			categories.PUT("/:id", container.CategoryHandler.Update)
		}
		inventory := api.Group("/inventory")
		{
			inventory.POST("", container.InventoryHandler.CreateInventory)
			inventory.PUT("/:product_id/stock", container.InventoryHandler.UpdateStock)
		}
		products := api.Group("/products")
		{
			products.POST("", container.ProductsHandler.Create)
			products.GET("", container.ProductsHandler.GetAll)
			products.GET("/:id", container.ProductsHandler.GetById)
			products.PUT("/:id", container.ProductsHandler.Update)
		}
	}
}

func (s *Server) Run(addr string) error {
	return s.Engine.Run(addr)
}
