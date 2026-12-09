package redis

import (
	"context"
	"game-app/entity"
	"time"

	"github.com/labstack/gommon/log"
)

func (a Adapter) Publish(event entity.Event, payload string) {

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	if _, err := a.Client().Publish(ctx, string(event), payload).Result(); err != nil {
		log.Errorf("redis publish error: %v", err)
		// TODO : log error and update metrics
	}

	// TODO : update metrics
}
