package services

import (
	"server/internal/models"
	"server/internal/repository"
)

type PolicyService struct {
	repo *repository.PolicyRepository
}

func NewPolicyService(repo *repository.PolicyRepository) *PolicyService {
	return &PolicyService{repo: repo}
}

func (s *PolicyService) CreatePolicy(p models.Policy) error {
	return s.repo.Create(p)
}

func (s *PolicyService) GetPolicies() ([]models.Policy, error) {
	return s.repo.GetAll()
}
