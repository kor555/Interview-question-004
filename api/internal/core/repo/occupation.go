package repo

import (
	"api/internal/core/domain"
	"api/internal/core/entity"

	"gorm.io/gorm"
)

type OccupationRepository struct {
	db *gorm.DB
}

func NewOccupationRepository(db *gorm.DB) *OccupationRepository {
	db.AutoMigrate(&domain.Occupation{})
	return &OccupationRepository{
		db: db,
	}
}

func (r *OccupationRepository) CreateOccupation(occupation *domain.Occupation) error {
	result := r.db.Create(occupation)
	return result.Error
}

func (r *OccupationRepository) GetAllOccupations() (*entity.OccupationList, error) {
	var occupations []domain.Occupation
	result := r.db.Find(&occupations)

	return &entity.OccupationList{
		Occupations: occupations,
		Total:       len(occupations),
	}, result.Error
}

///
// todo
// getById
// update
// delete
///
