package database

import (
	"errors"
	"fmt"
	"time"
)

type MemoryDatabase struct {
	Data map[string]User
}

func NewMemoryDatabase() Database {
	return &MemoryDatabase{Data: map[string]User{}}
}

func (m *MemoryDatabase) Register(user User) {
	for s, u := range m.Data {
		if u.Token == user.Token {
			fmt.Println("Token Match, reusing uuid: " + user.Uuid)
			m.Data[s] = user
			_ = m.UpdateLastUsed(user.Uuid)
			return
		}
	}

	m.Data[user.Uuid] = user
	fmt.Println("Setting new user with token, uuid: " + user.Uuid)
	_ = m.UpdateLastUsed(user.Uuid)
}

var UserNotFound = errors.New("the specified user was not found")

func (m *MemoryDatabase) UpdateLastUsed(userUid string) error {
	data, ok := m.Data[userUid]
	if !ok {
		return UserNotFound
	}

	data.LastAuth = time.Now()
	return nil
}
