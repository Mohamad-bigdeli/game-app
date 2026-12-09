package param

import (
	"game-app/entity"
	"time"
)

type AddToWaitingListRequest struct {
	UserID   uint            `json:"user_id"`
	Category entity.Category `json:"category"`
}

type AddToWaitingListResponse struct {
	TimeOut time.Duration `json:"time_out"`
}

type MatchWaitedUsersRequest struct {
}

type MatchWaitedUsersResponse struct{}
