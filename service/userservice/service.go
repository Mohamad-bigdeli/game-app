package userservice

import (
	"context"
	"game-app/entity"
)

type AuthGenerator interface {
	CreateAccessToken(user entity.User) (string, error)
	CreateRefreshToken(user entity.User) (string, error)
}

type Repository interface {
	Register(u entity.User) (entity.User, error)
	UserExists(phoneNumber string) (bool, error)
	GetUserByPhoneNumber(phoneNumber string) (entity.User, error)
	GetUserByID(ctx context.Context, userID uint) (entity.User, error)
}

type Service struct {
	authSvc AuthGenerator
	repo    Repository
}

func New(repo Repository, authSvc AuthGenerator) Service {
	return Service{repo: repo, authSvc: authSvc}
}
