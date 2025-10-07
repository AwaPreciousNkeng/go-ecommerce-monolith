package routes

import (
	"github.com/AwaPreciousNkeng/ecommerce/controllers"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)


func OrderRoutes(r *gin.Engine, client *mongo.Client) {
	order := r.Group("api/v1/orders") 
	{
		order.POST("/", controllers.CreateOrder(client))
	}
}