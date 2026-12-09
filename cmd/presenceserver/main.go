package main

import (
	"game-app/adapter/redis"
	"game-app/config"
	"game-app/data/repository"
	"game-app/delivery/grpcserver/presenceserver"
	"game-app/service/presenceservice"
)

func main() {

	cfg := config.Load("config.yml")

	redisClient := redis.NewAdapter(cfg.RedisConfig)
	presenceRepo := repository.NewPresenceRepository(redisClient)
	presenceSvc := presenceservice.New(presenceRepo, cfg.PresenceConfig)
	
	server := presenceserver.NewGrpcServer(presenceSvc)
	server.Start()
}
