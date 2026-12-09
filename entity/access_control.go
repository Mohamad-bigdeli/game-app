package entity

type AccessControl struct {
	ID           uint      `database:"id" json:"id"`
	ActorID      uint      `database:"actor_id" json:"actor_id"`
	ActorType    ActorType `database:"actor_type" json:"actor_type"`
	PermissionID uint      `database:"permission_id" json:"permission_id"`
}

type ActorType string

const (
	RoleActorType = "role"
	UserActorType = "user"
)
