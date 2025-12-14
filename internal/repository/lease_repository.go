package repository

import (
	"lease-service/internal/models"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LeaseRepository struct {
	db *gorm.DB
}

func NewLeaseRepository(db *gorm.DB) *LeaseRepository {
	return &LeaseRepository{db: db}
}

func (r *LeaseRepository) Create(lease *models.Lease) error {
	log.Printf("[REPOSITORY] Creating lease in database - LeaseNumber: %s, LandlordID: %s, TenantID: %s", 
		lease.LeaseNumber, lease.LandlordID.String(), lease.TenantID.String())
	
	err := r.db.Create(lease).Error
	if err != nil {
		log.Printf("[REPOSITORY] ERROR: Failed to create lease: %v", err)
		return err
	}
	
	log.Printf("[REPOSITORY] Lease created successfully with ID: %s", lease.ID.String())
	return nil
}

func (r *LeaseRepository) FindByID(id uuid.UUID) (*models.Lease, error) {
	var lease models.Lease
	err := r.db.Preload("Template").
		Preload("PaymentSchedules").
		Preload("Escalations").
		Preload("Renewals").
		Preload("Termination").
		First(&lease, id).Error
	return &lease, err
}

func (r *LeaseRepository) FindByLeaseNumber(number string) (*models.Lease, error) {
	var lease models.Lease
	err := r.db.Where("lease_number = ?", number).First(&lease).Error
	return &lease, err
}

func (r *LeaseRepository) FindByLandlord(landlordID uuid.UUID, limit, offset int) ([]models.Lease, int64, error) {
	var leases []models.Lease
	var total int64

	db := r.db.Model(&models.Lease{}).Where("landlord_id = ?", landlordID)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&leases).Error
	return leases, total, err
}

func (r *LeaseRepository) FindByTenant(tenantID uuid.UUID, limit, offset int) ([]models.Lease, int64, error) {
	var leases []models.Lease
	var total int64

	db := r.db.Model(&models.Lease{}).Where("tenant_id = ?", tenantID)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&leases).Error
	return leases, total, err
}

func (r *LeaseRepository) FindByProperty(propertyID uuid.UUID) ([]models.Lease, error) {
	var leases []models.Lease
	err := r.db.Where("property_id = ?", propertyID).
		Order("created_at DESC").
		Find(&leases).Error
	return leases, err
}

func (r *LeaseRepository) FindExpiringLeases(days int) ([]models.Lease, error) {
	var leases []models.Lease
	expiryDate := time.Now().AddDate(0, 0, days)

	err := r.db.Where("status = ? AND end_date <= ? AND end_date > ?",
		models.LeaseStatusActive, expiryDate, time.Now()).
		Find(&leases).Error
	return leases, err
}

func (r *LeaseRepository) Update(lease *models.Lease) error {
	return r.db.Save(lease).Error
}

func (r *LeaseRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Lease{}, id).Error
}

func (r *LeaseRepository) CreatePaymentSchedule(schedule *models.PaymentSchedule) error {
	return r.db.Create(schedule).Error
}

func (r *LeaseRepository) GetPaymentSchedules(leaseID uuid.UUID) ([]models.PaymentSchedule, error) {
	var schedules []models.PaymentSchedule
	err := r.db.Where("lease_id = ?", leaseID).
		Order("due_date ASC").
		Find(&schedules).Error
	return schedules, err
}

func (r *LeaseRepository) UpdatePaymentSchedule(schedule *models.PaymentSchedule) error {
	return r.db.Save(schedule).Error
}

func (r *LeaseRepository) FindPaymentScheduleByID(id uuid.UUID) (*models.PaymentSchedule, error) {
	var schedule models.PaymentSchedule
	err := r.db.First(&schedule, id).Error
	if err != nil {
		return nil, err
	}
	return &schedule, nil
}

func (r *LeaseRepository) GetOverduePayments() ([]models.PaymentSchedule, error) {
	var schedules []models.PaymentSchedule
	err := r.db.Where("status = ? AND due_date < ?",
		models.PaymentStatusPending, time.Now()).
		Preload("Lease").
		Find(&schedules).Error
	return schedules, err
}

func (r *LeaseRepository) CreateRenewal(renewal *models.LeaseRenewal) error {
	return r.db.Create(renewal).Error
}

func (r *LeaseRepository) FindRenewalByID(id uuid.UUID) (*models.LeaseRenewal, error) {
	var renewal models.LeaseRenewal
	err := r.db.Preload("Lease").First(&renewal, id).Error
	return &renewal, err
}

func (r *LeaseRepository) UpdateRenewal(renewal *models.LeaseRenewal) error {
	return r.db.Save(renewal).Error
}

func (r *LeaseRepository) CreateTermination(termination *models.LeaseTermination) error {
	return r.db.Create(termination).Error
}

func (r *LeaseRepository) UpdateTermination(termination *models.LeaseTermination) error {
	return r.db.Save(termination).Error
}

func (r *LeaseRepository) CreateEscalation(escalation *models.RentEscalation) error {
	return r.db.Create(escalation).Error
}

func (r *LeaseRepository) GetPendingEscalations() ([]models.RentEscalation, error) {
	var escalations []models.RentEscalation
	err := r.db.Where("is_applied = ? AND effective_date <= ?",
		false, time.Now()).
		Preload("Lease").
		Find(&escalations).Error
	return escalations, err
}
