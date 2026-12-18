package domain

import "gorm.io/gorm"

type Occupation struct {
	gorm.Model
	Name        string `json:"name"`
	Description string `json:"description"`
}
