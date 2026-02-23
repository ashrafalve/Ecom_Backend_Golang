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

func OrderRoutes(r *gin.Engine, cfg *config.Config) {
	// Protected routes
	orders := r.Group("/api/orders")
	orders.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		orders.GET("", GetOrders)
		orders.POST("", CreateOrder)
		orders.GET("/:id", GetOrder)
		orders.GET("/status/:id", GetOrderStatus)
	}

	// Admin routes
	adminOrders := r.Group("/api/admin/orders")
	adminOrders.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	adminOrders.Use(middleware.AdminOnly())
	{
		adminOrders.GET("", GetAllOrders)
		adminOrders.PUT("/:id/status", UpdateOrderStatus)
	}
}

func GetOrders(c *gin.Context) {
	userID := c.GetUint("user_id")
	var orders []models.Order
	if err := database.DB.Preload("Items.Product").Where("user_id = ?", userID).Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}

func GetOrder(c *gin.Context) {
	userID := c.GetUint("user_id")
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var order models.Order
	if err := database.DB.Preload("Items.Product").Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}
	c.JSON(http.StatusOK, order)
}

func GetOrderStatus(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var order models.Order
	if err := database.DB.First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": order.ID, "status": order.Status})
}

func CreateOrder(c *gin.Context) {
	userID := c.GetUint("user_id")

	var input struct {
		ShippingAddress string `json:"shipping_address" binding:"required"`
		Phone           string `json:"phone" binding:"required"`
		Notes           string `json:"notes"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user's cart
	var cart models.Cart
	if err := database.DB.Preload("Items.Product").Where("user_id = ?", userID).First(&cart).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cart not found"})
		return
	}

	if len(cart.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cart is empty"})
		return
	}

	// Calculate total and create order
	var total float64
	var orderItems []models.OrderItem

	for _, item := range cart.Items {
		// Check stock
		if item.Product.Stock < item.Quantity {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient stock for " + item.Product.Name})
			return
		}

		total += item.Price * float64(item.Quantity)
		orderItems = append(orderItems, models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Price,
		})

		// Reduce stock
		item.Product.Stock -= item.Quantity
		database.DB.Save(&item.Product)
	}

	order := models.Order{
		UserID:          userID,
		Items:           orderItems,
		Total:           total,
		Status:          "pending",
		ShippingAddress: input.ShippingAddress,
		Phone:           input.Phone,
		Notes:           input.Notes,
	}

	if err := database.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	// Clear cart
	database.DB.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{})

	c.JSON(http.StatusCreated, order)
}

func GetAllOrders(c *gin.Context) {
	var orders []models.Order
	if err := database.DB.Preload("User").Preload("Items.Product").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}

func UpdateOrderStatus(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var input struct {
		Status string `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate status
	validStatuses := map[string]bool{
		"pending":    true,
		"processing": true,
		"shipped":    true,
		"delivered":  true,
		"cancelled":  true,
	}

	if !validStatuses[input.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status"})
		return
	}

	var order models.Order
	if err := database.DB.First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	// If cancelling, restore stock
	if input.Status == "cancelled" && order.Status != "cancelled" {
		var items []models.OrderItem
		database.DB.Where("order_id = ?", order.ID).Find(&items)
		for _, item := range items {
			var product models.Product
			database.DB.First(&product, item.ProductID)
			product.Stock += item.Quantity
			database.DB.Save(&product)
		}
	}

	order.Status = input.Status
	database.DB.Save(&order)

	c.JSON(http.StatusOK, order)
}
