package controllers

import (
	"context"
	"hash/crc32"
	"net/http"
	"time"

	"github.com/AwaPreciousNkeng/ecommerce/database"
	"github.com/AwaPreciousNkeng/ecommerce/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)


func CreateProduct(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var product models.Product
		if err := c.ShouldBindJSON(&product); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		product.CreatedAt = time.Now()
		product.UpdatedAt = time.Now()

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		productCollection := database.OpenCollection("products", client)
		_, err := productCollection.InsertOne(ctx, product)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create Product"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "Product added successfully"})

	}
}

func GetAllProducts(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		productCollection := database.OpenCollection("products", client)
		cursor, err := productCollection.Find(ctx, bson.M{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve products from Database"})
			return
		} 
		defer cursor.Close(ctx)

		var products []models.Product
		if err := cursor.All(ctx, &products); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse products"})
			return
		}

		c.JSON(http.StatusOK, products)
	}
}

func GetProductById(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		productID := c.Param("id")

		productCollection := database.OpenCollection("products", client)
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		var product models.Product
		err := productCollection.FindOne(ctx, bson.M{})
	}
}