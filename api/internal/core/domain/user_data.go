package domain

import (
	"time"

	"gorm.io/gorm"
)

type UserData struct {
	gorm.Model
	Name       string    `json:"name"`
	Surname    string    `json:"surname"`
	Email      string    `json:"email"`
	Phone      string    `json:"phone"`
	BirthDate  time.Time `json:"birth_date"`
	Occupation string    `json:"occupation"`
	Gender     string    `json:"gender"`
}
