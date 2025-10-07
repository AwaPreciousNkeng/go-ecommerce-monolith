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


func AddToCart(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var cartItem models.Cart

		if err := c.ShouldBindJSON(&cartItem); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid cart data"})
			return
		}

		cartCollection := database.OpenCollection("carts", client)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		_, err := cartCollection.InsertOne(ctx, cartItem)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add to cart"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "Item created successfully"})
	}
}

func DeleteCartItem(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		itemId := c.Param("_id")
		var cartItem models.CartItem 


		cartCollection := database.OpenCollection("carts", client)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		err := cartCollection.FindOneAndDelete(ctx, gin.H{"_id": itemId}).Decode(&cartItem)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Cart Item not found"})
		}
	}
}