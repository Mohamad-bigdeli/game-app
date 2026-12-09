package matchingvalidator

import (
	"errors"
	"game-app/entity"
	"game-app/param"
	"game-app/pkg/richerror"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

func New() Validator {
	return Validator{}
}

type Validator struct {
}

func (v Validator) ValidateAddToWaitingListRequest(req param.AddToWaitingListRequest) error {
	const op = "validator.ValidateAddToWaitingListRequest"

	err := validation.ValidateStruct(&req,
		validation.Field(&req.UserID, validation.Required),
		validation.Field(&req.Category, validation.Required, validation.By(v.isCategoryValid)),
	)
	if err != nil {
		return richerror.New(op).WithKind(richerror.KindInvalid).WithMessage(err.Error())
	}

	return nil
}

func (v Validator) isCategoryValid(value interface{}) error {
	category := value.(entity.Category)
	ok := category.IsValid()
	if !ok {
		return errors.New("Category is not valid")
	}

	return nil
}
