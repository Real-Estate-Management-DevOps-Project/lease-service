package routes

import (
	"lease-service/internal/database"
	"lease-service/internal/handler"
	"lease-service/internal/middleware"
	"lease-service/internal/repository"
	"lease-service/internal/service"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	leaseRepo := repository.NewLeaseRepository(database.GetDB())
	templateRepo := repository.NewTemplateRepository(database.GetDB())

	leaseService := service.NewLeaseService(leaseRepo, templateRepo)
	templateService := service.NewTemplateService(templateRepo)

	leaseHandler := handler.NewLeaseHandler(leaseService)
	templateHandler := handler.NewTemplateHandler(templateService)

	app.Get("/health", leaseHandler.HealthCheck)

	api := app.Group("/api/lease")

	// Lease templates (some public, some protected)
	templates := api.Group("/templates")
	templates.Get("/", templateHandler.GetAllTemplates)
	templates.Get("/:id", templateHandler.GetTemplate)

	templatesProtected := templates.Use(middleware.AuthMiddleware())
	templatesProtected.Post("/", templateHandler.CreateTemplate)
	templatesProtected.Put("/:id", templateHandler.UpdateTemplate)
	templatesProtected.Delete("/:id", templateHandler.DeleteTemplate)

	// Protected lease routes
	leases := api.Group("/leases", middleware.AuthMiddleware())
	leases.Post("/", leaseHandler.CreateLease)
	leases.Get("/my", leaseHandler.GetMyLeases)
	leases.Get("/:id", leaseHandler.GetLease)
	leases.Put("/:id", leaseHandler.UpdateLease)
	leases.Post("/:id/sign", leaseHandler.SignLease)

	// Renewal
	leases.Post("/:id/renewals", leaseHandler.CreateRenewal)
	leases.Post("/renewals/:renewalId/respond", leaseHandler.RespondToRenewal)

	// Termination
	leases.Post("/:id/terminate", leaseHandler.TerminateLease)

	// Payment schedules
	leases.Get("/:id/payment-schedule", leaseHandler.GetPaymentSchedule)
	leases.Post("/payments", leaseHandler.RecordPayment)
}
