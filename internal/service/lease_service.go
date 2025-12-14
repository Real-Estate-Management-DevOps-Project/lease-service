package service

import (
	"errors"
	"fmt"
	"lease-service/internal/dto"
	"lease-service/internal/models"
	"lease-service/internal/repository"
	"log"
	"math"
	"time"

	"github.com/google/uuid"
)

// parseFlexibleDate attempts to parse a date string in multiple formats
// Supports: YYYY-MM-DD, ISO 8601 (with timezone), RFC3339
func parseFlexibleDate(dateStr string) (time.Time, error) {
	// List of supported date formats
	formats := []string{
		"2006-01-02",                    // YYYY-MM-DD
		time.RFC3339,                    // 2006-01-02T15:04:05Z07:00
		"2006-01-02T15:04:05.000Z",      // ISO 8601 with milliseconds
		"2006-01-02T15:04:05Z",          // ISO 8601 without milliseconds
		"2006-01-02T15:04:05.999Z07:00", // ISO 8601 with timezone
	}

	var lastErr error
	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			// Successfully parsed, return the date
			return t, nil
		} else {
			lastErr = err
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date '%s': %w", dateStr, lastErr)
}

type LeaseService struct {
	repo         *repository.LeaseRepository
	templateRepo *repository.TemplateRepository
}

func NewLeaseService(
	repo *repository.LeaseRepository,
	templateRepo *repository.TemplateRepository,
) *LeaseService {
	return &LeaseService{
		repo:         repo,
		templateRepo: templateRepo,
	}
}

