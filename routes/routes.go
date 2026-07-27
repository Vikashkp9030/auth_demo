package routes

import (
	"authDemo/handler"

	"github.com/gin-gonic/gin"
)

func RegisterProductRoutes(router *gin.Engine, productHandler *handler.ProductHandler) {
	productRoutes := router.Group("/products")
	{
		productRoutes.POST("/", productHandler.Create)
		productRoutes.GET("/", productHandler.GetAll)
		productRoutes.GET("/:id", productHandler.GetByID)
		productRoutes.PUT("/:id", productHandler.Update)
		productRoutes.DELETE("/:id", productHandler.Delete)
	}

}
