package database

type Database interface {
	Register(user User)
	Update(user User) error
}

type User struct {
	UserUid  string
	Username *string
	Password *string `json:"password,omitempty"`
	Token    *string `json:"token"`
}
