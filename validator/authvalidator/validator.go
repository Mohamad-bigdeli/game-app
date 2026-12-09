package authvalidator

import (
	"game-app/param"
	"game-app/pkg/phonenumber"
	"game-app/pkg/richerror"
)

type Validator struct {
}

func (v Validator) ValidateLoginRequest(req param.LoginRequest) error {
	const op = "auth.validator.ValidateLoginRequest"
	if req.PhoneNumber == "" || req.Password == "" {
		return richerror.New(op).WithKind(richerror.KindInvalid).WithMessage("phone number or password is missing")
	}

	if err := phonenumber.ValidatePhoneNumber(req.PhoneNumber); err != nil {
		return richerror.New(op).WithErr(err).WithKind(richerror.KindInvalid).WithMessage(err.Error())
	}

	if len(req.Password) < 8 {
		return richerror.New(op).WithKind(richerror.KindInvalid).WithMessage("password is too short")
	}
	// TODO - check the password with regex pattern

	return nil
}
