package dto

import "lease-service/internal/models"

type CreateTemplateRequest struct {
	Name                     string                  `json:"name" validate:"required,min=3,max=255"`
	Type                     models.TemplateType     `json:"type" validate:"required,oneof=residential commercial industrial"`
	Description              string                  `json:"description"`
	DefaultDurationMonths    int                     `json:"default_duration_months" validate:"required,min=1"`
	DefaultPaymentFrequency  models.PaymentFrequency `json:"default_payment_frequency" validate:"required"`
	DefaultPaymentDueDay     int                     `json:"default_payment_due_day" validate:"required,min=1,max=31"`
	DefaultGracePeriodDays   int                     `json:"default_grace_period_days" validate:"gte=0"`
	DefaultLateFeePercentage float64                 `json:"default_late_fee_percentage" validate:"gte=0"`
	TermsTemplate            string                  `json:"terms_template" validate:"required"`
	Clauses                  interface{}             `json:"clauses"`
	IsDefault                bool                    `json:"is_default"`
}

type UpdateTemplateRequest struct {
	Name                     *string  `json:"name" validate:"omitempty,min=3,max=255"`
	Description              *string  `json:"description"`
	DefaultDurationMonths    *int     `json:"default_duration_months" validate:"omitempty,min=1"`
	DefaultPaymentDueDay     *int     `json:"default_payment_due_day" validate:"omitempty,min=1,max=31"`
	DefaultGracePeriodDays   *int     `json:"default_grace_period_days" validate:"omitempty,gte=0"`
	DefaultLateFeePercentage *float64 `json:"default_late_fee_percentage" validate:"omitempty,gte=0"`
	TermsTemplate            *string  `json:"terms_template"`
	IsActive                 *bool    `json:"is_active"`
}
