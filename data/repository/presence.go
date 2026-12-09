package repository

import (
	"context"
	redisAdapter "game-app/adapter/redis"
	"game-app/pkg/richerror"
	"time"
)

type PresenceRepository struct {
	redisAdapter redisAdapter.Adapter
}

func NewPresenceRepository(redisAdapter redisAdapter.Adapter) PresenceRepository {
	return PresenceRepository{redisAdapter: redisAdapter}
}

func (r PresenceRepository) Upsert(ctx context.Context, key string, timeStamp int64, ttl time.Duration) error {
	const op = "presencerepo.Upsert"

	_, err := r.redisAdapter.Client().Set(ctx, key, timeStamp, ttl).Result()
	if err != nil {
		return richerror.New(op).WithKind(richerror.KindUnexpected).WithErr(err).WithMessage(err.Error())
	}

	return nil
}

func (r PresenceRepository) GetPresence(ctx context.Context, prefixKey string, userIDs []uint) (map[uint]int64, error) {
	// TODO : implement me
	// TODO : How to get multiple redis key at once?

	m := make(map[uint]int64)

	for _, userID := range userIDs {
		m[userID] = time.Now().Add(time.Millisecond * -100).UnixMicro()
	}

	return m, nil
}
