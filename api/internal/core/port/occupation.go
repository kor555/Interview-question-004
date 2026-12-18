package port

import (
	"api/internal/core/domain"
	"api/internal/core/entity"
)

type OccupationService interface {
	CreateOccupation(occupation *domain.Occupation) error
	GetAllOccupations() (*entity.OccupationList, error)
}

type OccupationRepository interface {
	CreateOccupation(occupation *domain.Occupation) error
	GetAllOccupations() (*entity.OccupationList, error)
}
