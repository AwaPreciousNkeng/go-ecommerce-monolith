package controllers

import (
	"context"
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
		var product models.Product
		
		productCollection := database.OpenCollection("products", client)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		
		err := productCollection.FindOne(ctx, bson.M{"_id": productID}).Decode(&product)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		c.JSON(http.StatusOK, product)
	}
}

func GetProductsByCategory(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		category := c.Param("category")
		var products []models.Product

		productCollection := database.OpenCollection("products", client)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		cursor, err:= productCollection.Find(ctx, bson.M{"category": category})
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Products with the category "+category+" not found"})
			return
		}
		cursor.All(ctx, &products)

		c.JSON(http.StatusOK, products)
	}
}

func GetProductsByBrand(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		brand := c.Param("brand")
		var products []models.Product

		productCollection := database.OpenCollection("products", client)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		cursor, err:= productCollection.Find(ctx, bson.M{"brand": brand})
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Products with the brand "+brand+" not found"})
			return
		}
		cursor.All(ctx, &products)

		c.JSON(http.StatusOK, products)
	}
}