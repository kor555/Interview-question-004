package service

import (
	"api/internal/core/domain"
	"api/internal/core/entity"
	"api/internal/core/port"
)

type OccupationService struct {
	occupationRepo port.OccupationRepository
}

func NewOccupationService(occupationRepo port.OccupationRepository) *OccupationService {
	return &OccupationService{
		occupationRepo: occupationRepo,
	}
}

func (s *OccupationService) CreateOccupation(occupation *domain.Occupation) error {
	return s.occupationRepo.CreateOccupation(occupation)
}

func (s *OccupationService) GetAllOccupations() (*entity.OccupationList, error) {
	return s.occupationRepo.GetAllOccupations()
}
