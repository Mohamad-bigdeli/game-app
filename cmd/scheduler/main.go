package main

import (
	"fmt"
	"game-app/adapter/presence"
	redis "game-app/adapter/redis"
	"game-app/config"
	"game-app/data/repository"
	"game-app/scheduler"
	"game-app/service/matchingservice"
	"os"
	"os/signal"
	"time"
)

func main() {

	cfg := config.Load("config.yml")
	fmt.Printf("cfg: %+v\n", cfg)

	matchSvc := setupServices(cfg)

	done := make(chan bool)

	go func() {
		sch, err := scheduler.New(matchSvc)
		if err != nil {
			panic(err)
		}
		sch.Start(done)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	fmt.Println("received interrupt signal, shutting down gracefully..")
	done <- true
	time.Sleep(cfg.Application.GracefulShutdownTimeout)

}

func setupServices(cfg config.Config) matchingservice.Service {
	redisAdapter := redis.NewAdapter(cfg.RedisConfig)
	presenceClient := presenceadapter.New("localhost:8086")
	matchRepo := repository.NewMatchingRepository(redisAdapter)
	matchSvc := matchingservice.New(matchRepo, presenceClient, redisAdapter, cfg.MatchingConfig)
	return matchSvc
}
