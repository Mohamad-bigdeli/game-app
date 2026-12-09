package presenceserver

import (
	"context"
	"fmt"
	"game-app/param"
	"game-app/pkg/protobuf"
	"game-app/pkg/slice"
	"game-app/service/presenceservice"
	"log"
	"net"

	grpcPresence "game-app/contract/protogolang/presence"

	"google.golang.org/grpc"
)

type Server struct {
	grpcPresence.UnimplementedPresenceServiceServer
	presenceSvc presenceservice.Service
}

func NewGrpcServer(presenceSvc presenceservice.Service) Server {
	return Server{
		presenceSvc: presenceSvc,
	}
}

func (s Server) Start() {
	// tcp port
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", 8086))
	if err != nil {
		panic(err)
	}

	// pb presence server -> s

	// grpc server
	grpcServer := grpc.NewServer()

	// pb presence server register into grpc server
	grpcPresence.RegisterPresenceServiceServer(grpcServer, s)

	// serve grpc server by listener
	log.Println("grpc server start")
	gsErr := grpcServer.Serve(listener)
	if gsErr != nil {
		log.Fatal(gsErr)
	}
}

func (s Server) GetPresence(
	ctx context.Context, req *grpcPresence.GetPresenceRequest) (*grpcPresence.GetPresenceResponse, error) {
	result, err := s.presenceSvc.GetPresence(ctx, param.GetPresenceRequest{
		UserIDs: slice.MapFromUint64ToUint(req.GetUserIds()),
	})

	if err != nil {
		return nil, err
	}

	return protobuf.MapRespToProtobuf(result), nil
}
