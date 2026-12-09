package protobufencoder

import (
	"encoding/base64"
	protocMatching "game-app/contract/protogolang/matching"
	"game-app/entity"
	"game-app/pkg/slice"

	"google.golang.org/protobuf/proto"
)

func EncodeMatchingUsersMatchedEvent(mu entity.MatchedUsers) string {
	protoMessage := protocMatching.MatchUsers{
		Category: string(mu.Category),
		UserIds:  slice.MapFromUintToUint64(mu.UserIDs)}
	payload, err := proto.Marshal(&protoMessage)
	if err != nil {
		// TODO : log
		// TODO : update metrics
	}

	payloadStr := base64.StdEncoding.EncodeToString(payload)

	return payloadStr
}

func MatchingUsersMatchedEvent(data string) entity.MatchedUsers {
	payload, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		// TODO : log
		// TODO : update metrics
	}

	var pbMu protocMatching.MatchUsers
	if umErr := proto.Unmarshal(payload, &pbMu); umErr != nil {
		// TODO : log
		// TODO : update metrics
	}

	mu := entity.MatchedUsers{
		Category: entity.Category(pbMu.Category),
		UserIDs:  slice.MapFromUint64ToUint(pbMu.UserIds)}

	return mu

}
