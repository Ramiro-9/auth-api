package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Ramiro-9/auth-api/config"
	_ "github.com/Ramiro-9/auth-api/docs"
	"github.com/Ramiro-9/auth-api/internal/handlers"
	"github.com/Ramiro-9/auth-api/internal/middleware"
	"github.com/Ramiro-9/auth-api/internal/models"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/ulule/limiter/v3"
)

// @title           Auth API
// @version         1.0
// @description     API de autenticación completa con JWT, roles, 2FA y recuperación de contraseña.
// @host            localhost:8080
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Ingresá el token así: Bearer <tu_token>
func main() {
	config.Load()
	models.Connect()
	models.Migrate()

	r := gin.Default()

	generalLimit := limiter.Rate{Period: 1 * time.Minute, Limit: 60}
	authLimit := limiter.Rate{Period: 1 * time.Minute, Limit: 10}

	r.Use(middleware.RateLimiter(generalLimit))

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	auth := r.Group("/auth")
	auth.Use(middleware.RateLimiter(authLimit))
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
		auth.POST("/refresh", handlers.Refresh)
		auth.POST("/forgot-password", handlers.ForgotPassword)
		auth.POST("/reset-password", handlers.ResetPassword)

		protected := auth.Group("/")
		protected.Use(middleware.AuthRequired())
		{
			protected.GET("/me", handlers.Me)
			protected.POST("/logout", handlers.Logout)
			protected.PUT("/change-password", handlers.ChangePassword)
			protected.GET("/totp/setup", handlers.SetupTOTP)
			protected.POST("/totp/enable", handlers.EnableTOTP)
			protected.POST("/totp/disable", handlers.DisableTOTP)
		}
	}

	admin := r.Group("/admin")
	admin.Use(middleware.AuthRequired())
	admin.Use(middleware.RequireRole(models.RoleAdmin))
	{
		admin.GET("/dashboard", handlers.AdminOnly)
	}

	addr := fmt.Sprintf(":%s", config.Cfg.ServerPort)
	log.Printf("Servidor corriendo en http://localhost%s", addr)

	if err := r.Run(addr); err != nil {
		log.Fatal("Error arrancando el servidor:", err)
	}
}
