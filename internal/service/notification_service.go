package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"lease-service/config"
	"lease-service/internal/database"
	"lease-service/internal/models"
	"lease-service/internal/repository"
	"log"
	"net/http"
	"time"

	"github.com/robfig/cron/v3"
)

var cronScheduler *cron.Cron

// EmailRequest represents the request body for sending email notifications
type EmailRequest struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// sendEmailNotification sends an email via the notification service with error handling
func sendEmailNotification(to, subject, body string) error {
	cfg := config.LoadConfig()

	// Check if email notifications are enabled
	if !cfg.EnableEmailNotifications {
		log.Println("📧 Email notifications are disabled, skipping notification")
		return nil
	}

	// Check if notification service URL is configured
	if cfg.NotificationServiceURL == "" {
		log.Println("⚠️ Notification service URL not configured, skipping notification")
		return nil
	}

	emailReq := EmailRequest{
		To:      to,
		Subject: subject,
		Body:    body,
	}

	jsonData, err := json.Marshal(emailReq)
	if err != nil {
		log.Printf("❌ Failed to marshal email request: %v", err)
		return fmt.Errorf("failed to marshal email request: %w", err)
	}

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	url := fmt.Sprintf("%s/notify/email", cfg.NotificationServiceURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("❌ Failed to create notification request: %v", err)
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		// Log error but don't fail the operation
		log.Printf("⚠️ Failed to reach notification service (service may be down): %v", err)
		return fmt.Errorf("notification service unreachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("⚠️ Notification service returned error status: %d", resp.StatusCode)
		return fmt.Errorf("notification service returned status %d", resp.StatusCode)
	}

	log.Printf("✅ Email notification sent successfully to %s", to)
	return nil
}

func StartCronJobs() {
	cronScheduler = cron.New()

	// Check for expiring leases daily at 9 AM
	cronScheduler.AddFunc("0 9 * * *", checkExpiringLeases)

	// Check for overdue payments daily at 10 AM
	cronScheduler.AddFunc("0 10 * * *", checkOverduePayments)

	// Apply rent escalations daily at 8 AM
	cronScheduler.AddFunc("0 8 * * *", applyRentEscalations)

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

		repo.UpdatePaymentSchedule(&schedule)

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
		repo.Update(&lease)

		// Mark escalation as applied
		now := time.Now()
		escalation.IsApplied = true
		escalation.AppliedAt = &now
		repo.CreateEscalation(&escalation)

		// Notify parties
		sendEscalationNotification(&escalation)
	}
}

func sendRenewalReminder(lease *models.Lease, daysUntilExpiry int) {
	log.Printf("📧 Sending renewal reminder for lease %s (%d days until expiry)",
		lease.LeaseNumber, daysUntilExpiry)

	// Construct email content
	subject := fmt.Sprintf("Lease Renewal Reminder - %s", lease.LeaseNumber)
	body := fmt.Sprintf(`Dear Tenant,

This is a reminder that your lease (Lease Number: %s) will expire in %d days.

Lease Details:
- Property ID: %s
- Expiry Date: %s
- Monthly Rent: $%.2f

Please contact us if you wish to renew your lease or discuss any concerns.

Best regards,
Real Estate Management Team`,
		lease.LeaseNumber,
		daysUntilExpiry,
		lease.PropertyID,
		lease.EndDate.Format("2006-01-02"),
		lease.RentAmount,
	)

	// Send email notification - errors are logged but don't stop the process
	if err := sendEmailNotification("tenant@example.com", subject, body); err != nil {
		log.Printf("⚠️ Failed to send renewal reminder for lease %s: %v", lease.LeaseNumber, err)
	}
}

func sendOverduePaymentNotification(schedule *models.PaymentSchedule) {
	log.Printf("📧 Sending overdue payment notification for schedule %s", schedule.ID)

	// Construct email content
	subject := fmt.Sprintf("Overdue Payment Notice - Payment Schedule %s", schedule.ID)

	lateFeeMsg := ""
	if schedule.LateFeeApplied {
		lateFeeMsg = fmt.Sprintf("\nLate Fee Applied: $%.2f", schedule.LateFeeAmount)
	}

	body := fmt.Sprintf(`Dear Tenant,

This is a notice that your payment is now overdue.

Payment Details:
- Payment ID: %s
- Due Date: %s
- Amount Due: $%.2f%s
- Status: %s

Please make your payment as soon as possible to avoid additional penalties.

Best regards,
Real Estate Management Team`,
		schedule.ID,
		schedule.DueDate.Format("2006-01-02"),
		schedule.Amount,
		lateFeeMsg,
		schedule.Status,
	)

	// Send email notification - errors are logged but don't stop the process
	if err := sendEmailNotification("tenant@example.com", subject, body); err != nil {
		log.Printf("⚠️ Failed to send overdue payment notification for schedule %s: %v", schedule.ID, err)
	}
}

func sendEscalationNotification(escalation *models.RentEscalation) {
	log.Printf("📧 Sending rent escalation notification for lease %s", escalation.LeaseID)

	// Construct email content
	subject := fmt.Sprintf("Rent Escalation Notice - Lease %s", escalation.LeaseID)

	reasonMsg := ""
	if escalation.Reason != "" {
		reasonMsg = fmt.Sprintf("\n- Reason: %s", escalation.Reason)
	}

	body := fmt.Sprintf(`Dear Tenant,

This is a notice that your rent has been escalated as per your lease agreement.

Escalation Details:
- Lease ID: %s
- Previous Rent: $%.2f
- New Rent: $%.2f
- Increase Amount: $%.2f
- Increase Percentage: %.2f%%%s
- Effective Date: %s

This change will be reflected in your next payment schedule.

Best regards,
Real Estate Management Team`,
		escalation.LeaseID,
		escalation.OldRentAmount,
		escalation.NewRentAmount,
		escalation.IncreaseAmount,
		escalation.IncreasePercent,
		reasonMsg,
		escalation.EffectiveDate.Format("2006-01-02"),
	)

	// Send email notification - errors are logged but don't stop the process
	if err := sendEmailNotification("tenant@example.com", subject, body); err != nil {
		log.Printf("⚠️ Failed to send escalation notification for lease %s: %v", escalation.LeaseID, err)
	}
}