func (s *LeaseService) CreateLease(landlordID uuid.UUID, req *dto.CreateLeaseRequest) (*models.Lease, error) {
	log.Printf("[SERVICE] CreateLease - Start for landlord: %s", landlordID.String())
	log.Printf("[SERVICE] Request details - TenantID: %s, PropertyID: %s, UnitID: %s", req.TenantID, req.PropertyID, req.UnitID)

	// Parse UUIDs
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		log.Printf("[SERVICE] ERROR: Invalid tenant_id format: %v", err)
		return nil, errors.New("invalid tenant_id format")
	}
	log.Printf("[SERVICE] TenantID parsed: %s", tenantID.String())

	propertyID, err := uuid.Parse(req.PropertyID)
	if err != nil {
		log.Printf("[SERVICE] ERROR: Invalid property_id format: %v", err)
		return nil, errors.New("invalid property_id format")
	}
	log.Printf("[SERVICE] PropertyID parsed: %s", propertyID.String())

	var unitID *uuid.UUID
	if req.UnitID != "" {
		uid, err := uuid.Parse(req.UnitID)
		if err != nil {
			log.Printf("[SERVICE] ERROR: Invalid unit_id format: %v", err)
			return nil, errors.New("invalid unit_id format")
		}
		unitID = &uid
		log.Printf("[SERVICE] UnitID parsed: %s", unitID.String())
	}

	// Parse Dates - support both ISO 8601 and date-only formats
	log.Printf("[SERVICE] Attempting to parse StartDate: '%s'", req.StartDate)
	startDate, err := parseFlexibleDate(req.StartDate)
	if err != nil {
		log.Printf("[SERVICE] ERROR: Invalid start_date format: %v, received: '%s'", err, req.StartDate)
		return nil, errors.New("invalid start_date format, expected YYYY-MM-DD or ISO 8601")
	}
	log.Printf("[SERVICE] StartDate parsed: %s", startDate.Format("2006-01-02"))

	log.Printf("[SERVICE] Attempting to parse EndDate: '%s'", req.EndDate)
	endDate, err := parseFlexibleDate(req.EndDate)
	if err != nil {
		log.Printf("[SERVICE] ERROR: Invalid end_date format: %v, received: '%s'", err, req.EndDate)
		return nil, errors.New("invalid end_date format, expected YYYY-MM-DD or ISO 8601")
	}
	log.Printf("[SERVICE] EndDate parsed: %s", endDate.Format("2006-01-02"))

	// Generate lease number
	leaseNumber := s.generateLeaseNumber()

	lease := &models.Lease{
		LeaseNumber:         leaseNumber,
		TemplateID:          nil, // Handle template ID parsing if needed similarly
		LandlordID:          landlordID,
		TenantID:            tenantID,
		PropertyID:          propertyID,
		UnitID:              unitID,
		StartDate:           startDate,
		EndDate:             endDate,
		Status:              models.LeaseStatusDraft,
		RentAmount:          req.RentAmount,
		Currency:            req.Currency,
		PaymentFrequency:    req.PaymentFrequency,
		PaymentDueDay:       req.PaymentDueDay,
		GracePeriodDays:     req.GracePeriodDays,
		LateFeePercentage:   req.LateFeePercentage,
		LateFeeAmount:       req.LateFeeAmount,
		SecurityDeposit:     req.SecurityDeposit,
		PetDeposit:          req.PetDeposit,
		MaintenanceFee:      req.MaintenanceFee,
		UtilitiesIncluded:   req.UtilitiesIncluded,
		HasEscalation:       req.HasEscalation,
		EscalationRate:      req.EscalationRate,
		EscalationFrequency: req.EscalationFrequency,
		Terms:               req.Terms,
		SpecialConditions:   req.SpecialConditions,
		AutoRenew:           req.AutoRenew,
		RenewalNoticeDays:   req.RenewalNoticeDays,
	}

	// Parse TemplateID if present
	var templateID *uuid.UUID
	if req.TemplateID != nil && *req.TemplateID != "" {
		tid, err := uuid.Parse(*req.TemplateID)
		if err == nil {
			templateID = &tid
		}
	}
	lease.TemplateID = templateID

	// Apply template if provided
	if lease.TemplateID != nil {
		log.Printf("[SERVICE] Applying template: %s", lease.TemplateID.String())
		template, err := s.templateRepo.FindByID(*lease.TemplateID)
		if err == nil {
			if lease.Terms == "" {
				lease.Terms = template.TermsTemplate
				log.Printf("[SERVICE] Template terms applied")
			}
		} else {
			log.Printf("[SERVICE] WARNING: Failed to find template: %v", err)
		}
	}

	log.Printf("[SERVICE] Creating lease in database...")
	if err := s.repo.Create(lease); err != nil {
		log.Printf("[SERVICE] ERROR: Failed to create lease in database: %v", err)
		return nil, err
	}
	log.Printf("[SERVICE] Lease created in database with ID: %s", lease.ID.String())

	// Generate payment schedules
	log.Printf("[SERVICE] Generating payment schedules...")
	if err := s.generatePaymentSchedules(lease.ID, lease); err != nil {
		log.Printf("[SERVICE] ERROR: Failed to generate payment schedules: %v", err)
		return nil, err
	}
	log.Printf("[SERVICE] Payment schedules generated successfully")

	// Generate escalation schedule if applicable
	if lease.HasEscalation {
		log.Printf("[SERVICE] Generating escalation schedule...")
		if err := s.generateEscalationSchedule(lease); err != nil {
			log.Printf("[SERVICE] ERROR: Failed to generate escalation schedule: %v", err)
			return nil, err
		}
		log.Printf("[SERVICE] Escalation schedule generated successfully")
	}

	log.Printf("[SERVICE] Fetching created lease from database...")
	return s.repo.FindByID(lease.ID)
}

func (s *LeaseService) GetLeaseByID(id uuid.UUID) (*models.Lease, error) {
	return s.repo.FindByID(id)
}

