package web

import (
	"encoding/json"
	"jsonEval/service/database"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ResponseRequest struct {
	UserUID uuid.UUID `json:"userUID"`
}

func TestGinRegisterWithoutUUID(t *testing.T) {
	db := database.MemoryDatabase{
		Data: map[string]database.User{},
	}

	router := CreateRouter(&db)
	w := httptest.NewRecorder()

	data := &RegisterRequest{
		Token:    "123",
		Username: "123",
	}

	marshal, err := json.Marshal(data)
	require.NoError(t, err)

	router.ServeHTTP(w, httptest.NewRequest("POST", "/register", strings.NewReader(string(marshal))))
	body := w.Body.String()

	response := &ResponseRequest{}
	err = json.Unmarshal([]byte(body), response)
	require.NoError(t, err)

	assert.Contains(t, body, "userUID")

	result, ok := db.Data[response.UserUID.String()]
	assert.True(t, ok)
	assert.NotEmpty(t, result.Username)
	assert.NotEmpty(t, result.Token)
	assert.NotEmpty(t, result.LastAuth)
	assert.NotEmpty(t, result.Uuid)
}

func TestGinRegisterWithUUID(t *testing.T) {
	db := database.MemoryDatabase{
		Data: map[string]database.User{},
	}

	router := CreateRouter(&db)
	w := httptest.NewRecorder()

	data := &RegisterRequest{
		Token:    "123",
		Username: "123",
		UserUID:  func() *string { v := uuid.New().String(); return &v }(),
	}

	marshal, err := json.Marshal(data)
	require.NoError(t, err)

	router.ServeHTTP(w, httptest.NewRequest("POST", "/register", strings.NewReader(string(marshal))))
	body := w.Body.String()

	response := &ResponseRequest{}
	err = json.Unmarshal([]byte(body), response)
	require.NoError(t, err)

	assert.Contains(t, body, "userUID")

	result, ok := db.Data[response.UserUID.String()]
	assert.True(t, ok)
	assert.NotEmpty(t, result.Username)
	assert.NotEmpty(t, result.Token)
	assert.NotEmpty(t, result.LastAuth)
	assert.NotEmpty(t, result.Uuid)
	assert.Equal(t, *data.UserUID, response.UserUID.String())
}
