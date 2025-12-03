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
	cfg := config.LoadConfig()

	if err := database.Connect(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := database.Migrate(); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: customErrorHandler,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigin,
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Authorization,Content-Type,X-Auth-User-Claims",
	}))

	routes.SetupRoutes(app)

	// Start background jobs (renewal reminders, etc.)
	go service.StartCronJobs()

	log.Printf("🚀 Lease Service starting on port %s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	return c.Status(code).JSON(fiber.Map{
		"error": err.Error(),
	})
}
