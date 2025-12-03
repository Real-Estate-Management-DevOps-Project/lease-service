package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TemplateType string

const (
	TemplateTypeResidential TemplateType = "residential"
	TemplateTypeCommercial  TemplateType = "commercial"
	TemplateTypeIndustrial  TemplateType = "industrial"
)

type LeaseTemplate struct {
	ID          uuid.UUID    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name        string       `gorm:"size:255;not null" json:"name"`
	Type        TemplateType `gorm:"type:varchar(50);not null" json:"type"`
	Description string       `gorm:"type:text" json:"description"`

	// Default Terms
	DefaultDurationMonths    int              `gorm:"default:12" json:"default_duration_months"`
	DefaultPaymentFrequency  PaymentFrequency `gorm:"type:varchar(50);default:'monthly'" json:"default_payment_frequency"`
	DefaultPaymentDueDay     int              `gorm:"default:1" json:"default_payment_due_day"`
	DefaultGracePeriodDays   int              `gorm:"default:5" json:"default_grace_period_days"`
	DefaultLateFeePercentage float64          `gorm:"default:5" json:"default_late_fee_percentage"`

	// Template Content
	TermsTemplate string `gorm:"type:text;not null" json:"terms_template"`
	Clauses       string `gorm:"type:jsonb" json:"clauses"` // JSON array of clauses

	// Settings
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	IsDefault bool      `gorm:"default:false" json:"is_default"`
	CreatedBy uuid.UUID `gorm:"type:uuid" json:"created_by"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (LeaseTemplate) TableName() string {
	return "lease_templates"
}
