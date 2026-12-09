package authorizationservice

import (
	"game-app/entity"
	"game-app/pkg/richerror"
)

type Repository interface {
	GetUserPermissionTitles(UserID uint, role entity.Role) ([]entity.PermissionTitle, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) Service {
	return Service{repo: repo}
}

func (s Service) CheckAccess(userID uint, role entity.Role, permissions ...entity.PermissionTitle) (bool, error) {
	const op = "authorizationservice.CheckAccess"

	permissionTitles, err := s.repo.GetUserPermissionTitles(userID, role)
	if err != nil {
		return false, richerror.New(op).WithErr(err)
	}

	for _, permissionTitle := range permissionTitles {
		for _, permission := range permissions {
			if permission == permissionTitle {
				return true, nil
			}
		}
	}

	return false, nil
}
