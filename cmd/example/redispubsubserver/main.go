package main

import (
	"context"
	"encoding/base64"
	redisAdapter "game-app/adapter/redis"
	"game-app/config"
	protocMatching "game-app/contract/protogolang/matching"
	"game-app/entity"
	"game-app/pkg/slice"

	"google.golang.org/protobuf/proto"
)

func main() {
	cfg := config.Load("config.yml")

	adapter := redisAdapter.NewAdapter(cfg.RedisConfig)
	topic := "matching.users_matched"
	mu := entity.MatchedUsers{
		Category: entity.FootballCategory,
		UserIDs:  []uint{1, 2},
	}

	protoMessage := protocMatching.MatchUsers{
		Category: string(mu.Category),
		UserIds:  slice.MapFromUintToUint64(mu.UserIDs),
	}

	payload, err := proto.Marshal(&protoMessage)
	if err != nil {
		panic(err)
	}

	payloadStr := base64.StdEncoding.EncodeToString(payload)

	if err := adapter.Client().Publish(context.Background(), topic, payloadStr).Err(); err != nil {
		panic(err)
	}
}
