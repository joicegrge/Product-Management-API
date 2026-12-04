package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

// Product represents an item managed by the API. Its tags map JSON fields
// and define the validation Gin applies when binding a JSON request body.
type Product struct {
	// ProductName is the product's display name; it is required and at least 3 characters long.
	ProductName string `json:"productName" binding:"required,min=3"`
	// Description is a required explanation of the product.
	Description string `json:"description" binding:"required"`
	// Price is the product's price and must be greater than zero.
	Price float64 `json:"price" binding:"required,gt=0"`
	// Category is the product's required category label.
	Category string `json:"category" binding:"required"`
	// Stock is the number of units available and cannot be negative.
	Stock int `json:"stock" binding:"gte=0"`
	// Email is a required, syntactically valid contact email address.
	Email string `json:"email" binding:"required,email"`
}

// createProduct validates the submitted JSON and returns the accepted product.
// Product storage is intentionally not part of this handler yet.
func createProduct(c *gin.Context) {
	// Decode the request body into a Product and enforce its binding rules.
	var product Product
	if err := c.ShouldBindJSON(&product); err != nil {
		// Keep the response useful without returning validator or parser internals.
		c.JSON(400, gin.H{"error": "Invalid product data. Check the request body and required fields."})
		return
	}

	// Report that the product request was accepted and return its data.
	c.JSON(201, gin.H{
		"message": "Product created successfully",
		"product": product,
	})
}

func main() {
	// gin.Default installs Gin's logger and recovery middleware.
	router := gin.Default()

	// The health endpoint provides a simple check that the API is running.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Product Management API is running"})
	})

	// Register the product creation endpoint and delegate requests to its handler.
	router.POST("/products", createProduct)

	// Start the HTTP server on port 8080; log.Fatal reports startup errors.
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
