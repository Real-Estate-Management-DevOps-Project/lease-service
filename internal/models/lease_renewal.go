package models

import (
	"time"

	"github.com/google/uuid"
)

type RenewalStatus string

const (
	RenewalStatusPending  RenewalStatus = "pending"
	RenewalStatusApproved RenewalStatus = "approved"
	RenewalStatusRejected RenewalStatus = "rejected"
	RenewalStatusExpired  RenewalStatus = "expired"
)

type LeaseRenewal struct {
	ID      uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LeaseID uuid.UUID `gorm:"type:uuid;not null;index" json:"lease_id"`

	// New Terms
	NewStartDate    time.Time `gorm:"not null" json:"new_start_date"`
	NewEndDate      time.Time `gorm:"not null" json:"new_end_date"`
	NewRentAmount   float64   `gorm:"not null" json:"new_rent_amount"`
	RentIncrease    float64   `json:"rent_increase"`
	IncreasePercent float64   `json:"increase_percent"`

	// Status
	Status      RenewalStatus `gorm:"type:varchar(50);default:'pending'" json:"status"`
	RequestedBy uuid.UUID     `gorm:"type:uuid" json:"requested_by"`
	RequestedAt time.Time     `gorm:"default:CURRENT_TIMESTAMP" json:"requested_at"`

	// Responses
	LandlordResponse    string     `gorm:"type:varchar(50)" json:"landlord_response,omitempty"`
	LandlordRespondedAt *time.Time `json:"landlord_responded_at,omitempty"`
	TenantResponse      string     `gorm:"type:varchar(50)" json:"tenant_response,omitempty"`
	TenantRespondedAt   *time.Time `json:"tenant_responded_at,omitempty"`

	Notes string `gorm:"type:text" json:"notes"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Lease Lease `gorm:"foreignKey:LeaseID" json:"lease,omitempty"`
}

func (LeaseRenewal) TableName() string {
	return "lease_renewals"
}
