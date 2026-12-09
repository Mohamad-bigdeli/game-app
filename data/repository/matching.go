package repository

import (
	"context"
	"fmt"
	redisAdapter "game-app/adapter/redis"
	"game-app/entity"
	"game-app/pkg/richerror"
	"strconv"
	"time"

	"github.com/labstack/gommon/log"
	"github.com/redis/go-redis/v9"
)

type MatchingRepository struct {
	dbAdapter redisAdapter.Adapter
}

func NewMatchingRepository(adapter redisAdapter.Adapter) MatchingRepository {
	return MatchingRepository{dbAdapter: adapter}
}

// TODO : add to config in usecase layer
const WaitingListPrefix = "waitinglist"

func (r MatchingRepository) AddToWaitingList(userID uint, category entity.Category) error {
	const op = "matchingrepository.AddToWaitingList"
	_, err := r.dbAdapter.Client().ZAdd(context.Background(),
		getCategoryKey(category),
		redis.Z{Score: float64(time.Now().UnixMicro()),
			Member: fmt.Sprintf("%d", userID),
		}).Result()
	if err != nil {
		return richerror.New(op).WithKind(richerror.KindUnexpected).WithErr(err)
	}

	return nil
}

func (r MatchingRepository) GetWaitingListByCategory(ctx context.Context, category entity.Category) ([]entity.WaitingMember, error) {
	const op = "matchingrepository.GetWaitingListByCategory"

	// TODO : add to config
	min := strconv.Itoa(int(time.Now().Add(-200000 * time.Hour).UnixMicro()))
	max := strconv.Itoa(int(time.Now().UnixMicro()))

	list, err := r.dbAdapter.Client().ZRangeByScoreWithScores(ctx, getCategoryKey(category), &redis.ZRangeBy{
		Min:    min,
		Max:    max,
		Offset: 0,
		Count:  0,
	}).Result()
	if err != nil {
		return nil, richerror.New(op).WithKind(richerror.KindUnexpected).WithErr(err)
	}

	var result []entity.WaitingMember
	for _, l := range list {
		userID, _ := strconv.Atoi(l.Member.(string))
		result = append(result, entity.WaitingMember{
			UserID:    uint(userID),
			Category:  category,
			Timestamp: int64(l.Score),
		})
	}

	return result, nil
}

func getCategoryKey(category entity.Category) string {
	return fmt.Sprintf("%s:%s", WaitingListPrefix, category)
}

func (r MatchingRepository) RemoveUsersFromWaitingList(userIDs []uint, category entity.Category) {
	// TODO : add 5 to config

	if len(userIDs) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	members := make([]any, 0)
	for _, u := range userIDs {
		members = append(members, strconv.Itoa(int(u)))
	}

	numberOfRemovedMembers, err := r.dbAdapter.Client().ZRem(ctx, getCategoryKey(category), members...).Result()
	if err != nil {
		log.Errorf("Failed to remove users from WaitingList: %v", err)
		// TODO : log error and update metrics
	}

	log.Printf("Removed %d users from WaitingList", numberOfRemovedMembers)
	// TODO : update metrics

}
