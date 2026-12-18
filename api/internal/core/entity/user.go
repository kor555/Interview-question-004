package entity

import "api/internal/core/domain"

type User struct {
	UserData    *domain.UserData    `json:"user_data"`
	UserProfile *domain.UserProfile `json:"user_profile"`
}
