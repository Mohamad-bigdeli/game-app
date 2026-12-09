package backofficeuserhanler

import (
	"game-app/service/authorizationservice"
	"game-app/service/authservice"
	"game-app/service/backofficeuserservice"
)

type Handler struct {
	backOfficeUserService backofficeuserservice.Service
	authService           authservice.Service
	authorizationService  authorizationservice.Service
	authConfig            authservice.Config
}

func New(backOfficeUserService backofficeuserservice.Service, authService authservice.Service, authorizationService authorizationservice.Service, authConfig authservice.Config) Handler {
	return Handler{backOfficeUserService: backOfficeUserService, authService: authService, authorizationService: authorizationService, authConfig: authConfig}
}
