package test

import (
	"encoding/json"
	"jsonEval/service/database"
	"jsonEval/web"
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
		Data: map[string]*database.User{},
	}

	router := web.CreateRouter(&db)
	w := httptest.NewRecorder()

	data := &web.RegisterRequest{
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
	assert.NotEmpty(t, result.UserUid)
}

func TestGinRegisterWithUUID(t *testing.T) {
	db := database.MemoryDatabase{
		Data: map[string]*database.User{},
	}

	router := web.CreateRouter(&db)
	w := httptest.NewRecorder()

	data := &web.RegisterRequest{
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
	assert.NotEmpty(t, result.UserUid)
	assert.Equal(t, *data.UserUID, response.UserUID.String())
}

func TestGinUpdate(t *testing.T) {
	db := database.MemoryDatabase{
		Data: map[string]*database.User{},
	}

	router := web.CreateRouter(&db)
	w := httptest.NewRecorder()

	user := database.User{
		UserUid:  "1059d355-053b-4ea0-84a8-457a248aee3a",
		Username: func() *string { v := "TestAccount"; return &v }(),
		Password: func() *string { v := "OriginalPassword"; return &v }(),
		Token:    nil,
	}

	db.Data[user.UserUid] = &user

	data := &web.UpdateRequest{
		UserUID:  user.UserUid,
		Password: func() *string { v := "NewPassword"; return &v }(),
	}

	marshal, err := json.Marshal(data)
	require.NoError(t, err)

	router.ServeHTTP(w, httptest.NewRequest("POST", "/update", strings.NewReader(string(marshal))))
	assert.EqualValues(t, *db.Data[user.UserUid].Password, "NewPassword")
}
