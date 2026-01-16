package userservice

import (
	"fmt"
	"game-app/entity"
)

type Service struct {
	repo Repository
}

type Repository interface {
	IsPhoneNumberUnique(phoneNumber string) (bool, error)
	Register(u entity.User) (entity.User, error)
}

func New(repo Repository) *Service {
	return &Service{}
}

func (s Service) Register(req RegisterRequest) (RegisterResponse, error) {
	// TODO - we should verify phone number by verification code

	// validate request params
	if err := req.Validate(); err != nil {
		return RegisterResponse{}, err
	}

	// check uniqueness phone number
	if isUnique, err := s.repo.IsPhoneNumberUnique(req.PhoneNumber); err != nil || !isUnique {
		if err != nil {
			return RegisterResponse{}, fmt.Errorf("unexpected error: %w", err)
		}
		if !isUnique {
			return RegisterResponse{}, fmt.Errorf("phone number %s is already used", req.PhoneNumber)
		}
	}

	// create new user in storage
	user := entity.User{
		PhoneNumber: req.PhoneNumber,
		Name:        req.Name,
	}
	createdUser, err := s.repo.Register(user)
	if err != nil {
		return RegisterResponse{}, fmt.Errorf("unexpected error: %w", err)
	}

	// return created user
	return RegisterResponse{User: createdUser}, nil
}
