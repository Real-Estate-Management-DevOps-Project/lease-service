package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"lease-service/config"
	"lease-service/internal/dto"
	"lease-service/internal/middleware"
	"lease-service/internal/service"
	"log"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type LeaseHandler struct {
	service   *service.LeaseService
	validator *validator.Validate
}

func NewLeaseHandler(service *service.LeaseService) *LeaseHandler {
	return &LeaseHandler{
		service:   service,
		validator: validator.New(),
	}
}

func (h *LeaseHandler) CreateLease(c *fiber.Ctx) error {
	log.Printf("[HANDLER] CreateLease - Start processing request")

	userID, err := middleware.GetUserID(c)
	if err != nil {
		log.Printf("[HANDLER] ERROR: Failed to get user ID: %v", err)
		return err
	}
	log.Printf("[HANDLER] User ID extracted: %s", userID.String())

	var req dto.CreateLeaseRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("[HANDLER] ERROR: Failed to parse request body: %v", err)
		log.Printf("[HANDLER] Request body: %s", string(c.Body()))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
	}
	log.Printf("[HANDLER] Request parsed - TenantID: %s, PropertyID: %s, StartDate: %s, EndDate: %s",
		req.TenantID, req.PropertyID, req.StartDate, req.EndDate)

	if err := h.validator.Struct(req); err != nil {
		log.Printf("[HANDLER] ERROR: Validation failed: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	log.Printf("[HANDLER] Validation passed, calling service...")

	lease, err := h.service.CreateLease(userID, &req)
	if err != nil {
		log.Printf("[HANDLER] ERROR: Service failed to create lease: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to create lease",
			"details": err.Error(),
		})
	}
	log.Printf("[HANDLER] Lease created successfully - ID: %s", lease.ID.String())

	// Send notification to tenant asynchronously
	token := c.Get("Authorization")
	go func() {
		cfg := config.LoadConfig()
		tenantID := req.TenantID
		// Get tenant email
		httpReq, err := http.NewRequest("GET", cfg.UserServiceURL+"/api/users/by-id/"+tenantID.String(), nil)
		if err != nil {
			log.Printf("Failed to create request: %v", err)
			return
		}
		if token != "" {
			httpReq.Header.Set("Authorization", token)
		}
		resp, err := http.DefaultClient.Do(httpReq)
		if err != nil {
			log.Printf("Failed to get tenant email: %v", err)
			return
		}
		defer resp.Body.Close()
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("User service response status: %d, body: %s", resp.StatusCode, string(bodyBytes))
		var userData struct {
			Data struct {
				Email string `json:"email"`
			} `json:"data"`
		}
		if err := json.Unmarshal(bodyBytes, &userData); err != nil {
			log.Printf("Failed to decode tenant data: %v", err)
			return
		}
		email := userData.Data.Email
		log.Printf("Sending notification to tenant %s at %s", tenantID.String(), email)
		// Send notification
		notification := map[string]interface{}{
			"recipient": email,
			"type":      "EMAIL",
			"subject":   "New Lease Created",
			"content":   "Your lease has been created successfully.",
		}
		data, _ := json.Marshal(notification)
		notifReq, err := http.NewRequest("POST", cfg.NotificationServiceURL+"/api/notifications/send", bytes.NewBuffer(data))
		if err != nil {
			log.Printf("Failed to create notification request: %v", err)
			return
		}
		notifReq.Header.Set("Content-Type", "application/json")
		notifResp, err := http.DefaultClient.Do(notifReq)
		if err != nil {
			log.Printf("Failed to send notification: %v", err)
			return
		}
		defer notifResp.Body.Close()
		if notifResp.StatusCode != http.StatusAccepted {
			log.Printf("Notification service returned status %d", notifResp.StatusCode)
		} else {
			log.Printf("Notification sent successfully to %s", email)
		}
	}()

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    lease,
		"message": "Lease created successfully",
	})
}

func (h *LeaseHandler) GetLease(c *fiber.Ctx) error {
	leaseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid lease ID",
		})
	}

	lease, err := h.service.GetLeaseByID(leaseID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Lease not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    lease,
	})
}

func (h *LeaseHandler) GetMyLeases(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	role := c.Query("role", "landlord")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	var result *dto.PaginationResponse
	if role == "landlord" {
		result, err = h.service.GetLandlordLeases(userID, page, limit)
	} else {
		result, err = h.service.GetTenantLeases(userID, page, limit)
	}

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get leases",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}

func (h *LeaseHandler) UpdateLease(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	leaseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid lease ID",
		})
	}

	var req dto.UpdateLeaseRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	lease, err := h.service.UpdateLease(leaseID, userID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    lease,
		"message": "Lease updated successfully",
	})
}

func (h *LeaseHandler) SignLease(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	leaseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid lease ID",
		})
	}

	var req dto.SignLeaseRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	lease, err := h.service.SignLease(leaseID, userID, req.Role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    lease,
		"message": "Lease signed successfully",
	})
}

func (h *LeaseHandler) CreateRenewal(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	leaseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid lease ID",
		})
	}

	var req dto.CreateRenewalRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	renewal, err := h.service.CreateRenewal(leaseID, userID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    renewal,
		"message": "Renewal request created successfully",
	})
}

func (h *LeaseHandler) RespondToRenewal(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	renewalID, err := uuid.Parse(c.Params("renewalId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid renewal ID",
		})
	}

	var req dto.RespondToRenewalRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	role := c.Query("role", "landlord")

	renewal, err := h.service.RespondToRenewal(renewalID, userID, role, req.Response)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    renewal,
		"message": "Response recorded successfully",
	})
}

func (h *LeaseHandler) TerminateLease(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	leaseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid lease ID",
		})
	}

	var req dto.TerminateLeaseRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	termination, err := h.service.TerminateLease(leaseID, userID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    termination,
		"message": "Lease termination initiated successfully",
	})
}

func (h *LeaseHandler) GetPaymentSchedule(c *fiber.Ctx) error {
	leaseID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid lease ID",
		})
	}

	schedules, err := h.service.GetPaymentSchedule(leaseID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get payment schedule",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    schedules,
	})
}

func (h *LeaseHandler) RecordPayment(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req dto.RecordPaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	schedule, err := h.service.RecordPayment(userID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    schedule,
		"message": "Payment recorded successfully",
	})
}

func (h *LeaseHandler) HealthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "ok",
		"service": "lease-service",
		"version": "1.0.0",
	})
}
