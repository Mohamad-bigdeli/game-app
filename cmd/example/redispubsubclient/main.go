package main

import (
	"context"
	"encoding/base64"
	"fmt"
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

	subscriber := adapter.Client().Subscribe(context.Background(), topic)

	for {
		msg, err := subscriber.ReceiveMessage(context.Background())
		if err != nil {
			panic(err)
		}

		payload, err := base64.StdEncoding.DecodeString(msg.Payload)
		if err != nil {
			panic(err)
		}

		var pbMu protocMatching.MatchUsers
		if err := proto.Unmarshal(payload, &pbMu); err != nil {
			panic(err)
		}

		mu := entity.MatchedUsers{
			Category: entity.Category(pbMu.Category),
			UserIDs:  slice.MapFromUint64ToUint(pbMu.UserIds),
		}

		fmt.Println("received message from", msg.Channel)
		fmt.Printf("%+v\n", mu)

	}
}
