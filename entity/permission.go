package entity

type Permission struct {
	ID    uint   `database:"id" json:"id"`
	Title string `database:"title" json:"title"`
}

type PermissionTitle string

const (
	UserListPermission   = PermissionTitle("user-list")
	UserDeletePermission = PermissionTitle("user-delete")
)
