package main

import (
	"mistir/db"
	middlewares "mistir/middlewares"
	"mistir/routes"
	"mistir/services"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "mistir/docs" // Import generated docs
)

// @title Mistir API
// @version 1.0
// @description A confession-sharing platform for university students
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

func main() {
	// Set Gin to release mode to suppress debug warnings
	gin.SetMode(gin.ReleaseMode)

	db.InitDB()
	services.InitCloudinary()

	r := gin.Default()
	r.MaxMultipartMemory = 8 << 20 // 8 MB max file size

	// Set trusted proxies for security
	r.SetTrustedProxies([]string{"127.0.0.1"})

	r.Use(middlewares.RateLimiter())

	routes.ConfessionRoutes(r)

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Run(":8080")
}
