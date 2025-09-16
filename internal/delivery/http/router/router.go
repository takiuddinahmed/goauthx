package router

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	redisClient "github.com/redis/go-redis/v9"
	"github.com/takiuddinahmed/goauthx/config"
	"github.com/takiuddinahmed/goauthx/internal/delivery/http/handler"
	postgresRepo "github.com/takiuddinahmed/goauthx/internal/repository/postgres"
	redisRepo "github.com/takiuddinahmed/goauthx/internal/repository/redis"
	"github.com/takiuddinahmed/goauthx/internal/usecase"
)

type Router struct {
	*gin.Engine
}

func NewRouter(cfg *config.Config, db *sql.DB, redisClient *redisClient.Client) *Router {
	router := gin.Default()

	// Add global middleware here
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	// Initialize repositories
	userRepo := postgresRepo.NewUserRepository(db)
	tokenRepo := redisRepo.NewTokenRepository(redisClient)

	// Initialize usecase
	authUsecase := usecase.NewAuthUsecase(userRepo, tokenRepo, cfg)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authUsecase)

	// Initialize route groups
	api := router.Group("/api")
	{
		// Health check endpoint
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status": "ok",
			})
		})

		// Register routes from handlers
		authHandler.RegisterRoutes(api)
	}

	// Handle 404 Not Found
	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"success": false,
			"error":   "Not Found",
			"message": "The requested resource was not found on this server",
		})
	})

	return &Router{router}
}
