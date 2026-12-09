package protobuf

import (
	grpcPresence "game-app/contract/protogolang/presence"
	"game-app/param"
)

func MapRespToProtobuf(in param.GetPresenceResponse) *grpcPresence.GetPresenceResponse {
	r := &grpcPresence.GetPresenceResponse{}

	for _, item := range in.Items {
		r.Items = append(r.Items, &grpcPresence.GetPresenceItem{UserId: uint64(item.UserID), Timestamp: item.TimeStamp})
	}

	return r
}

func MapRespFromProtobuf(in *grpcPresence.GetPresenceResponse) param.GetPresenceResponse {
	r := param.GetPresenceResponse{}

	for _, item := range in.Items {
		r.Items = append(r.Items, param.GetPresenceItemResponse{
			UserID:    uint(item.UserId),
			TimeStamp: item.Timestamp,
		})
	}

	return r
}
