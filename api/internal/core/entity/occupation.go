package entity

import "api/internal/core/domain"

type OccupationList struct {
	Occupations []domain.Occupation `json:"occupations"`
	Total       int                 `json:"total"`
}
