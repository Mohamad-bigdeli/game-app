package matchinghandler

import (
	"game-app/service/authservice"
	"game-app/service/matchingservice"
	"game-app/service/presenceservice"
	"game-app/validator/matchingvalidator"
)

type Handler struct {
	authConfig        authservice.Config
	authService       authservice.Service
	matchingSvc       matchingservice.Service
	matchingValidator matchingvalidator.Validator
	presenceSvc       presenceservice.Service
}

func New(authConfig authservice.Config, authService authservice.Service, matchingSvc matchingservice.Service,
	matchingValidator matchingvalidator.Validator, presenceSvc presenceservice.Service) Handler {
	return Handler{authConfig: authConfig, authService: authService, matchingSvc: matchingSvc,
		matchingValidator: matchingValidator, presenceSvc: presenceSvc}
}
