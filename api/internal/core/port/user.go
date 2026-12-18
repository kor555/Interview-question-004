package port

import (
	"api/internal/core/domain"
	"api/internal/core/entity"
)

type UserService interface {
	SaveUser(userEntity *entity.User) (*domain.UserData, error)
	GetUserById(id uint) (*entity.User, error)
}

type UserRepository interface {
	CreateUserData(userData *domain.UserData) (*domain.UserData, error)
	GetUserDataByID(id uint) (*domain.UserData, error)

	CreateUserProfile(userProfile *domain.UserProfile) error
	GetUserProfileByID(id uint) (*domain.UserProfile, error)
}
