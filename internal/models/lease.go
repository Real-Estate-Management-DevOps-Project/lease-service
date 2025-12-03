package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LeaseStatus string
type PaymentFrequency string

const (
	LeaseStatusDraft      LeaseStatus = "draft"
	LeaseStatusActive     LeaseStatus = "active"
	LeaseStatusExpired    LeaseStatus = "expired"
	LeaseStatusTerminated LeaseStatus = "terminated"
	LeaseStatusRenewed    LeaseStatus = "renewed"
)

const (
	FrequencyMonthly   PaymentFrequency = "monthly"
	FrequencyQuarterly PaymentFrequency = "quarterly"
	FrequencyYearly    PaymentFrequency = "yearly"
	FrequencyBiMonthly PaymentFrequency = "bi-monthly"
)

type Lease struct {
	ID          uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LeaseNumber string     `gorm:"uniqueIndex;size:50;not null" json:"lease_number"`
	TemplateID  *uuid.UUID `gorm:"type:uuid" json:"template_id,omitempty"`

	// Parties
	LandlordID uuid.UUID  `gorm:"type:uuid;not null;index" json:"landlord_id"`
	TenantID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	PropertyID uuid.UUID  `gorm:"type:uuid;not null;index" json:"property_id"`
	UnitID     *uuid.UUID `gorm:"type:uuid;index" json:"unit_id,omitempty"`

	// Lease Terms
	StartDate time.Time   `gorm:"not null" json:"start_date"`
	EndDate   time.Time   `gorm:"not null" json:"end_date"`
	Status    LeaseStatus `gorm:"type:varchar(50);default:'draft'" json:"status"`

	// Financial Terms
	RentAmount        float64          `gorm:"not null" json:"rent_amount"`
	Currency          string           `gorm:"size:3;default:'USD'" json:"currency"`
	PaymentFrequency  PaymentFrequency `gorm:"type:varchar(50);default:'monthly'" json:"payment_frequency"`
	PaymentDueDay     int              `gorm:"default:1" json:"payment_due_day"`
	GracePeriodDays   int              `gorm:"default:5" json:"grace_period_days"`
	LateFeePercentage float64          `gorm:"default:0" json:"late_fee_percentage"`
	LateFeeAmount     float64          `gorm:"default:0" json:"late_fee_amount"`

	// Deposits & Fees
	SecurityDeposit   float64 `gorm:"default:0" json:"security_deposit"`
	PetDeposit        float64 `gorm:"default:0" json:"pet_deposit"`
	MaintenanceFee    float64 `gorm:"default:0" json:"maintenance_fee"`
	UtilitiesIncluded bool    `gorm:"default:false" json:"utilities_included"`

	// Escalation
	HasEscalation       bool    `gorm:"default:false" json:"has_escalation"`
	EscalationRate      float64 `gorm:"default:0" json:"escalation_rate"`
	EscalationFrequency string  `gorm:"size:50" json:"escalation_frequency"`

	// Terms & Conditions
	Terms             string `gorm:"type:text" json:"terms"`
	SpecialConditions string `gorm:"type:text" json:"special_conditions"`

	// Auto Renewal
	AutoRenew         bool `gorm:"default:false" json:"auto_renew"`
	RenewalNoticeDays int  `gorm:"default:60" json:"renewal_notice_days"`

	// Metadata
	SignedDate       *time.Time `json:"signed_date,omitempty"`
	SignedByLandlord bool       `gorm:"default:false" json:"signed_by_landlord"`
	SignedByTenant   bool       `gorm:"default:false" json:"signed_by_tenant"`
	DocumentURL      string     `gorm:"size:500" json:"document_url,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Template         *LeaseTemplate    `gorm:"foreignKey:TemplateID" json:"template,omitempty"`
	Escalations      []RentEscalation  `gorm:"foreignKey:LeaseID;constraint:OnDelete:CASCADE" json:"escalations,omitempty"`
	PaymentSchedules []PaymentSchedule `gorm:"foreignKey:LeaseID;constraint:OnDelete:CASCADE" json:"payment_schedules,omitempty"`
	Renewals         []LeaseRenewal    `gorm:"foreignKey:LeaseID;constraint:OnDelete:CASCADE" json:"renewals,omitempty"`
	Termination      *LeaseTermination `gorm:"foreignKey:LeaseID" json:"termination,omitempty"`
}

func (Lease) TableName() string {
	return "leases"
}
