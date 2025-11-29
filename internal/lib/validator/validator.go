package validator

import (
	"errors"
	"regexp"

	"github.com/vadimysta/ticket-booking-app/internal/model"
)

var emailRegex = regexp.MustCompile(`^[\w\.\-]+@\w+\.\w+$`)

func ValidateUser(u *model.User) error {
	if u.Email == "" {
		return errors.New("email is required")
	}
	if !emailRegex.MatchString(u.Email) {
		return errors.New("invalid email format")
	}

	if len(u.Password) < 6 {
		return errors.New("password must be at least 6 characters long")
	}

	if u.Role == "" {
		return errors.New("role is required")
	}
	if u.Role != "user" && u.Role != "admin" {
		return errors.New("role must be 'user' or 'admin'")
	}

	return nil
}