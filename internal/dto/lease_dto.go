package dto

import (
	"lease-service/internal/models"
	"time"

	"github.com/google/uuid"
)

type CreateLeaseRequest struct {
	TemplateID *uuid.UUID `json:"template_id"`
	TenantID   uuid.UUID  `json:"tenant_id" validate:"required"`
	PropertyID uuid.UUID  `json:"property_id" validate:"required"`
	UnitID     *uuid.UUID `json:"unit_id"`

	StartDate time.Time `json:"start_date" validate:"required"`
	EndDate   time.Time `json:"end_date" validate:"required,gtfield=StartDate"`

	RentAmount        float64                 `json:"rent_amount" validate:"required,gt=0"`
	Currency          string                  `json:"currency" validate:"omitempty,len=3"`
	PaymentFrequency  models.PaymentFrequency `json:"payment_frequency" validate:"required,oneof=monthly quarterly yearly bi-monthly"`
	PaymentDueDay     int                     `json:"payment_due_day" validate:"required,min=1,max=31"`
	GracePeriodDays   int                     `json:"grace_period_days" validate:"gte=0"`
	LateFeePercentage float64                 `json:"late_fee_percentage" validate:"gte=0,lte=100"`
	LateFeeAmount     float64                 `json:"late_fee_amount" validate:"gte=0"`

	SecurityDeposit   float64 `json:"security_deposit" validate:"gte=0"`
	PetDeposit        float64 `json:"pet_deposit" validate:"gte=0"`
	MaintenanceFee    float64 `json:"maintenance_fee" validate:"gte=0"`
	UtilitiesIncluded bool    `json:"utilities_included"`

	HasEscalation       bool    `json:"has_escalation"`
	EscalationRate      float64 `json:"escalation_rate" validate:"gte=0"`
	EscalationFrequency string  `json:"escalation_frequency"`

	Terms             string `json:"terms"`
	SpecialConditions string `json:"special_conditions"`

	AutoRenew         bool `json:"auto_renew"`
	RenewalNoticeDays int  `json:"renewal_notice_days" validate:"gte=0"`
}

type UpdateLeaseRequest struct {
	RentAmount        *float64 `json:"rent_amount" validate:"omitempty,gt=0"`
	PaymentDueDay     *int     `json:"payment_due_day" validate:"omitempty,min=1,max=31"`
	GracePeriodDays   *int     `json:"grace_period_days" validate:"omitempty,gte=0"`
	LateFeePercentage *float64 `json:"late_fee_percentage" validate:"omitempty,gte=0,lte=100"`
	MaintenanceFee    *float64 `json:"maintenance_fee" validate:"omitempty,gte=0"`
	SpecialConditions *string  `json:"special_conditions"`
	AutoRenew         *bool    `json:"auto_renew"`
}

type SignLeaseRequest struct {
	Role string `json:"role" validate:"required,oneof=landlord tenant"`
}
