package main

import (
	"log"
	"os"

	"github.com/SHREYANSHx07/Restaurant_Managment_System/database"
	"github.com/SHREYANSHx07/Restaurant_Managment_System/middlewares"
	routes "github.com/SHREYANSHx07/Restaurant_Managment_System/routes"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

var foodCollection *mongo.Collection = database.OpenCollection(database.Client, "food")

func main() {
	// Check if SECRET_KEY is set (required for JWT authentication)
	if os.Getenv("SECRET_KEY") == "" {
		log.Fatal("ERROR: SECRET_KEY environment variable is not set. Please set it before running the application.")
	}
	
	port := os.Getenv("PORT")
	if port == "" {
		port = "9000"
	}
	router := gin.New()
	router.Use(gin.Logger())
	
	// Public routes (no authentication required)
	routes.UserRoutes(router)
	
	// Protected routes (authentication required)
	router.Use(middlewares.Authentication())
	routes.FoodRoutes(router)
	routes.InvoiceRoutes(router)
	routes.MenuRoutes(router)
	routes.OrderItemRoutes(router)
	routes.OrderRoutes(router)
	routes.TableRoutes(router)

	router.Run(":" + port)
}