func (s *LeaseService) GetLandlordLeases(landlordID uuid.UUID, page, limit int) (*dto.PaginationResponse, error) {
	offset := (page - 1) * limit
	leases, total, err := s.repo.FindByLandlord(landlordID, limit, offset)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.PaginationResponse{
		Data:       leases,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *LeaseService) GetTenantLeases(tenantID uuid.UUID, page, limit int) (*dto.PaginationResponse, error) {
	offset := (page - 1) * limit
	leases, total, err := s.repo.FindByTenant(tenantID, limit, offset)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.PaginationResponse{
		Data:       leases,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *LeaseService) UpdateLease(id, userID uuid.UUID, req *dto.UpdateLeaseRequest) (*models.Lease, error) {
	lease, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Verify ownership
	if lease.LandlordID != userID {
		return nil, errors.New("unauthorized: only landlord can update lease")
	}

	if req.RentAmount != nil {
		lease.RentAmount = *req.RentAmount
	}
	if req.PaymentDueDay != nil {
		lease.PaymentDueDay = *req.PaymentDueDay
	}
	if req.GracePeriodDays != nil {
		lease.GracePeriodDays = *req.GracePeriodDays
	}
	if req.LateFeePercentage != nil {
		lease.LateFeePercentage = *req.LateFeePercentage
	}
	if req.MaintenanceFee != nil {
		lease.MaintenanceFee = *req.MaintenanceFee
	}
	if req.SpecialConditions != nil {
		lease.SpecialConditions = *req.SpecialConditions
	}
	if req.AutoRenew != nil {
		lease.AutoRenew = *req.AutoRenew
	}

	if err := s.repo.Update(lease); err != nil {
		return nil, err
	}

	return s.repo.FindByID(lease.ID)
}

func (s *LeaseService) SignLease(id, userID uuid.UUID, role string) (*models.Lease, error) {
	lease, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if role == "landlord" {
		if lease.LandlordID != userID {
			return nil, errors.New("unauthorized")
		}
		lease.SignedByLandlord = true
	} else if role == "tenant" {
		if lease.TenantID != userID {
			return nil, errors.New("unauthorized")
		}
		lease.SignedByTenant = true
	}

	// Activate lease if both parties signed
	if lease.SignedByLandlord && lease.SignedByTenant && lease.Status == models.LeaseStatusDraft {
		now := time.Now()
		lease.Status = models.LeaseStatusActive
		lease.SignedDate = &now
	}

	if err := s.repo.Update(lease); err != nil {
		return nil, err
	}

	return s.repo.FindByID(lease.ID)
}

func (s *LeaseService) CreateRenewal(leaseID, userID uuid.UUID, req *dto.CreateRenewalRequest) (*models.LeaseRenewal, error) {
	lease, err := s.repo.FindByID(leaseID)
	if err != nil {
		return nil, err
	}

	// Calculate increase
	increase := req.NewRentAmount - lease.RentAmount
	increasePercent := (increase / lease.RentAmount) * 100

	renewal := &models.LeaseRenewal{
		LeaseID:         leaseID,
		NewStartDate:    req.NewStartDate,
		NewEndDate:      req.NewEndDate,
		NewRentAmount:   req.NewRentAmount,
		RentIncrease:    increase,
		IncreasePercent: increasePercent,
		Status:          models.RenewalStatusPending,
		RequestedBy:     userID,
		RequestedAt:     time.Now(),
		Notes:           req.Notes,
	}

	if err := s.repo.CreateRenewal(renewal); err != nil {
		return nil, err
	}

	return s.repo.FindRenewalByID(renewal.ID)
}

func (s *LeaseService) RespondToRenewal(renewalID, userID uuid.UUID, role, response string) (*models.LeaseRenewal, error) {
	renewal, err := s.repo.FindRenewalByID(renewalID)
	if err != nil {
		return nil, err
	}

	now := time.Now()

	if role == "landlord" {
		if renewal.Lease.LandlordID != userID {
			return nil, errors.New("unauthorized")
		}
		renewal.LandlordResponse = response
		renewal.LandlordRespondedAt = &now
	} else if role == "tenant" {
		if renewal.Lease.TenantID != userID {
			return nil, errors.New("unauthorized")
		}
		renewal.TenantResponse = response
		renewal.TenantRespondedAt = &now
	}

	// Update status if both responded
	if renewal.LandlordResponse != "" && renewal.TenantResponse != "" {
		if renewal.LandlordResponse == "approve" && renewal.TenantResponse == "approve" {
			renewal.Status = models.RenewalStatusApproved

			// Update original lease
			lease := &renewal.Lease
			lease.EndDate = renewal.NewEndDate
			lease.RentAmount = renewal.NewRentAmount
			lease.Status = models.LeaseStatusRenewed
			if err := s.repo.Update(lease); err != nil {
				return nil, err
			}

			// Create new lease
			if err := s.createRenewedLease(&renewal.Lease, renewal); err != nil {
				return nil, err
			}
		} else {
			renewal.Status = models.RenewalStatusRejected
		}
	}

	if err := s.repo.UpdateRenewal(renewal); err != nil {
		return nil, err
	}

	return s.repo.FindRenewalByID(renewal.ID)
}

func (s *LeaseService) TerminateLease(leaseID, userID uuid.UUID, req *dto.TerminateLeaseRequest) (*models.LeaseTermination, error) {
	lease, err := s.repo.FindByID(leaseID)
	if err != nil {
		return nil, err
	}

	// Determine initiator type
	initiatorType := "tenant"
	if lease.LandlordID == userID {
		initiatorType = "landlord"
	} else if lease.TenantID != userID {
		return nil, errors.New("unauthorized")
	}

	// Calculate notice period
	noticePeriodDays := int(req.TerminationDate.Sub(req.NoticeDate).Hours() / 24)

	// Calculate financial settlement
	securityDepositReturned := lease.SecurityDeposit
	if req.TerminationType == string(models.TerminationTypeEarly) {
		securityDepositReturned -= req.PenaltyAmount
	}

	termination := &models.LeaseTermination{
		LeaseID:                 leaseID,
		Type:                    models.TerminationType(req.TerminationType),
		Reason:                  models.TerminationReason(req.Reason),
		TerminationDate:         req.TerminationDate,
		NoticeDate:              req.NoticeDate,
		NoticePeriodDays:        noticePeriodDays,
		InitiatedBy:             userID,
		InitiatedByType:         initiatorType,
		PenaltyAmount:           req.PenaltyAmount,
		SecurityDepositReturned: securityDepositReturned,
		Notes:                   req.Notes,
		IsApproved:              false,
	}

	if err := s.repo.CreateTermination(termination); err != nil {
		return nil, err
	}

	// Update lease status
	lease.Status = models.LeaseStatusTerminated
	if err := s.repo.Update(lease); err != nil {
		return nil, err
	}

	return termination, nil
}

func (s *LeaseService) GetPaymentSchedule(leaseID uuid.UUID) ([]models.PaymentSchedule, error) {
	return s.repo.GetPaymentSchedules(leaseID)
}

func (s *LeaseService) RecordPayment(userID uuid.UUID, req *dto.RecordPaymentRequest) (*models.PaymentSchedule, error) {
	schedule, err := s.repo.FindPaymentScheduleByID(req.ScheduleID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	schedule.PaidAmount += req.Amount
	schedule.PaidDate = &now
	schedule.PaymentMethod = req.PaymentMethod
	schedule.TransactionID = req.TransactionID
	schedule.Notes = req.Notes

	if schedule.PaidAmount >= schedule.Amount {
		schedule.Status = models.PaymentStatusPaid
	} else {
		schedule.Status = models.PaymentStatusPartial
	}

	if err := s.repo.UpdatePaymentSchedule(schedule); err != nil {
		return nil, err
	}

	return schedule, nil
}

func (s *LeaseService) generateLeaseNumber() string {
	timestamp := time.Now().Unix()
	return fmt.Sprintf("LSE-%d", timestamp)
}

func (s *LeaseService) generatePaymentSchedules(leaseID uuid.UUID, lease *models.Lease) error {
	log.Printf("[SERVICE] generatePaymentSchedules - Start for lease: %s", leaseID.String())
	log.Printf("[SERVICE] Schedule params - StartDate: %s, EndDate: %s, Frequency: %s, DueDay: %d",
		lease.StartDate.Format("2006-01-02"), lease.EndDate.Format("2006-01-02"), lease.PaymentFrequency, lease.PaymentDueDay)

	currentDate := lease.StartDate
	scheduleCount := 0

	for currentDate.Before(lease.EndDate) || currentDate.Equal(lease.EndDate) {
		// Set due date to payment due day
		dueDate := time.Date(currentDate.Year(), currentDate.Month(), lease.PaymentDueDay, 0, 0, 0, 0, currentDate.Location())

		if dueDate.Before(currentDate) {
			dueDate = dueDate.AddDate(0, 1, 0)
		}

		if dueDate.After(lease.EndDate) {
			break
		}

		schedule := &models.PaymentSchedule{
			LeaseID:  leaseID,
			DueDate:  dueDate,
			Amount:   lease.RentAmount,
			Currency: lease.Currency,
			Status:   models.PaymentStatusPending,
		}

		if err := s.repo.CreatePaymentSchedule(schedule); err != nil {
			log.Printf("[SERVICE] ERROR: Failed to create payment schedule: %v", err)
			return err
		}
		scheduleCount++

		// Move to next period
		switch lease.PaymentFrequency {
		case models.FrequencyMonthly:
			currentDate = currentDate.AddDate(0, 1, 0)
		case models.FrequencyQuarterly:
			currentDate = currentDate.AddDate(0, 3, 0)
		case models.FrequencyYearly:
			currentDate = currentDate.AddDate(1, 0, 0)
		case models.FrequencyBiMonthly:
			currentDate = currentDate.AddDate(0, 2, 0)
		}
	}

	log.Printf("[SERVICE] Generated %d payment schedules successfully", scheduleCount)
	return nil
}

func (s *LeaseService) generateEscalationSchedule(lease *models.Lease) error {
	log.Printf("[SERVICE] generateEscalationSchedule - Start for lease: %s", lease.ID.String())

	if !lease.HasEscalation || lease.EscalationRate == 0 {
		log.Printf("[SERVICE] No escalation needed - HasEscalation: %v, Rate: %.2f", lease.HasEscalation, lease.EscalationRate)
		return nil
	}

	log.Printf("[SERVICE] Escalation params - Rate: %.2f%%, Frequency: %s", lease.EscalationRate, lease.EscalationFrequency)

	currentDate := lease.StartDate
	currentRent := lease.RentAmount
	escalationCount := 0

	for {
		// Determine next escalation date
		var nextDate time.Time
		switch lease.EscalationFrequency {
		case "yearly":
			nextDate = currentDate.AddDate(1, 0, 0)
		case "bi-yearly":
			nextDate = currentDate.AddDate(0, 6, 0)
		default:
			return nil
		}

		if nextDate.After(lease.EndDate) {
			break
		}

		newRent := currentRent * (1 + lease.EscalationRate/100)
		increase := newRent - currentRent

		escalation := &models.RentEscalation{
			LeaseID:         lease.ID,
			EffectiveDate:   nextDate,
			OldRentAmount:   currentRent,
			NewRentAmount:   newRent,
			IncreaseAmount:  increase,
			IncreasePercent: lease.EscalationRate,
			Reason:          "Scheduled escalation",
			IsApplied:       false,
		}

		if err := s.repo.CreateEscalation(escalation); err != nil {
			log.Printf("[SERVICE] ERROR: Failed to create escalation: %v", err)
			return err
		}
		escalationCount++

		currentDate = nextDate
		currentRent = newRent
	}

	log.Printf("[SERVICE] Generated %d escalation schedules successfully", escalationCount)
	return nil
}

func (s *LeaseService) createRenewedLease(oldLease *models.Lease, renewal *models.LeaseRenewal) error {
	newLease := &models.Lease{
		LeaseNumber:       s.generateLeaseNumber(),
		TemplateID:        oldLease.TemplateID,
		LandlordID:        oldLease.LandlordID,
		TenantID:          oldLease.TenantID,
		PropertyID:        oldLease.PropertyID,
		UnitID:            oldLease.UnitID,
		StartDate:         renewal.NewStartDate,
		EndDate:           renewal.NewEndDate,
		Status:            models.LeaseStatusActive,
		RentAmount:        renewal.NewRentAmount,
		Currency:          oldLease.Currency,
		PaymentFrequency:  oldLease.PaymentFrequency,
		PaymentDueDay:     oldLease.PaymentDueDay,
		GracePeriodDays:   oldLease.GracePeriodDays,
		LateFeePercentage: oldLease.LateFeePercentage,
		LateFeeAmount:     oldLease.LateFeeAmount,
		SecurityDeposit:   oldLease.SecurityDeposit,
		Terms:             oldLease.Terms,
		AutoRenew:         oldLease.AutoRenew,
		RenewalNoticeDays: oldLease.RenewalNoticeDays,
		SignedByLandlord:  true,
		SignedByTenant:    true,
	}

	now := time.Now()
	newLease.SignedDate = &now

	if err := s.repo.Create(newLease); err != nil {
		return err
	}

	return s.generatePaymentSchedules(newLease.ID, newLease)
}
