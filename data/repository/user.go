package repository

import (
	"context"
	"database/sql"
	"errors"
	"game-app/entity"
	"game-app/pkg/errmsg"
	"game-app/pkg/richerror"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Register(u entity.User) (entity.User, error) {
	query := `INSERT INTO users (name, phone_number, password, role) VALUES (?, ?, ?, ?)`

	result, err := r.db.Exec(query, u.Name, u.PhoneNumber, u.Password, u.Role.String())
	if err != nil {
		return entity.User{}, richerror.New("userrepo.Register").
			WithErr(err).
			WithMessage("failed to insert user").
			WithKind(richerror.KindUnexpected)
	}

	lastID, err := result.LastInsertId()
	if err != nil {
		return entity.User{}, richerror.New("userrepo.Register").
			WithErr(err).
			WithMessage("failed to get last insert id").
			WithKind(richerror.KindUnexpected)
	}

	u.ID = uint(lastID)
	u.Password = ""

	return u, nil
}

func (r *UserRepository) UserExists(phoneNumber string) (bool, error) {
	query := `SELECT id FROM users WHERE phone_number = ? AND deleted_at IS NULL LIMIT 1`

	var id uint
	err := r.db.QueryRow(query, phoneNumber).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, richerror.New("userrepo.UserExists").
			WithErr(err).
			WithMessage("failed to check user existence").
			WithKind(richerror.KindUnexpected)
	}

	return true, nil
}

func (r *UserRepository) GetUserByPhoneNumber(phoneNumber string) (entity.User, error) {
	query := `
		SELECT id, name, phone_number, password, role, created_at, updated_at, deleted_at
		FROM users 
		WHERE phone_number = ? AND deleted_at IS NULL 
		LIMIT 1`

	userRow := r.db.QueryRow(query, phoneNumber)

	user, err := ScanUser(userRow)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.User{}, richerror.New("userrepo.GetUserByPhoneNumber").
				WithErr(err).
				WithMessage(errmsg.ErrMessageNotFound).
				WithKind(richerror.KindNotFound)
		}
		return entity.User{}, richerror.New("userrepo.GetUserByPhoneNumber").
			WithErr(err).
			WithMessage(errmsg.ErrMessageCantScanQueryResult).
			WithKind(richerror.KindUnexpected)
	}

	return user, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, userID uint) (entity.User, error) {
	query := `
		SELECT id, name, phone_number, password, role, created_at, updated_at, deleted_at
		FROM users 
		WHERE id = ? AND deleted_at IS NULL 
		LIMIT 1`

	userRow := r.db.QueryRowContext(ctx, query, userID)

	user, err := ScanUser(userRow)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.User{}, richerror.New("userrepo.GetUserByID").
				WithErr(err).
				WithMessage(errmsg.ErrMessageNotFound).
				WithKind(richerror.KindNotFound)
		}
		return entity.User{}, richerror.New("userrepo.GetUserByID").
			WithErr(err).
			WithMessage(errmsg.ErrMessageCantScanQueryResult).
			WithKind(richerror.KindUnexpected)
	}

	return user, nil
}
