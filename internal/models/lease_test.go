package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestLeaseStatusConstants(t *testing.T) {
	tests := []struct {
		name   string
		status LeaseStatus
		want   string
	}{
		{"draft status", LeaseStatusDraft, "draft"},
		{"active status", LeaseStatusActive, "active"},
		{"expired status", LeaseStatusExpired, "expired"},
		{"terminated status", LeaseStatusTerminated, "terminated"},
		{"renewed status", LeaseStatusRenewed, "renewed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.status) != tt.want {
				t.Errorf("LeaseStatus = %v, want %v", tt.status, tt.want)
			}
		})
	}
}

func TestPaymentFrequencyConstants(t *testing.T) {
	tests := []struct {
		name      string
		frequency PaymentFrequency
		want      string
	}{
		{"monthly frequency", FrequencyMonthly, "monthly"},
		{"quarterly frequency", FrequencyQuarterly, "quarterly"},
		{"yearly frequency", FrequencyYearly, "yearly"},
		{"bi-monthly frequency", FrequencyBiMonthly, "bi-monthly"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.frequency) != tt.want {
				t.Errorf("PaymentFrequency = %v, want %v", tt.frequency, tt.want)
			}
		})
	}
}

func TestLeaseStructCreation(t *testing.T) {
	t.Run("creates lease with valid data", func(t *testing.T) {
		landlordID := uuid.New()
		tenantID := uuid.New()
		propertyID := uuid.New()
		startDate := time.Now()
		endDate := time.Now().AddDate(1, 0, 0)

		lease := Lease{
			LeaseNumber:      "LS-2024-001",
			LandlordID:       landlordID,
			TenantID:         tenantID,
			PropertyID:       propertyID,
			StartDate:        startDate,
			EndDate:          endDate,
			Status:           LeaseStatusDraft,
			RentAmount:       1500.00,
			Currency:         "USD",
			PaymentFrequency: FrequencyMonthly,
			PaymentDueDay:    1,
			GracePeriodDays:  5,
		}

		if lease.LeaseNumber != "LS-2024-001" {
			t.Errorf("LeaseNumber = %v, want LS-2024-001", lease.LeaseNumber)
		}
		if lease.RentAmount != 1500.00 {
			t.Errorf("RentAmount = %v, want 1500.00", lease.RentAmount)
		}
		if lease.Status != LeaseStatusDraft {
			t.Errorf("Status = %v, want %v", lease.Status, LeaseStatusDraft)
		}
	})

	t.Run("creates lease with optional fields", func(t *testing.T) {
		lease := Lease{
			LeaseNumber:     "LS-2024-002",
			SecurityDeposit: 3000.00,
			PetDeposit:      500.00,
			AutoRenew:       true,
		}

		if lease.SecurityDeposit != 3000.00 {
			t.Errorf("SecurityDeposit = %v, want 3000.00", lease.SecurityDeposit)
		}
		if !lease.AutoRenew {
			t.Error("AutoRenew should be true")
		}
	})
}

func TestLeaseEscalation(t *testing.T) {
	t.Run("lease with escalation enabled", func(t *testing.T) {
		lease := Lease{
			HasEscalation:       true,
			EscalationRate:      5.0,
			EscalationFrequency: "yearly",
		}

		if !lease.HasEscalation {
			t.Error("HasEscalation should be true")
		}
		if lease.EscalationRate != 5.0 {
			t.Errorf("EscalationRate = %v, want 5.0", lease.EscalationRate)
		}
	})

	t.Run("lease without escalation", func(t *testing.T) {
		lease := Lease{
			HasEscalation:  false,
			EscalationRate: 0,
		}

		if lease.HasEscalation {
			t.Error("HasEscalation should be false")
		}
		if lease.EscalationRate != 0 {
			t.Errorf("EscalationRate = %v, want 0", lease.EscalationRate)
		}
	})
}

func TestLeaseDuration(t *testing.T) {
	t.Run("calculates lease duration", func(t *testing.T) {
		startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
		endDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

		lease := Lease{
			StartDate: startDate,
			EndDate:   endDate,
		}

		duration := lease.EndDate.Sub(lease.StartDate)
		expectedDays := 366 // 2024 is a leap year

		actualDays := int(duration.Hours() / 24)
		if actualDays != expectedDays {
			t.Errorf("Lease duration = %v days, want %v days", actualDays, expectedDays)
		}
	})
}

func TestLeaseFinancialCalculations(t *testing.T) {
	t.Run("calculates total deposit", func(t *testing.T) {
		lease := Lease{
			SecurityDeposit: 3000.00,
			PetDeposit:      500.00,
		}

		totalDeposit := lease.SecurityDeposit + lease.PetDeposit
		if totalDeposit != 3500.00 {
			t.Errorf("Total deposit = %v, want 3500.00", totalDeposit)
		}
	})

	t.Run("calculates late fee", func(t *testing.T) {
		lease := Lease{
			RentAmount:        1500.00,
			LateFeePercentage: 5.0,
			LateFeeAmount:     0,
		}

		calculatedLateFee := lease.RentAmount * (lease.LateFeePercentage / 100)
		expectedLateFee := 75.00

		if calculatedLateFee != expectedLateFee {
			t.Errorf("Calculated late fee = %v, want %v", calculatedLateFee, expectedLateFee)
		}
	})
}
