package presenceservice

import (
	"context"
	"fmt"
	"game-app/param"
	"game-app/pkg/richerror"
	"time"
)

type Config struct {
	PresenceExpirationTime time.Duration `koanf:"presence_expiration_time"`
	PresencePrefix         string        `koanf:"presence_prefix"`
}
type Service struct {
	config Config
	repo   Repo
}

type Repo interface {
	Upsert(ctx context.Context, key string, timeStamp int64, ttl time.Duration) error
	GetPresence(ctx context.Context, prefixKey string, userIDs []uint) (map[uint]int64, error)
}

func New(repo Repo, cfg Config) Service {
	return Service{
		repo:   repo,
		config: cfg,
	}
}

func (s Service) UpsertPresence(ctx context.Context, req param.UpsertPresenceRequest) (param.UpsertPresenceResponse, error) {
	const op = "presenceservice.UpsertPresence"
	key := fmt.Sprintf("%s:%d", s.config.PresencePrefix, req.TimeStamp)

	err := s.repo.Upsert(ctx, key, req.TimeStamp, s.config.PresenceExpirationTime)
	if err != nil {
		return param.UpsertPresenceResponse{}, richerror.New(op).WithErr(err)
	}

	return param.UpsertPresenceResponse{}, nil
}

func (s Service) GetPresence(ctx context.Context, req param.GetPresenceRequest) (param.GetPresenceResponse, error) {
	list, err := s.repo.GetPresence(ctx, s.config.PresencePrefix, req.UserIDs)
	if err != nil {
		return param.GetPresenceResponse{}, err
	}

	var respItems = make([]param.GetPresenceItemResponse, 0)

	for k, v := range list {
		respItems = append(respItems, param.GetPresenceItemResponse{UserID: k, TimeStamp: v})
	}

	return param.GetPresenceResponse{Items: respItems}, nil
}
