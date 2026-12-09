package entity

type User struct {
	ID          uint   `database:"id" json:"id"`
	PhoneNumber string `database:"phone_number" json:"phone_number"`
	Name        string `database:"name" json:"name"`
	// password always keep hashed password
	Password string `database:"password" json:"-"`
	Role     Role   `database:"role" json:"role"`
}
