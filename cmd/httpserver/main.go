package main

import (
	"context"
	"fmt"
	"game-app/adapter/presence"
	"game-app/adapter/redis"
	"game-app/config"
	"game-app/data/database"
	"game-app/data/repository"
	"game-app/delivery/httpserver"
	"game-app/delivery/httpserver/backofficeuserhanler"
	"game-app/delivery/httpserver/matchinghandler"
	"game-app/delivery/httpserver/userhandler"
	"game-app/service/authorizationservice"
	"game-app/service/authservice"
	"game-app/service/backofficeuserservice"
	"game-app/service/matchingservice"
	"game-app/service/presenceservice"
	"game-app/service/userservice"
	"game-app/validator/matchingvalidator"
	"game-app/validator/uservalidator"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
)

func main() {

	go func() {
		http.ListenAndServe(":8099", nil)
	}()

	cfg := config.Load("config.yml")

	// TODO : add command for migrations
	//mgr := migrator.New(cfg.MysqlConfig)
	//mgr.Up()

	// TODO : add struct and add these returned items as struct field
	backofficeSvc, authSvc, userSvc, authorizationSvc, uV, matchingSvc, mV, presenceSvc := setupServices(cfg)
	userHandler := userhandler.New(cfg.AuthConfig, authSvc, userSvc, uV)
	backofficeHandler := backofficeuserhanler.New(backofficeSvc, authSvc, authorizationSvc, cfg.AuthConfig)
	matchingHandler := matchinghandler.New(cfg.AuthConfig, authSvc, matchingSvc, mV, presenceSvc)

	server := httpserver.New(cfg, userHandler, backofficeHandler, matchingHandler)
	go func() {
		server.Serve()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx := context.Background()
	ctxWithTimeout, cancel := context.WithTimeout(ctx, cfg.Application.GracefulShutdownTimeout)
	defer cancel()

	if err := server.Router.Shutdown(ctxWithTimeout); err != nil {
		fmt.Println("http server error shutdown:", err)
	}

	fmt.Println("http server shutdown gracefully...")
	<-ctxWithTimeout.Done()
}

func setupServices(cfg config.Config) (backofficeuserservice.Service, authservice.Service, userservice.Service,
	authorizationservice.Service, uservalidator.Validator, matchingservice.Service, matchingvalidator.Validator,
	presenceservice.Service) {
	authSvc := authservice.New(cfg.AuthConfig)
	backofficeSvc := backofficeuserservice.New()
	mysqlDB := database.NewMysqlDB(cfg.MysqlConfig)
	accessControlRepo := repository.NewAccessControlRepo(mysqlDB.Conn)
	authorizationSvc := authorizationservice.New(accessControlRepo)
	userRepo := repository.NewUserRepo(mysqlDB.Conn)
	userSvc := userservice.New(userRepo, &authSvc)
	redisClient := redis.NewAdapter(cfg.RedisConfig)
	matchingRepo := repository.NewMatchingRepository(redisClient)
	presenceClient := presenceadapter.New("localhost:8086")
	matchingSvc := matchingservice.New(matchingRepo, presenceClient, redisClient, cfg.MatchingConfig)
	matchingV := matchingvalidator.New()
	presenceRepo := repository.NewPresenceRepository(redisClient)
	presenceSvc := presenceservice.New(presenceRepo, cfg.PresenceConfig)
	uV := uservalidator.New()

	return backofficeSvc, authSvc, userSvc, authorizationSvc, uV, matchingSvc, matchingV, presenceSvc
}
