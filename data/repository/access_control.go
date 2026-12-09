package repository

import (
	"database/sql"
	"game-app/entity"
	"game-app/pkg/errmsg"
	"game-app/pkg/richerror"
	"game-app/pkg/slice"
	"strings"
)

type AccessControlRepository struct {
	db *sql.DB
}

func NewAccessControlRepo(db *sql.DB) *AccessControlRepository {
	return &AccessControlRepository{db: db}
}

func (r *AccessControlRepository) GetUserPermissionTitles(UserID uint, role entity.Role) ([]entity.PermissionTitle, error) {
	const op = "accesscontrolrepo.GetUserPermissionTitles"

	query := `SELECT id, actor_type, actor_id, permission_id, created_at 
    		  FROM access_controls 
    		  WHERE actor_type = ? AND actor_id = ?;`
	var roleACLs []entity.AccessControl
	rows, err := r.db.Query(query, entity.RoleActorType, role)
	if err != nil {
		return nil, richerror.New(op).WithErr(err).WithKind(richerror.KindUnexpected)
	}
	defer rows.Close()
	if rows != nil {
		for rows.Next() {
			acl, err := ScanAccessControl(rows)
			if err != nil {
				return nil, richerror.New(op).WithErr(err).WithKind(richerror.KindUnexpected).WithMessage(errmsg.ErrMessageCantScanQueryResult)
			}
			roleACLs = append(roleACLs, acl)
		}
		if err := rows.Err(); err != nil {
			return nil, richerror.New(op).WithErr(err).WithKind(richerror.KindUnexpected).WithMessage(errmsg.ErrMessageSomthingIsWrong)
		}
	}

	var userACLs []entity.AccessControl
	userRows, err := r.db.Query(query, entity.UserActorType, UserID)
	if err != nil {
		return nil, richerror.New(op).WithErr(err).WithKind(richerror.KindUnexpected).WithMessage(errmsg.ErrMessageSomthingIsWrong)
	}
	defer userRows.Close()
	if userRows != nil {
		for userRows.Next() {
			acl, err := ScanAccessControl(userRows)
			if err != nil {
				return nil, richerror.New(op).WithErr(err).WithKind(richerror.KindUnexpected).WithMessage(errmsg.ErrMessageCantScanQueryResult)
			}
			userACLs = append(userACLs, acl)
		}
		if err := userRows.Err(); err != nil {
			return nil, richerror.New(op).WithErr(err).WithKind(richerror.KindUnexpected).WithMessage(errmsg.ErrMessageSomthingIsWrong)
		}
	}

	// merge ACLs by permission id
	permissionIDs := make([]uint, 0)
	for _, r := range roleACLs {
		if !slice.DoseExist(permissionIDs, r.PermissionID) {
			permissionIDs = append(permissionIDs, r.PermissionID)
		}
	}

	for _, u := range userACLs {
		if !slice.DoseExist(permissionIDs, u.PermissionID) {
			permissionIDs = append(permissionIDs, u.PermissionID)
		}
	}

	if len(permissionIDs) == 0 {
		return nil, nil
	}

	args := make([]interface{}, len(permissionIDs))
	for i, id := range permissionIDs {
		args[i] = id
	}
	getPermissionsQuery := "SELECT id, title, created_at FROM permissions WHERE id IN (?" +
		strings.Repeat(",?", len(permissionIDs)-1) + ")"
	permissionRows, err := r.db.Query(getPermissionsQuery, args...)
	if err != nil {
		return nil, richerror.New(op).WithErr(err).WithKind(richerror.KindUnexpected).WithMessage(errmsg.ErrMessageSomthingIsWrong)
	}
	defer permissionRows.Close()

	permissionTitles := make([]entity.PermissionTitle, 0)

	if permissionRows != nil {
		for permissionRows.Next() {
			permission, err := ScanPermission(permissionRows)
			if err != nil {
				return nil, richerror.New(op).WithErr(err).WithKind(richerror.KindUnexpected).WithMessage(errmsg.ErrMessageCantScanQueryResult)
			}
			permissionTitles = append(permissionTitles, entity.PermissionTitle(permission.Title))

		}
		if err := permissionRows.Err(); err != nil {
			return nil, richerror.New(op).WithErr(err).WithKind(richerror.KindUnexpected).WithMessage(errmsg.ErrMessageSomthingIsWrong)
		}
	}

	return permissionTitles, nil
}
