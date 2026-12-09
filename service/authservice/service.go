package authservice

import (
	"game-app/entity"
	"game-app/pkg/richerror"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type Service struct {
	config Config
}

type Config struct {
	JwtSignKey            string        `koanf:"jwt_sign_key"`
	AccessExpirationTime  time.Duration `koanf:"access_expiration_time"`
	RefreshExpirationTime time.Duration `koanf:"refresh_expiration_time"`
	AccessSubject         string        `koanf:"access_subject"`
	RefreshSubject        string        `koanf:"refresh_subject"`
}

func New(config Config) Service {
	return Service{config: config}
}

func (s *Service) CreateAccessToken(user entity.User) (string, error) {
	return s.createToken(user.ID, user.Role, s.config.AccessSubject, s.config.AccessExpirationTime)
}

func (s *Service) CreateRefreshToken(user entity.User) (string, error) {
	return s.createToken(user.ID, user.Role, s.config.RefreshSubject, s.config.RefreshExpirationTime)
}

func (s *Service) VerifyToken(bearerToken string) (*Claims, error) {
	rawToken := strings.Replace(bearerToken, "Bearer ", "", 1)
	token, err := jwt.ParseWithClaims(rawToken, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JwtSignKey), nil
	})
	if err != nil {
		return nil, richerror.New("authservice.VerifyToken").
			WithErr(err).
			WithMessage("failed to parse token").
			WithKind(richerror.KindInvalid)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, richerror.New("authservice.VerifyToken").
		WithMessage("invalid token claims").
		WithKind(richerror.KindInvalid)
}

func (s *Service) createToken(userID uint, role entity.Role, subject string, expirationTime time.Duration) (string, error) {
	claims := &Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expirationTime)),
		},
		UserID: userID,
		Role:   role,
	}
	// TODO - add sign method in auth config
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.config.JwtSignKey))
	if err != nil {
		return "", richerror.New("authservice.createToken").
			WithErr(err).
			WithMessage("failed to sign token").
			WithKind(richerror.KindUnexpected)
	}

	return tokenString, nil
}
