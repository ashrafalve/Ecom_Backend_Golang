package routes

import (
	"ecommerce-backend/config"
	"ecommerce-backend/database"
	"ecommerce-backend/middleware"
	"ecommerce-backend/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func ProductRoutes(r *gin.Engine, cfg *config.Config) {
	// Public routes
	r.GET("/api/products", GetProducts)
	r.GET("/api/products/:id", GetProduct)

	// Protected admin routes
	admin := r.Group("/api/admin/products")
	admin.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	admin.Use(middleware.AdminOnly())
	{
		admin.POST("", CreateProduct)
		admin.PUT("/:id", UpdateProduct)
		admin.DELETE("/:id", DeleteProduct)
	}
}

func GetProducts(c *gin.Context) {
	var products []models.Product
	query := database.DB.Preload("Category")

	// Filter by category
	if categoryID := c.Query("category_id"); categoryID != "" {
		cid, _ := strconv.ParseUint(categoryID, 10, 32)
		query = query.Where("category_id = ?", cid)
	}

	// Filter by active status
	if active := c.Query("active"); active != "" {
		query = query.Where("is_active = ?", active == "true")
	}

	// Search
	if search := c.Query("search"); search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	var total int64
	database.DB.Model(&models.Product{}).Count(&total)

	if err := query.Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

func GetProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var product models.Product
	if err := database.DB.Preload("Category").First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}
	c.JSON(http.StatusOK, product)
}

func CreateProduct(c *gin.Context) {
	var input struct {
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Price       float64 `json:"price" binding:"required,min=0"`
		Stock       int     `json:"stock"`
		ImageURL    string  `json:"image_url"`
		CategoryID  *uint   `json:"category_id"`
		IsActive    bool    `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate unique slug from name
	slug := strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))
	// Add random suffix if slug exists
	var count int64
	database.DB.Model(&models.Product{}).Where("slug LIKE ?", slug+"%").Count(&count)
	if count > 0 {
		slug = slug + "-" + strconv.FormatInt(count+1, 10)
	}

	product := models.Product{
		Name:        input.Name,
		Slug:        slug,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
		ImageURL:    input.ImageURL,
		CategoryID:  input.CategoryID,
		IsActive:    input.IsActive,
	}

	if input.Stock == 0 {
		product.Stock = 0
	}
	if !input.IsActive {
		product.IsActive = true
	}

	if err := database.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
		return
	}

	c.JSON(http.StatusCreated, product)
}

func UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var product models.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	var input struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		Stock       int     `json:"stock"`
		ImageURL    string  `json:"image_url"`
		CategoryID  *uint   `json:"category_id"`
		IsActive    *bool   `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := make(map[string]interface{})

	if input.Name != "" {
		newSlug := strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))
		// Check if slug exists and is not current product
		if newSlug != product.Slug {
			var count int64
			database.DB.Model(&models.Product{}).Where("slug = ? AND id != ?", newSlug, id).Count(&count)
			if count > 0 {
				newSlug = newSlug + "-" + strconv.FormatUint(uint64(id), 10)
			}
		}
		updates["name"] = input.Name
		updates["slug"] = newSlug
	}
	if input.Description != "" {
		updates["description"] = input.Description
	}
	if input.Price > 0 {
		updates["price"] = input.Price
	}
	if input.Stock >= 0 {
		updates["stock"] = input.Stock
	}
	if input.ImageURL != "" {
		updates["image_url"] = input.ImageURL
	}
	if input.CategoryID != nil {
		updates["category_id"] = *input.CategoryID
	}
	if input.IsActive != nil {
		updates["is_active"] = *input.IsActive
	}

	if err := database.DB.Model(&product).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update product"})
		return
	}

	database.DB.Preload("Category").First(&product, id)
	c.JSON(http.StatusOK, product)
}

func DeleteProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := database.DB.Delete(&models.Product{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete product"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product deleted"})
}
