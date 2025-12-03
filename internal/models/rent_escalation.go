package models

import (
	"time"

	"github.com/google/uuid"
)

type RentEscalation struct {
	ID      uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	LeaseID uuid.UUID `gorm:"type:uuid;not null;index" json:"lease_id"`

	EffectiveDate   time.Time `gorm:"not null" json:"effective_date"`
	OldRentAmount   float64   `gorm:"not null" json:"old_rent_amount"`
	NewRentAmount   float64   `gorm:"not null" json:"new_rent_amount"`
	IncreaseAmount  float64   `json:"increase_amount"`
	IncreasePercent float64   `json:"increase_percent"`

	Reason    string     `gorm:"size:255" json:"reason"`
	IsApplied bool       `gorm:"default:false" json:"is_applied"`
	AppliedAt *time.Time `json:"applied_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`

	Lease Lease `gorm:"foreignKey:LeaseID" json:"lease,omitempty"`
}

func (RentEscalation) TableName() string {
	return "rent_escalations"
}
