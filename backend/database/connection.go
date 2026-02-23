package database

import (
	"log"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"ecommerce-backend/models"
)

var DB *gorm.DB

func ConnectDatabase() {
	database, err := gorm.Open(sqlite.Open("ecommerce.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	// Auto migrate all model
	err = database.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Product{},
		&models.Cart{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Create default admin user if not exists
	var admin models.User
	if err := database.Where("role = ?", "admin").First(&admin).Error; err != nil {
		// Generate bcrypt hash for "admin123"
		hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		admin = models.User{
			Email:    "admin@example.com",
			Password: string(hash),
			Name:     "Admin",
			Role:     "admin",
		}
		database.Create(&admin)
		log.Println("Default admin user created: admin@example.com / admin123")
	}

	// Create default category if not exists
	var category models.Category
	if err := database.Where("name = ?", "Uncategorized").First(&category).Error; err != nil {
		category = models.Category{
			Name: "Uncategorized",
			Slug: "uncategorized",
		}
		database.Create(&category)
	}

	DB = database
	log.Println("Database connected and migrated successfully")
}
