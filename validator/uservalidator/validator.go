package uservalidator

import (
	"game-app/param"
	"game-app/pkg/richerror"
	"regexp"

	"github.com/go-ozzo/ozzo-validation/v4"
)

type Validator struct {
}

func New() Validator {
	return Validator{}
}

func (v Validator) ValidateRegisterRequest(req param.RegisterRequest) error {
	const op = "uservalidator.ValidateRegisterRequest"

	err := validation.ValidateStruct(&req,
		validation.Field(&req.Name, validation.Required,
			validation.Length(3, 64).Error("name must bigger than 3 char and smaller than 64 char")),
		validation.Field(&req.PhoneNumber, validation.Required,
			validation.Match(regexp.MustCompile(`^09[0-9]{9}$`))),
		validation.Field(&req.Password, validation.Required,
			validation.Match(regexp.MustCompile(`^[A-Za-z0-9!@#$%*.]{8,}$`))),
	)
	if err != nil {
		return richerror.New(op).WithMessage(err.Error()).WithKind(richerror.KindInvalid).
			WithErr(err).WithMeta(map[string]interface{}{"request": req})
	}

	return nil
}

func (v Validator) ValidateLoginRequest(req param.LoginRequest) error {
	const op = "uservalidator.ValidateLoginRequest"

	err := validation.ValidateStruct(&req,
		validation.Field(&req.PhoneNumber, validation.Required,
			validation.Match(regexp.MustCompile("^09[0-9]{9}$"))),
		validation.Field(&req.Password, validation.Required,
			validation.Match(regexp.MustCompile(`^[A-Za-z0-9!@#$%*.]{8,}$`))),
	)
	if err != nil {
		return richerror.New(op).WithMessage(err.Error()).WithKind(richerror.KindInvalid).
			WithErr(err).WithMeta(map[string]interface{}{"request": req})
	}

	return nil
}
