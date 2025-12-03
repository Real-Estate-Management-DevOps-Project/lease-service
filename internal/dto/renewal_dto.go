package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateRenewalRequest struct {
	NewStartDate  time.Time `json:"new_start_date" validate:"required"`
	NewEndDate    time.Time `json:"new_end_date" validate:"required,gtfield=NewStartDate"`
	NewRentAmount float64   `json:"new_rent_amount" validate:"required,gt=0"`
	Notes         string    `json:"notes"`
}

type RespondToRenewalRequest struct {
	Response string `json:"response" validate:"required,oneof=approve reject"`
	Notes    string `json:"notes"`
}

type TerminateLeaseRequest struct {
	TerminationType string    `json:"termination_type" validate:"required,oneof=normal early eviction"`
	Reason          string    `json:"reason" validate:"required"`
	TerminationDate time.Time `json:"termination_date" validate:"required"`
	NoticeDate      time.Time `json:"notice_date" validate:"required"`
	PenaltyAmount   float64   `json:"penalty_amount" validate:"gte=0"`
	Notes           string    `json:"notes"`
}

type RecordPaymentRequest struct {
	ScheduleID    uuid.UUID `json:"schedule_id" validate:"required"`
	Amount        float64   `json:"amount" validate:"required,gt=0"`
	PaymentMethod string    `json:"payment_method" validate:"required"`
	TransactionID string    `json:"transaction_id"`
	Notes         string    `json:"notes"`
}

type PaginationResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalPages int         `json:"total_pages"`
}
