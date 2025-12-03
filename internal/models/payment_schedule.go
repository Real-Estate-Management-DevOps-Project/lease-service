package models

import (
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "pending"
	PaymentStatusPaid    PaymentStatus = "paid"
	PaymentStatusOverdue PaymentStatus = "overdue"
	PaymentStatusPartial PaymentStatus = "partial"
	PaymentStatusWaived  PaymentStatus = "waived"
)

type PaymentSchedule struct {
	ID      uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LeaseID uuid.UUID `gorm:"type:uuid;not null;index" json:"lease_id"`

	DueDate  time.Time `gorm:"not null;index" json:"due_date"`
	Amount   float64   `gorm:"not null" json:"amount"`
	Currency string    `gorm:"size:3;default:'USD'" json:"currency"`

	Status     PaymentStatus `gorm:"type:varchar(50);default:'pending'" json:"status"`
	PaidAmount float64       `gorm:"default:0" json:"paid_amount"`
	PaidDate   *time.Time    `json:"paid_date,omitempty"`

	LateFeeApplied bool    `gorm:"default:false" json:"late_fee_applied"`
	LateFeeAmount  float64 `gorm:"default:0" json:"late_fee_amount"`

	PaymentMethod string `gorm:"size:50" json:"payment_method,omitempty"`
	TransactionID string `gorm:"size:255" json:"transaction_id,omitempty"`

	Notes string `gorm:"type:text" json:"notes"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Lease Lease `gorm:"foreignKey:LeaseID" json:"lease,omitempty"`
}

func (PaymentSchedule) TableName() string {
	return "payment_schedules"
}
