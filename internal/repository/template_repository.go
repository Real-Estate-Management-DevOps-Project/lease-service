package repository

import (
	"lease-service/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TemplateRepository struct {
	db *gorm.DB
}

func NewTemplateRepository(db *gorm.DB) *TemplateRepository {
	return &TemplateRepository{db: db}
}

func (r *TemplateRepository) Create(template *models.LeaseTemplate) error {
	return r.db.Create(template).Error
}

func (r *TemplateRepository) FindByID(id uuid.UUID) (*models.LeaseTemplate, error) {
	var template models.LeaseTemplate
	err := r.db.First(&template, id).Error
	return &template, err
}

func (r *TemplateRepository) FindAll(isActive *bool) ([]models.LeaseTemplate, error) {
	var templates []models.LeaseTemplate
	query := r.db

	if isActive != nil {
		query = query.Where("is_active = ?", *isActive)
	}

	err := query.Order("created_at DESC").Find(&templates).Error
	return templates, err
}

func (r *TemplateRepository) FindByType(templateType models.TemplateType) ([]models.LeaseTemplate, error) {
	var templates []models.LeaseTemplate
	err := r.db.Where("type = ? AND is_active = ?", templateType, true).
		Find(&templates).Error
	return templates, err
}

func (r *TemplateRepository) FindDefault() (*models.LeaseTemplate, error) {
	var template models.LeaseTemplate
	err := r.db.Where("is_default = ? AND is_active = ?", true, true).
		First(&template).Error
	return &template, err
}

func (r *TemplateRepository) Update(template *models.LeaseTemplate) error {
	return r.db.Save(template).Error
}

func (r *TemplateRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.LeaseTemplate{}, id).Error
}
