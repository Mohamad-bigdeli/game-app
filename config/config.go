package config

import (
	"game-app/adapter/redis"
	"game-app/data/database"
	"game-app/service/authservice"
	"game-app/service/matchingservice"
	"game-app/service/presenceservice"
	"time"
)

type Application struct {
	GracefulShutdownTimeout time.Duration `koanf:"graceful_shutdown_timeout"`
}

type HTTPServerConfig struct {
	Port int `koanf:"port"`
}

type Config struct {
	Application      Application            `koanf:"application"`
	HTTPServerConfig HTTPServerConfig       `koanf:"http_server"`
	AuthConfig       authservice.Config     `koanf:"auth"`
	MysqlConfig      database.MysqlConfig   `koanf:"mysql"`
	MatchingConfig   matchingservice.Config `koanf:"matching"`
	PresenceConfig   presenceservice.Config `koanf:"presence"`
	RedisConfig      redis.Config           `koanf:"redis"`
}
