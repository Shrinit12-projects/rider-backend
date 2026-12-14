package utils

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

func GeneratePasswordHash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func ComparePassword(hashPassword string, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password))
	return err
}

func ConfirmPasswordCheck(password string, confirmPassword string) bool {
	return password == confirmPassword
}

// ValidatePassword checks common security requirements and returns all unmet rules.
func ValidatePassword(password string) error {
	var errs []error

	// 1. Check length (using RuneCountInString so multi-byte characters count as 1)
	length := utf8.RuneCountInString(password)
	if length < 8 {
		errs = append(errs, errors.New("password must be at least 8 characters long"))
	}
	if length > 72 {
		// Note: bcrypt truncates passwords at 72 bytes, so capping length is good practice
		errs = append(errs, errors.New("password must not exceed 72 characters"))
	}

	// 2. Check character composition
	var hasUpper, hasLower, hasDigit, hasSpecial bool

	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		case unicode.IsSpace(r):
			errs = append(errs, errors.New("password must not contain spaces"))
		}
	}

	if !hasUpper {
		errs = append(errs, errors.New("password must include at least one uppercase letter"))
	}
	if !hasLower {
		errs = append(errs, errors.New("password must include at least one lowercase letter"))
	}
	if !hasDigit {
		errs = append(errs, errors.New("password must include at least one number"))
	}
	if !hasSpecial {
		errs = append(errs, errors.New("password must include at least one special character"))
	}

	// 3. Optional: Block common weak passwords
	common := []string{"password", "12345678", "qwertyui"}
	for _, weak := range common {
		if strings.EqualFold(password, weak) {
			errs = append(errs, errors.New("password is too common"))
			break
		}
	}

	// Combine all validation failures into a single error (Go 1.20+)
	return errors.Join(errs...)
}
