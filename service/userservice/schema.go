package userservice

import (
	"fmt"
	"game-app/entity"
	"game-app/pkg/phonenumber"
)

type RegisterRequest struct {
	PhoneNumber string
	Name        string
}

func (r RegisterRequest) Validate() error {
	if r.PhoneNumber == "" || r.Name == "" {
		return fmt.Errorf("phone number or name is empty")
	}

	if len(r.Name) <= 3 {
		return fmt.Errorf("name is too short")
	}

	if err := phonenumber.ValidatePhoneNumber(r.PhoneNumber); err != nil {
		return err
	}

	return nil
}

type RegisterResponse struct {
	User entity.User
}
