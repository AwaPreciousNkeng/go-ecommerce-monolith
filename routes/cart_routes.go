package routes

import (
	"github.com/AwaPreciousNkeng/ecommerce/controllers"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)


func CartRoutes(r *gin.Engine, client *mongo.Client) {
	cart := r.Group("api/v1/carts")
	{
		cart.POST("/add", controllers.AddToCart(client))
		cart.DELETE("/:id", controllers.DeleteCartItem(client))
	}
}