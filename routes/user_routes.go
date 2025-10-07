package routes

import (
	"github.com/AwaPreciousNkeng/ecommerce/controllers"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)


func UserRoutes(incomingRoutes *gin.Engine, client *mongo.Client) {
	user:=incomingRoutes.Group("/api/v1/users")
	{
		user.POST("/signup", controllers.RegisterUser(client))
		user.POST("/login", controllers.LoginUser(client))
		user.POST("/logout", controllers.LogoutHandler(client))

		user.PUT("/update/:id", controllers.UpdateUser(client))

		// user.GET("/:id", controllers.)
	}
}