package database

import (
	"time"
)

type Database interface {
	Register(user User)
}

type User struct {
	Uuid     string
	Username string
	Token    string
	LastAuth time.Time
}
