package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/AwaPreciousNkeng/ecommerce/database"
	"github.com/AwaPreciousNkeng/ecommerce/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func CreateOrder(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var order models.Order
		if err := c.ShouldBindJSON(&order); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order data"})
			return
		}

		order.CreatedAt = time.Now()
		order.UpdatedAt = time.Now()

		orderCollection := database.OpenCollection("orders", client)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		_, err := orderCollection.InsertOne(ctx, order)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		}

		c.JSON(http.StatusCreated, gin.H{"Message": "Order plcaed successfully"})
	}
}