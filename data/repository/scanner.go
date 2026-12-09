package repository

import (
	"database/sql"
	"game-app/entity"
	"time"
)

type Scanner interface {
	Scan(dest ...any) error
}

func ScanAccessControl(scanner Scanner) (entity.AccessControl, error) {
	var createdAt time.Time
	var acl entity.AccessControl
	err := scanner.Scan(&acl.ID, &acl.ActorType, &acl.ActorID, &acl.PermissionID, &createdAt)

	return acl, err
}

func ScanPermission(scanner Scanner) (entity.Permission, error) {
	var createdAt time.Time
	var permission entity.Permission
	err := scanner.Scan(&permission.ID, &permission.Title, &createdAt)

	return permission, err
}

func ScanUser(scanner Scanner) (entity.User, error) {
	var user entity.User
	var roleStr string
	var createdAt time.Time
	var updatedAt time.Time
	var deletedAt sql.NullTime

	err := scanner.Scan(
		&user.ID,
		&user.Name,
		&user.PhoneNumber,
		&user.Password,
		&roleStr,
		&createdAt,
		&updatedAt,
		&deletedAt,
	)

	user.Role = entity.MapToRoleEntity(roleStr)

	return user, err
}
