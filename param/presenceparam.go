package param

type UpsertPresenceRequest struct {
	UserID    uint
	TimeStamp int64
}

type UpsertPresenceResponse struct {
}

type GetPresenceRequest struct {
	UserIDs []uint
}

type GetPresenceResponse struct {
	Items []GetPresenceItemResponse
}

type GetPresenceItemResponse struct {
	UserID    uint
	TimeStamp int64
}
