package database

import (
	"errors"
	"fmt"
)

type MemoryDatabase struct {
	Data map[string]*User
}

var UserNotFound = errors.New("the specified user was not found")

func (m *MemoryDatabase) Update(user User) error {
	if data, ok := m.Data[user.UserUid]; ok {
		if user.Password != nil {
			data.Password = user.Password
		}

		if user.Username != nil {
			data.Username = user.Username
		}

		if user.Token != nil {
			data.Token = user.Token
		}
		return nil
	}

	return UserNotFound
}

func NewMemoryDatabase() Database {
	return &MemoryDatabase{Data: map[string]*User{}}
}

func (m *MemoryDatabase) Register(user User) {
	for s, u := range m.Data {
		if u.Token == user.Token {
			fmt.Println("Token Match, reusing uuid: " + user.UserUid)
			m.Data[s] = &user
			return
		}
	}

	m.Data[user.UserUid] = &user
	fmt.Println("Setting new user with token, uuid: " + user.UserUid)
}
