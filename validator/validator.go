package validator

import (
	"errors"
	"regexp"
	"user_management_api/model"
)

func ValidateData(user model.UserInfo) error {
	if user.Name == "" {
		return errors.New("name can't be empty")
	}
	if user.Email == "" {
		return errors.New("email can't be empty")
	}
	emailregex := regexp.MustCompile(`^[^@]+@[^@]+\.[^@]+$`)
	if !emailregex.MatchString(user.Email) {
		return errors.New("invalid Email format")
	}

	return nil
}
