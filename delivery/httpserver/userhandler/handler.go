package userhandler

import (
	"game-app/service/authservice"
	"game-app/service/userservice"
	"game-app/validator/uservalidator"
)

type Handler struct {
	authConfig    authservice.Config
	authService   authservice.Service
	userService   userservice.Service
	userValidator uservalidator.Validator
}

func New(authConfig authservice.Config, authService authservice.Service, userService userservice.Service, userValidator uservalidator.Validator) Handler {
	return Handler{authConfig: authConfig, authService: authService, userService: userService, userValidator: userValidator}
}
