package service

import (
	"encoding/json"
	"lease-service/internal/dto"
	"lease-service/internal/models"
	"lease-service/internal/repository"

	"github.com/google/uuid"
)

type TemplateService struct {
	repo *repository.TemplateRepository
}

func NewTemplateService(repo *repository.TemplateRepository) *TemplateService {
	return &TemplateService{repo: repo}
}

func (s *TemplateService) CreateTemplate(createdBy uuid.UUID, req *dto.CreateTemplateRequest) (*models.LeaseTemplate, error) {
	clausesJSON, _ := json.Marshal(req.Clauses)

	template := &models.LeaseTemplate{
		Name:                     req.Name,
		Type:                     req.Type,
		Description:              req.Description,
		DefaultDurationMonths:    req.DefaultDurationMonths,
		DefaultPaymentFrequency:  req.DefaultPaymentFrequency,
		DefaultPaymentDueDay:     req.DefaultPaymentDueDay,
		DefaultGracePeriodDays:   req.DefaultGracePeriodDays,
		DefaultLateFeePercentage: req.DefaultLateFeePercentage,
		TermsTemplate:            req.TermsTemplate,
		Clauses:                  string(clausesJSON),
		IsActive:                 true,
		IsDefault:                req.IsDefault,
		CreatedBy:                createdBy,
	}

	if err := s.repo.Create(template); err != nil {
		return nil, err
	}

	return s.repo.FindByID(template.ID)
}

func (s *TemplateService) GetTemplateByID(id uuid.UUID) (*models.LeaseTemplate, error) {
	return s.repo.FindByID(id)
}

func (s *TemplateService) GetAllTemplates(isActive *bool) ([]models.LeaseTemplate, error) {
	return s.repo.FindAll(isActive)
}

func (s *TemplateService) UpdateTemplate(id uuid.UUID, req *dto.UpdateTemplateRequest) (*models.LeaseTemplate, error) {
	template, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		template.Name = *req.Name
	}
	if req.Description != nil {
		template.Description = *req.Description
	}
	if req.DefaultDurationMonths != nil {
		template.DefaultDurationMonths = *req.DefaultDurationMonths
	}
	if req.DefaultPaymentDueDay != nil {
		template.DefaultPaymentDueDay = *req.DefaultPaymentDueDay
	}
	if req.DefaultGracePeriodDays != nil {
		template.DefaultGracePeriodDays = *req.DefaultGracePeriodDays
	}
	if req.DefaultLateFeePercentage != nil {
		template.DefaultLateFeePercentage = *req.DefaultLateFeePercentage
	}
	if req.TermsTemplate != nil {
		template.TermsTemplate = *req.TermsTemplate
	}
	if req.IsActive != nil {
		template.IsActive = *req.IsActive
	}

	if err := s.repo.Update(template); err != nil {
		return nil, err
	}

	return s.repo.FindByID(template.ID)
}

func (s *TemplateService) DeleteTemplate(id uuid.UUID) error {
	return s.repo.Delete(id)
}
