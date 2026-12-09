package userservice

import (
	"context"
	"game-app/param"
	"game-app/pkg/richerror"
)

// GetProfile service all request inputs should be sanitized
func (s *Service) GetProfile(ctx context.Context, req param.GetProfileRequest) (param.GetProfileResponse, error) {
	// get user by id and responded the user info
	user, err := s.repo.GetUserByID(ctx, req.UserID)
	if err != nil {
		return param.GetProfileResponse{}, richerror.New("userservice.GetProfile").WithErr(err).
			WithMessage("failed to get user by id").WithMeta(map[string]interface{}{"req": req})

	}

	return param.GetProfileResponse{ID: user.ID, Name: user.Name, PhoneNumber: user.PhoneNumber, Role: user.Role.String()}, nil
}
