package routes

import (
	"strings"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/Innocent9712/much-to-do/Server/MuchToDo/docs"
	"github.com/Innocent9712/much-to-do/Server/MuchToDo/internal/handlers"

	_ "github.com/Innocent9712/much-to-do/Server/MuchToDo/docs"
)

// RegisterRoutes sets up application routes.
// Both the original routes and versioned API routes are supported.
func RegisterRoutes(
	router *gin.Engine,
	userHandler *handlers.UserHandler,
	todoHandler *handlers.TodoHandler,
	healthHandler *handlers.HealthHandler,
	authMiddleware gin.HandlerFunc,
) {
	// Keep the original routes working for compatibility.
	registerAPIRoutes(
		router.Group(""),
		userHandler,
		todoHandler,
		healthHandler,
		authMiddleware,
	)

	// Add the versioned routes required by the assessment.
	api := router.Group("/api/v1")
	registerAPIRoutes(
		api,
		userHandler,
		todoHandler,
		healthHandler,
		authMiddleware,
	)

	// Swagger documentation remains available at /swagger.
	router.GET("/swagger/*any", func(c *gin.Context) {
		scheme := "http"
		if c.Request.TLS != nil ||
			strings.HasPrefix(c.Request.Header.Get("X-Forwarded-Proto"), "https") {
			scheme = "https"
		}

		docs.SwaggerInfo.Host = c.Request.Host
		docs.SwaggerInfo.Schemes = []string{scheme}

		ginSwagger.WrapHandler(swaggerFiles.Handler)(c)
	})
}

// registerAPIRoutes registers the application routes under a supplied group.
func registerAPIRoutes(
	group *gin.RouterGroup,
	userHandler *handlers.UserHandler,
	todoHandler *handlers.TodoHandler,
	healthHandler *handlers.HealthHandler,
	authMiddleware gin.HandlerFunc,
) {
	// Public routes
	group.GET("/health", healthHandler.CheckHealth)

	// Authentication routes
	authRoutes := group.Group("/auth")
	{
		authRoutes.POST("/register", userHandler.Register)
		authRoutes.POST("/login", userHandler.Login)
		authRoutes.POST("/logout", userHandler.Logout)
		authRoutes.GET("/username-check/:username", userHandler.CheckUsernameAvailability)
	}

	// Protected routes
	protected := group.Group("")
	protected.Use(authMiddleware)
	{
		taskRoutes := protected.Group("/tasks")
		{
			taskRoutes.POST("", todoHandler.CreateTodo)
			taskRoutes.GET("", todoHandler.GetAllTodos)
			taskRoutes.GET("/:id", todoHandler.GetTodoByID)
			taskRoutes.PUT("/:id", todoHandler.UpdateTodo)
			taskRoutes.DELETE("/:id", todoHandler.DeleteTodo)
		}

		userRoutes := protected.Group("/users")
		{
			userRoutes.GET("/me", userHandler.GetCurrentUser)
			userRoutes.PUT("/me", userHandler.UpdateUser)
			userRoutes.PUT("/me/password", userHandler.ChangePassword)
			userRoutes.DELETE("/me", userHandler.DeleteUser)
		}
	}
}
