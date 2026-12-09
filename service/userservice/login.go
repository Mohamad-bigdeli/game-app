package userservice

import (
	"game-app/param"
	"game-app/pkg/hash"
	"game-app/pkg/richerror"
)

func (s *Service) Login(req param.LoginRequest) (param.LoginResponse, error) {

	// check the existence of phone number from repository
	// get the user by phone_number
	user, err := s.repo.GetUserByPhoneNumber(req.PhoneNumber)
	if err != nil {
		return param.LoginResponse{}, richerror.New("userservice.Login").WithErr(err).
			WithMeta(map[string]interface{}{"phone_number": req.PhoneNumber})
	}

	// hash the password
	password := hash.HashPassword(req.Password)

	// compare user.Password with the req.Password
	if user.Password != password {
		return param.LoginResponse{}, richerror.New("userservice.Login").
			WithMessage("invalid credentials").
			WithKind(richerror.KindInvalid)
	}

	// generate access token
	accessToken, atErr := s.authSvc.CreateAccessToken(user)
	if atErr != nil {
		return param.LoginResponse{}, richerror.New("userservice.Login").
			WithErr(err).
			WithMessage("failed to create access token").
			WithKind(richerror.KindUnexpected)
	}

	// generate refresh token
	refreshToken, rtErr := s.authSvc.CreateRefreshToken(user)
	if rtErr != nil {
		return param.LoginResponse{}, richerror.New("userservice.Login").
			WithErr(err).
			WithMessage("failed to create refresh token").
			WithKind(richerror.KindUnexpected)
	}

	// return user and token
	return param.LoginResponse{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}
