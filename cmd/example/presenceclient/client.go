package main

import (
	"context"
	presenceadapter "game-app/adapter/presence"
	"game-app/param"
	"log"
	"time"
)

func main() {
	//var grpcClient = &grpc.ClientConn{}
	start := time.Now()

	client := presenceadapter.New("localhost:8086")
	resp, rErr := client.GetPresence(context.Background(), param.GetPresenceRequest{UserIDs: []uint{1, 2}})
	if rErr != nil {
		log.Fatalf("could not get presence: %v", rErr)
	}
	log.Println(resp)
	end := time.Now()
	latency := end.Sub(start)
	log.Println(latency)
}
