package service

import (
	"lease-service/config"
	"lease-service/internal/database"
	"lease-service/internal/models"
	"lease-service/internal/repository"
	"log"
	"time"

	"github.com/robfig/cron/v3"
)

var cronScheduler *cron.Cron

func StartCronJobs() {
	cronScheduler = cron.New()

	// Check for expiring leases daily at 9 AM
	if _, err := cronScheduler.AddFunc("0 9 * * *", checkExpiringLeases); err != nil {
		log.Printf("Error adding cron job checkExpiringLeases: %v", err)
	}

	// Check for overdue payments daily at 10 AM
	if _, err := cronScheduler.AddFunc("0 10 * * *", checkOverduePayments); err != nil {
		log.Printf("Error adding cron job checkOverduePayments: %v", err)
	}

	// Apply rent escalations daily at 8 AM
	if _, err := cronScheduler.AddFunc("0 8 * * *", applyRentEscalations); err != nil {
		log.Printf("Error adding cron job applyRentEscalations: %v", err)
	}

	cronScheduler.Start()
	log.Println("✅ Cron jobs started")
}

func checkExpiringLeases() {
	cfg := config.LoadConfig()
	repo := repository.NewLeaseRepository(database.GetDB())

	for _, days := range cfg.RenewalReminderDays {
		leases, err := repo.FindExpiringLeases(days)
		if err != nil {
			log.Printf("Error finding expiring leases: %v", err)
			continue
		}

		for _, lease := range leases {
			sendRenewalReminder(&lease, days)
		}
	}
}

func checkOverduePayments() {
	repo := repository.NewLeaseRepository(database.GetDB())

	schedules, err := repo.GetOverduePayments()
	if err != nil {
		log.Printf("Error finding overdue payments: %v", err)
		return
	}

	for _, schedule := range schedules {
		// Update status to overdue
		schedule.Status = models.PaymentStatusOverdue

		// Calculate and apply late fees
		lease := schedule.Lease
		if lease.LateFeePercentage > 0 {
			lateFee := schedule.Amount * (lease.LateFeePercentage / 100)
			schedule.LateFeeAmount = lateFee
			schedule.LateFeeApplied = true
		} else if lease.LateFeeAmount > 0 {
			schedule.LateFeeAmount = lease.LateFeeAmount
			schedule.LateFeeApplied = true
		}

		if err := repo.UpdatePaymentSchedule(&schedule); err != nil {
			log.Printf("Error updating payment schedule %s: %v", schedule.ID, err)
			continue
		}

		// Send overdue notification
		sendOverduePaymentNotification(&schedule)
	}
}

func applyRentEscalations() {
	repo := repository.NewLeaseRepository(database.GetDB())

	escalations, err := repo.GetPendingEscalations()
	if err != nil {
		log.Printf("Error finding pending escalations: %v", err)
		return
	}

	for _, escalation := range escalations {
		// Update lease rent amount
		lease := escalation.Lease
		lease.RentAmount = escalation.NewRentAmount
		if err := repo.Update(&lease); err != nil {
			log.Printf("Error updating lease %s: %v", lease.ID, err)
			continue
		}

		// Mark escalation as applied
		now := time.Now()
		escalation.IsApplied = true
		escalation.AppliedAt = &now
		if err := repo.CreateEscalation(&escalation); err != nil {
			log.Printf("Error creating/updating escalation %s: %v", escalation.ID, err)
			continue
		}

		// Notify parties
		sendEscalationNotification(&escalation)
	}
}

func sendRenewalReminder(lease *models.Lease, daysUntilExpiry int) {
	log.Printf("📧 Sending renewal reminder for lease %s (%d days until expiry)",
		lease.LeaseNumber, daysUntilExpiry)
	// TODO: Implement actual email/SMS sending
}

func sendOverduePaymentNotification(schedule *models.PaymentSchedule) {
	log.Printf("📧 Sending overdue payment notification for schedule %s", schedule.ID)
	// TODO: Implement actual notification sending
}

func sendEscalationNotification(escalation *models.RentEscalation) {
	log.Printf("📧 Sending rent escalation notification for lease %s", escalation.LeaseID)
	// TODO: Implement actual notification sending
}
