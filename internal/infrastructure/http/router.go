package http

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/scanimal/api/internal/infrastructure/config"
	firebasepkg "github.com/scanimal/api/internal/infrastructure/firebase"
	"github.com/scanimal/api/internal/infrastructure/http/handlers"
	"github.com/scanimal/api/internal/infrastructure/http/middleware"
	mysqlrepo "github.com/scanimal/api/internal/infrastructure/persistence/mysql"
)

func NewRouter(db *sql.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", cfg.CORSOrigin)
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	// Repositories
	animalRepo := mysqlrepo.NewAnimalRepository(db)
	categoryRepo := mysqlrepo.NewCategoryRepository(db)
	controlRepo := mysqlrepo.NewControlRepository(db)
	userRepo := mysqlrepo.NewUserRepository(db)
	adoptionRepo := mysqlrepo.NewAdoptionRepository(db)

	// Firebase Admin (optional — Google OAuth disabled if not configured)
	fbClient, err := firebasepkg.NewClient(cfg)
	if err != nil {
		log.Printf("Warning: Firebase client init failed: %v — Google OAuth disabled", err)
	}

	// Handlers
	authH := handlers.NewAuthHandler(userRepo, cfg, fbClient)
	animalH := handlers.NewAnimalHandler(animalRepo)
	categoryH := handlers.NewCategoryHandler(categoryRepo)
	controlH := handlers.NewControlHandler(controlRepo)
	userH := handlers.NewUserHandler(userRepo)
	adoptionH := handlers.NewAdoptionHandler(adoptionRepo)
	dashboardH := handlers.NewDashboardHandler(db)

	api := r.Group("/api")

	// Public routes
	api.POST("/auth/login", authH.Login)
	api.POST("/auth/google", authH.GoogleLogin)
	api.POST("/contact", handlers.Contact)

	// Protected routes
	auth := middleware.Auth(cfg.JWTSecret)
	animalista := middleware.RequireRole("animalista", "administrador")
	admin := middleware.RequireRole("administrador")

	protected := api.Group("/", auth)
	{
		protected.GET("/auth/me", authH.Me)
		protected.POST("/auth/logout", authH.Logout)
		protected.GET("/dashboard", dashboardH.Get)
		protected.GET("/profile", authH.GetProfile)
		protected.PUT("/profile", authH.UpdateProfile)

		// Animals
		protected.GET("/animals", animalista, animalH.List)
		protected.POST("/animals", animalista, animalH.Create)
		protected.GET("/animals/:id", animalista, animalH.GetByID)
		protected.PUT("/animals/:id", animalista, animalH.Update)
		protected.DELETE("/animals/:id", animalista, animalH.Delete)

		// Categories
		protected.GET("/categories", animalista, categoryH.List)
		protected.POST("/categories", animalista, categoryH.Create)
		protected.PUT("/categories/:id", animalista, categoryH.Update)
		protected.DELETE("/categories/:id", animalista, categoryH.Delete)

		// Controls
		protected.GET("/controls", animalista, controlH.List)
		protected.POST("/controls", animalista, controlH.Create)
		protected.GET("/controls/:id", animalista, controlH.GetByID)
		protected.DELETE("/controls/:id", animalista, controlH.Delete)

		// Users — admin only
		protected.GET("/users", admin, userH.List)
		protected.POST("/users", admin, userH.Create)
		protected.PUT("/users/:id", admin, userH.Update)
		protected.DELETE("/users/:id", admin, userH.Delete)
		protected.PUT("/users/:id/role", admin, userH.UpdateRole)

		// Adoptions — all authenticated
		protected.GET("/adoptions", adoptionH.List)
		protected.POST("/adoptions", adoptionH.Create)
		protected.GET("/adoptions/:id", adoptionH.GetByID)
	}

	return r
}
