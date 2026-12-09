package protobufencoder

import (
	"encoding/base64"
	"game-app/contract/protogolang/notification"
	"game-app/entity"

	"google.golang.org/protobuf/proto"
)

func EncodeNotification(n entity.Notification) string {
	pbMu := notification.Notification{
		Type:    n.EventType,
		Payload: n.Payload,
	}

	payload, err := proto.Marshal(&pbMu)
	if err != nil {
		// TODO - log error
		// TODO - update metrics
		return ""
	}

	return base64.StdEncoding.EncodeToString(payload)
}

func DecodeNotification(data string) entity.Notification {
	payload, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		// TODO - log
		// TODO - update metrics
		return entity.Notification{}
	}

	n := notification.Notification{}
	if err := proto.Unmarshal(payload, &n); err != nil {
		// TODO - log
		// TODO - update metrics
		return entity.Notification{}
	}

	return entity.Notification{
		EventType: n.Type,
		Payload:   n.Payload,
	}

}
