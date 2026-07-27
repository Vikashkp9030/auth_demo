package main

import (
	"authDemo/database"
	"authDemo/handler"
	"authDemo/repository"
	"authDemo/routes"
	"authDemo/service"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {

	// Connect Database
	err := database.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}

	//  Injection
	productRepository := repository.NewProductRepository()
	productService := service.NewProductService(productRepository)
	productHandler := handler.NewProductHandler(productService)

	// Gin Router
	router := gin.Default()

	// Register Routes
	routes.RegisterProductRoutes(router, productHandler)
	routes.RegisterAuthRoutes(router, handler.NewAuthHandler(service.NewAuthService(repository.NewAuthRepository())))

	log.Println("🚀 Server started on :8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
