package models

import (
	"time"

	"github.com/google/uuid"
)

type TerminationType string
type TerminationReason string

const (
	TerminationTypeNormal   TerminationType = "normal"
	TerminationTypeEarly    TerminationType = "early"
	TerminationTypeEviction TerminationType = "eviction"
)

const (
	ReasonLeaseEnd        TerminationReason = "lease_end"
	ReasonMutualAgreement TerminationReason = "mutual_agreement"
	ReasonTenantRequest   TerminationReason = "tenant_request"
	ReasonLandlordRequest TerminationReason = "landlord_request"
	ReasonNonPayment      TerminationReason = "non_payment"
	ReasonViolation       TerminationReason = "violation"
	ReasonSale            TerminationReason = "property_sale"
	ReasonRenovation      TerminationReason = "renovation"
	ReasonOther           TerminationReason = "other"
)

type LeaseTermination struct {
	ID      uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LeaseID uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"lease_id"`

	Type             TerminationType   `gorm:"type:varchar(50);not null" json:"type"`
	Reason           TerminationReason `gorm:"type:varchar(50);not null" json:"reason"`
	TerminationDate  time.Time         `gorm:"not null" json:"termination_date"`
	NoticeDate       time.Time         `gorm:"not null" json:"notice_date"`
	NoticePeriodDays int               `json:"notice_period_days"`

	InitiatedBy     uuid.UUID `gorm:"type:uuid;not null" json:"initiated_by"`
	InitiatedByType string    `gorm:"size:50" json:"initiated_by_type"` // landlord or tenant

	// Financial Settlement
	SecurityDepositReturned float64 `json:"security_deposit_returned"`
	PenaltyAmount           float64 `json:"penalty_amount"`
	OutstandingRent         float64 `json:"outstanding_rent"`
	RefundAmount            float64 `json:"refund_amount"`

	Notes       string `gorm:"type:text" json:"notes"`
	DocumentURL string `gorm:"size:500" json:"document_url,omitempty"`

	IsApproved bool       `gorm:"default:false" json:"is_approved"`
	ApprovedBy *uuid.UUID `gorm:"type:uuid" json:"approved_by,omitempty"`
	ApprovedAt *time.Time `json:"approved_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Lease Lease `gorm:"foreignKey:LeaseID" json:"lease,omitempty"`
}

func (LeaseTermination) TableName() string {
	return "lease_terminations"
}
