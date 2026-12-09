package presenceadapter

import (
	"context"
	"fmt"
	grpcPresence "game-app/contract/protogolang/presence"
	"game-app/param"
	"game-app/pkg/protobuf"
	"game-app/pkg/slice"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	address string
}

func New(address string) Client {
	return Client{address: address}
}

func (c Client) GetPresence(ctx context.Context, request param.GetPresenceRequest) (param.GetPresenceResponse, error) {
	//  TODO : use richerror on all adapter methods
	conn, err := grpc.NewClient(
		c.address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return param.GetPresenceResponse{}, err
	}

	client := grpcPresence.NewPresenceServiceClient(conn)

	res, grErr := client.GetPresence(ctx, &grpcPresence.GetPresenceRequest{UserIds: slice.MapFromUintToUint64(request.UserIDs)})
	if grErr != nil {
		return param.GetPresenceResponse{}, grErr
	}

	fmt.Println(res)

	return protobuf.MapRespFromProtobuf(res), nil
}
