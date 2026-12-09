package userservice

import (
	"fmt"
	"game-app/entity"
	"game-app/param"
	"game-app/pkg/hash"
	"game-app/pkg/richerror"
)

func (s *Service) Register(req param.RegisterRequest) (param.RegisterResponse, error) {
	// TODO - we should verify phone number by verification code

	// check uniqueness phone number
	exist, err := s.repo.UserExists(req.PhoneNumber)
	if err != nil {
		return param.RegisterResponse{}, richerror.New("userservice.Register").
			WithErr(err).
			WithMessage("failed to check user existence").
			WithKind(richerror.KindUnexpected)
	}
	if exist {
		return param.RegisterResponse{}, richerror.New("userservice.Register").
			WithMessage(fmt.Sprintf("user with phone number %s already exists", req.PhoneNumber)).
			WithKind(richerror.KindInvalid)
	}

	// hash the password
	password := hash.HashPassword(req.Password)

	// create new user in storage
	user := entity.User{
		PhoneNumber: req.PhoneNumber,
		Name:        req.Name,
		Password:    password,
		Role:        entity.UserRole,
	}
	createdUser, err := s.repo.Register(user)
	if err != nil {
		return param.RegisterResponse{}, richerror.New("userservice.Register").
			WithErr(err).
			WithMessage("failed to register user").
			WithKind(richerror.KindUnexpected)
	}

	// return created user
	return param.RegisterResponse{User: createdUser}, nil
}
