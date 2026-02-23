package main

import (
	"ecommerce-backend/config"
	"ecommerce-backend/database"
	"ecommerce-backend/routes"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	database.ConnectDatabase()
	routes.ProductRoutes(r, cfg)
	routes.CategoryRoutes(r, cfg)
	routes.CartRoutes(r, cfg)
	routes.OrderRoutes(r, cfg)
	routes.AuthRoutes(r, cfg)

	// Admin frontend
	r.GET("/admin", func(c *gin.Context) {
		c.HTML(http.StatusOK, "admin.html", nil)
	})
	r.LoadHTMLGlob("templates/*")

	r.Run(":" + cfg.ServerPort)
}
