package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"pay360.com/backend/config"
	"pay360.com/backend/database"
	"pay360.com/backend/handlers"
	"pay360.com/backend/middleware"
	"pay360.com/backend/repository"
	"pay360.com/backend/services"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.LoadConfig()
	if err := database.InitDB(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer func() {
		if err := database.CloseDB(); err != nil {
			log.Printf("Failed to close database: %v", err)
		}
	}()

	if err := database.ApplyMigrations(database.GetDB()); err != nil {
		log.Fatalf("Failed to apply database migrations: %v", err)
	}

	// Initialize Redis (optional - continue if fails)
	if err := database.InitRedis(cfg); err != nil {
		log.Printf("Warning: Redis initialization failed: %v (continuing without caching)", err)
	}
	defer func() {
		if err := database.CloseRedis(); err != nil {
			log.Printf("Failed to close Redis: %v", err)
		}
	}()

	// Initialize Gin router
	router := gin.Default()
	router.Use(middleware.CORS(cfg))
	var cacheService *services.CacheService
	if database.GetRedisClient() != nil {
		cacheService = services.NewCacheService(database.GetRedisClient())
	}

	employeeHandler := handlers.NewEmployeeHandler(repository.NewEmployeeRepository(database.GetDB()), cacheService)
	attendanceHandler := handlers.NewAttendanceHandler(repository.NewAttendanceRepository(database.GetDB()))
	leavesHandler := handlers.NewLeavesHandler(repository.NewLeavesRepository(database.GetDB()))
	authHandler := handlers.NewAuthHandler(database.GetDB(), cfg)
	payrollService := services.NewPayrollService(
		repository.NewEmployeeRepository(database.GetDB()),
		repository.NewAttendanceRepository(database.GetDB()),
		repository.NewLeavesRepository(database.GetDB()),
		repository.NewPayrollRepository(database.GetDB()),
		repository.NewPayrollItemRepository(database.GetDB()),
	)
	payrollHandler := handlers.NewPayrollHandler(payrollService, cacheService)
	payslipService := services.NewPayslipService(
		repository.NewPayrollRepository(database.GetDB()),
		repository.NewPayrollItemRepository(database.GetDB()),
		repository.NewEmployeeRepository(database.GetDB()),
		repository.NewPayslipRepository(database.GetDB()),
	)
	payslipHandler := handlers.NewPayslipHandler(payslipService)

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Pay360 Backend API is running",
		})
	})

	router.GET("/ready", func(c *gin.Context) {
		if err := database.GetDB().Ping(); err != nil {
			c.JSON(503, gin.H{
				"status":  "error",
				"message": "database not ready",
			})
			return
		}

		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Auth endpoints (no protection)
		v1.POST("/auth/login", authHandler.Login)
		v1.POST("/auth/register", authHandler.Register)
		v1.GET("/auth/validate", middleware.JWTAuth(cfg), authHandler.Validate)

		// Protected endpoints (require JWT)
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(cfg))
		{
			handlers.RegisterEmployeeRoutes(protected, employeeHandler)
			handlers.RegisterAttendanceRoutes(protected, attendanceHandler)
			handlers.RegisterLeavesRoutes(protected, leavesHandler)
			handlers.RegisterPayrollRoutes(protected, payrollHandler)
			handlers.RegisterPayslipRoutes(protected, payslipHandler)
		}
	}

	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	log.Printf("Starting server on :%s", serverPort)
	if err := router.Run(":" + serverPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
