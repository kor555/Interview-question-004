package service

import (
	"api/internal/core/domain"
	"strings"
	"testing"
	"time"
)

func TestValidateNameAndSuraname(t *testing.T) {
	tests := []struct {
		name, surname string
		want          bool
	}{
		{name: "Jane", surname: "Doe", want: true},
		{name: "Mary Jane", surname: "O’Connor-Smith", want: true},
		{name: "ปิยะพงษ์", surname: "ใจดี", want: true},
		{name: "กานต์", surname: "สุขใจ", want: true},
		{name: "", surname: "Doe", want: false},
		{name: "Jane3", surname: "Doe", want: false},
		{name: "\u0e31สมชาย", surname: "ใจดี", want: false},
		{name: strings.Repeat("a", 101), surname: "Doe", want: false},
	}

	for _, test := range tests {
		t.Run(test.name+"/"+test.surname, func(t *testing.T) {
			if got := ValidateNameAndSuraname(test.name, test.surname); got != test.want {
				t.Errorf("ValidateNameAndSuraname(%q, %q) = %t, want %t", test.name, test.surname, got, test.want)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		email string
		want  bool
	}{
		{email: "jane.doe@example.com", want: true},
		{email: "Jane Doe <jane@example.com>", want: false},
		{email: "jane@example", want: false},
		{email: "jane @example.com", want: false},
		{email: "", want: false},
	}

	for _, test := range tests {
		t.Run(test.email, func(t *testing.T) {
			if got := ValidateEmail(test.email); got != test.want {
				t.Errorf("ValidateEmail(%q) = %t, want %t", test.email, got, test.want)
			}
		})
	}
}

func TestValidatePhone(t *testing.T) {
	tests := []struct {
		phone string
		want  bool
	}{
		{phone: "0123456789", want: true},
		{phone: "012345678", want: false},
		{phone: "01234567890", want: false},
		{phone: "1123456789", want: false},
		{phone: "01234-6789", want: false},
		{phone: " 0123456789", want: false},
		{phone: "０１２３４５６７８９", want: false},
		{phone: "", want: false},
	}

	for _, test := range tests {
		t.Run(test.phone, func(t *testing.T) {
			if got := ValidatePhone(test.phone); got != test.want {
				t.Errorf("ValidatePhone(%q) = %t, want %t", test.phone, got, test.want)
			}
		})
	}
}

func TestValidateBirthDate(t *testing.T) {
	now := time.Now()
	tests := []struct {
		label     string
		birthDate time.Time
		want      bool
	}{
		{label: "1990-05-20", birthDate: time.Date(1990, time.May, 20, 0, 0, 0, 0, time.UTC), want: true},
		{label: "yesterday", birthDate: now.AddDate(0, 0, -1), want: true},
		{label: "tomorrow", birthDate: now.AddDate(0, 0, 1), want: false},
		{label: "2023-02-29", birthDate: time.Time{}, want: false},
		{label: "not-a-date", birthDate: time.Time{}, want: false},
		{label: "empty", birthDate: time.Time{}, want: false},
	}

	for _, test := range tests {
		t.Run(test.label, func(t *testing.T) {
			if got := ValidateBirthDate(test.birthDate); got != test.want {
				t.Errorf("ValidateBirthDate(%q) = %t, want %t", test.label, got, test.want)
			}
		})
	}
}

func TestValidateOccupation(t *testing.T) {
	if !ValidateOccupation("Software Engineer") {
		t.Fatal("expected a non-empty occupation to be valid")
	}
	if ValidateOccupation(" \t ") {
		t.Fatal("expected a blank occupation to be invalid")
	}
	if ValidateOccupation("Software\nEngineer") {
		t.Fatal("expected control characters to be invalid")
	}
	if ValidateOccupation(strings.Repeat("a", 101)) {
		t.Fatal("expected an occupation over 100 characters to be invalid")
	}
}

func TestValidateUserDataNil(t *testing.T) {
	if valid, _ := ValidateUserData(nil); valid {
		t.Fatal("expected nil user data to be invalid")
	}
}

func TestValidateUserDataBirthDate(t *testing.T) {
	userData := &domain.UserData{
		Name:       "Jane",
		Surname:    "Doe",
		Email:      "jane.doe@example.com",
		Phone:      "0123456789",
		BirthDate:  time.Date(1990, time.May, 20, 0, 0, 0, 0, time.UTC),
		Occupation: "Software Engineer",
	}

	if valid, message := ValidateUserData(userData); !valid {
		t.Fatalf("expected valid user data, got %q", message)
	}

	userData.BirthDate = time.Time{}
	if valid, _ := ValidateUserData(userData); valid {
		t.Fatal("expected a zero birth date to be invalid")
	}
}
