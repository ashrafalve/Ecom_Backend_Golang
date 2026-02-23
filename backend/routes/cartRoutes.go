package routes

import (
	"ecommerce-backend/config"
	"ecommerce-backend/database"
	"ecommerce-backend/middleware"
	"ecommerce-backend/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CartRoutes(r *gin.Engine, cfg *config.Config) {
	cart := r.Group("/api/cart")
	cart.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		cart.GET("", GetCart)
		cart.POST("/items", AddToCart)
		cart.PUT("/items/:id", UpdateCartItem)
		cart.DELETE("/items/:id", RemoveCartItem)
		cart.DELETE("/clear", ClearCart)
	}
}

func GetCart(c *gin.Context) {
	userID := c.GetUint("user_id")

	var cart models.Cart
	if err := database.DB.Preload("Items.Product").Where("user_id = ?", userID).First(&cart).Error; err != nil {
		// Create cart if doesn't exist
		cart = models.Cart{UserID: userID}
		database.DB.Create(&cart)
	}

	// Calculate total
	var total float64
	for _, item := range cart.Items {
		total += item.Price * float64(item.Quantity)
	}

	c.JSON(http.StatusOK, gin.H{
		"cart":  cart,
		"total": total,
	})
}

func AddToCart(c *gin.Context) {
	userID := c.GetUint("user_id")

	var input struct {
		ProductID uint `json:"product_id" binding:"required"`
		Quantity  int  `json:"quantity" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get product
	var product models.Product
	if err := database.DB.First(&product, input.ProductID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// Check stock
	if product.Stock < input.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient stock"})
		return
	}

	// Get or create cart
	var cart models.Cart
	if err := database.DB.Where("user_id = ?", userID).First(&cart).Error; err != nil {
		cart = models.Cart{UserID: userID}
		database.DB.Create(&cart)
	}

	// Check if item already in cart
	var existingItem models.CartItem
	if err := database.DB.Where("cart_id = ? AND product_id = ?", cart.ID, input.ProductID).First(&existingItem).Error; err == nil {
		// Update quantity
		newQty := existingItem.Quantity + input.Quantity
		if product.Stock < newQty {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient stock for total quantity"})
			return
		}
		existingItem.Quantity = newQty
		database.DB.Save(&existingItem)
		c.JSON(http.StatusOK, existingItem)
		return
	}

	// Add new item
	cartItem := models.CartItem{
		CartID:    cart.ID,
		ProductID: input.ProductID,
		Quantity:  input.Quantity,
		Price:     product.Price,
	}

	database.DB.Create(&cartItem)
	c.JSON(http.StatusCreated, cartItem)
}

func UpdateCartItem(c *gin.Context) {
	userID := c.GetUint("user_id")
	itemID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var input struct {
		Quantity int `json:"quantity" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get cart
	var cart models.Cart
	if err := database.DB.Where("user_id = ?", userID).First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart not found"})
		return
	}

	// Update item
	var item models.CartItem
	if err := database.DB.Where("id = ? AND cart_id = ?", itemID, cart.ID).First(&item).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	// Check stock
	var product models.Product
	database.DB.First(&product, item.ProductID)
	if product.Stock < input.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient stock"})
		return
	}

	item.Quantity = input.Quantity
	database.DB.Save(&item)
	c.JSON(http.StatusOK, item)
}

func RemoveCartItem(c *gin.Context) {
	userID := c.GetUint("user_id")
	itemID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	// Get cart
	var cart models.Cart
	if err := database.DB.Where("user_id = ?", userID).First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart not found"})
		return
	}

	// Delete item
	if err := database.DB.Where("id = ? AND cart_id = ?", itemID, cart.ID).Delete(&models.CartItem{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete item"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item removed from cart"})
}

func ClearCart(c *gin.Context) {
	userID := c.GetUint("user_id")

	// Get cart
	var cart models.Cart
	if err := database.DB.Where("user_id = ?", userID).First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart not found"})
		return
	}

	// Clear all items
	database.DB.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{})
	c.JSON(http.StatusOK, gin.H{"message": "Cart cleared"})
}
