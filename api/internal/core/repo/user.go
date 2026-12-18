package repo

import (
	"api/internal/core/domain"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	db.AutoMigrate(&domain.UserData{})
	db.AutoMigrate(&domain.UserProfile{})
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) CreateUserData(userData *domain.UserData) (*domain.UserData, error) {
	result := r.db.Create(userData)
	if result.Error != nil {
		return nil, result.Error
	}
	return userData, nil
}

func (r *UserRepository) GetUserDataByID(id uint) (*domain.UserData, error) {
	var userData domain.UserData
	result := r.db.First(&userData, id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &userData, nil
}

// todo
// update user data
// delete user data

func (r *UserRepository) CreateUserProfile(userProfile *domain.UserProfile) error {
	result := r.db.Create(userProfile)
	return result.Error
}

func (r *UserRepository) GetUserProfileByID(id uint) (*domain.UserProfile, error) {
	var userProfile domain.UserProfile
	result := r.db.First(&userProfile, id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &userProfile, nil
}

// todo
// update user profile
// delete user profile
