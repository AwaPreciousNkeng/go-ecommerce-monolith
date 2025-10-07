package routes

import (
	"github.com/AwaPreciousNkeng/ecommerce/controllers"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func ProductRoutes(incomingRoutes *gin.Engine, client *mongo.Client) {
	product := incomingRoutes.Group("/api/v1/products")
	{
		product.POST("/", controllers.CreateProduct(client))
		product.GET("/", controllers.GetAllProducts(client))
		product.GET("/:id", controllers.GetProductById(client))
		product.GET("/category/:category", controllers.GetProductsByCategory(client))
		product.GET("/brand/:brand", controllers.GetProductsByBrand(client))
		// product.PUT("/:id", controllers.)

	}
}