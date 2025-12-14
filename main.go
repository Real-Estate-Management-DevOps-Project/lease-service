// Project Structure:
// lease-service/
// ├── cmd/
// │   └── main.go
// ├── internal/
// │   ├── models/
// │   │   ├── lease.go
// │   │   ├── lease_template.go
// │   │   ├── lease_renewal.go
// │   │   ├── lease_termination.go
// │   │   └── payment_schedule.go
// │   ├── dto/
// │   │   ├── lease_dto.go
// │   │   ├── template_dto.go
// │   │   └── renewal_dto.go
// │   ├── repository/
// │   │   ├── lease_repository.go
// │   │   └── template_repository.go
// │   ├── service/
// │   │   ├── lease_service.go
// │   │   ├── template_service.go
// │   │   └── notification_service.go
// │   ├── handler/
// │   │   ├── lease_handler.go
// │   │   └── template_handler.go
// │   ├── middleware/
// │   │   └── auth.go
// │   └── database/
// │       └── database.go
// ├── routes/
// │   └── routes.go
// ├── config/
// │   └── config.go
// ├── .env
// ├── go.mod
// └── README.md

// ========================================
// cmd/main.go
// ========================================
package main

import (
	"lease-service/config"
	"lease-service/internal/database"
	"lease-service/internal/service"
	"lease-service/routes"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	log.Println("======================================")
	log.Println("🚀 Lease Service Starting...")
	log.Println("======================================")

	cfg := config.LoadConfig()
	log.Printf("[CONFIG] Port: %s", cfg.Port)
	log.Printf("[CONFIG] CORS Origin: %s", cfg.CORSOrigin)
	log.Printf("[CONFIG] Database Host: %s:%s", cfg.DBHost, cfg.DBPort)
	log.Printf("[CONFIG] Database Name: %s", cfg.DBName)
	log.Printf("[CONFIG] SSL Mode: %s", cfg.DBSSLMode)
	log.Printf("[CONFIG] User Service URL: %s", cfg.UserServiceURL)
	log.Printf("[CONFIG] Property Service URL: %s", cfg.PropertyServiceURL)
	log.Printf("[CONFIG] Notification Service URL: %s", cfg.NotificationServiceURL)

	log.Println("[DATABASE] Connecting to database...")
	if err := database.Connect(); err != nil {
		log.Fatal("[DATABASE] ❌ Failed to connect to database:", err)
	}
	log.Println("[DATABASE] ✅ Connected successfully")

	log.Println("[DATABASE] Running migrations...")
	if err := database.Migrate(); err != nil {
		log.Fatal("[DATABASE] ❌ Failed to run migrations:", err)
	}
	log.Println("[DATABASE] ✅ Migrations completed")

	app := fiber.New(fiber.Config{
		ErrorHandler: customErrorHandler,
	})

	log.Println("[MIDDLEWARE] Setting up middleware...")
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format:     "${time} | ${status} | ${latency} | ${ip} | ${method} | ${path} | ${error}\n",
		TimeFormat: "15:04:05",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigin,
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Authorization,Content-Type,X-Auth-User-Claims",
	}))

	log.Println("[ROUTES] Setting up routes...")
	routes.SetupRoutes(app)
	log.Println("[ROUTES] ✅ Routes configured")

	// Start background jobs (renewal reminders, etc.)
	log.Println("[CRON] Starting background jobs...")
	go service.StartCronJobs()

	log.Println("======================================")
	log.Printf("🚀 Lease Service ready on port %s", cfg.Port)
	log.Println("======================================")
	log.Fatal(app.Listen(":" + cfg.Port))
}

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := err.Error()

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	log.Printf("[ERROR] %s %s - Status: %d - Error: %s", c.Method(), c.Path(), code, message)

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error":   message,
	})
}
