package service

import (
	"api/internal/core/domain"
	"api/internal/core/entity"
	"api/internal/core/port"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type UserService struct {
	UserRepository port.UserRepository
}

func NewUserService(userRepository port.UserRepository) *UserService {
	return &UserService{
		UserRepository: userRepository,
	}
}

func (s *UserService) GetUserById(id uint) (*entity.User, error) {

	user, err := s.UserRepository.GetUserDataByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}
	profile, err := s.UserRepository.GetUserProfileByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile by ID: %w", err)
	}

	userEntity := &entity.User{
		UserData:    user,
		UserProfile: profile,
	}
	return userEntity, nil
}

func (s *UserService) SaveUser(userEntity *entity.User) (*domain.UserData, error) {

	if valid, errMsg := ValidateUserData(userEntity.UserData); !valid {
		return &domain.UserData{}, fmt.Errorf("validation failed: %s", errMsg)
	}
	if !ValidateDoesHasAttachment(userEntity.UserProfile) {
		return &domain.UserData{}, fmt.Errorf("validation failed: user profile must have an attatchment")
	}

	user, err := s.UserRepository.CreateUserData(userEntity.UserData)
	if err != nil {
		return &domain.UserData{}, fmt.Errorf("failed to create user data: %w", err)
	}

	userEntity.UserProfile.UserID = user.ID
	profileErr := s.UserRepository.CreateUserProfile(userEntity.UserProfile)
	if profileErr != nil {
		return &domain.UserData{}, fmt.Errorf("failed to create user profile: %w", profileErr)
	}

	return user, nil
}

func ValidateUserData(userData *domain.UserData) (bool, string) {
	if userData == nil {
		return false, "User data is required"
	}

	if !ValidateNameAndSuraname(userData.Name, userData.Surname) {
		return false, "Invalid name or surname"
	}
	if !ValidateEmail(userData.Email) {
		return false, "Invalid email"
	}
	if !ValidatePhone(userData.Phone) {
		return false, "Invalid phone"
	}
	if !ValidateBirthDate(userData.BirthDate) {
		return false, "Invalid birth date"
	}
	if !ValidateOccupation(userData.Occupation) {
		return false, "Invalid occupation"
	}

	return true, ""
}

func ValidateNameAndSuraname(name, surname string) bool {
	return isValidPersonName(name) && isValidPersonName(surname)
}

func ValidateEmail(email string) bool {
	if email == "" || len(email) > 254 || strings.TrimSpace(email) != email {
		return false
	}

	address, err := mail.ParseAddress(email)
	if err != nil || address.Name != "" || address.Address != email {
		return false
	}

	local, domain, found := strings.Cut(address.Address, "@")
	return found &&
		len(local) <= 64 &&
		domain != "" &&
		strings.Contains(domain, ".") &&
		!strings.HasPrefix(domain, ".") &&
		!strings.HasSuffix(domain, ".")
}

func ValidatePhone(phone string) bool {
	if len(phone) != 10 || phone[0] != '0' {
		return false
	}

	for _, char := range phone {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}

func ValidateBirthDate(birthDate time.Time) bool {
	fmt.Println(birthDate)
	if birthDate.IsZero() {
		return false
	}

	fmt.Println(birthDate.Format("2006-01-02"))
	today := time.Now().Truncate(24 * time.Hour)
	return !birthDate.After(today)
}

func ValidateOccupation(occupation string) bool {
	occupation = strings.TrimSpace(occupation)
	if occupation == "" || utf8.RuneCountInString(occupation) > 100 {
		return false
	}

	for _, char := range occupation {
		if unicode.IsControl(char) {
			return false
		}
	}

	return true
}

func isValidPersonName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return false
	}

	hasLetter := false
	canHaveMark := false
	for _, char := range name {
		switch {
		case unicode.IsLetter(char):
			hasLetter = true
			canHaveMark = true
		case unicode.IsMark(char):
			if !canHaveMark {
				return false
			}
		case char == ' ', char == '-', char == '\'', char == '’', char == '.':
			canHaveMark = false
		default:
			return false
		}
	}

	return hasLetter
}

func ValidateDoesHasAttachment(userProfile *domain.UserProfile) bool {
	return userProfile != nil &&
		(userProfile.Filename != "" || userProfile.Filedata != "")
}
