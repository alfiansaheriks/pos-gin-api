package router

import (
	"pos-gin-api/internal/module/category"

	"github.com/gin-gonic/gin"
)

type Container struct {
	CategoryHandler *category.Handler
}

func SetupRouter(container *Container) *gin.Engine {
	r := gin.Default()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		categories := api.Group("/categories")
		{
			categories.POST("", container.CategoryHandler.Create)
			categories.GET("", container.CategoryHandler.GetAll)
			categories.PUT("/:id", container.CategoryHandler.Update)
		}
	}

	return r
}
