package web

import (
	"errors"
	"jsonEval/service/database"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserController struct {
	db database.Database
}

func (u UserController) handleRegister(context *gin.Context) {
	body := &RegisterRequest{}
	err := context.ShouldBindBodyWithJSON(body)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"Error": err.Error()})
		return
	}

	var userUidStr string
	if body.UserUID == nil {
		userUidStr = uuid.New().String()
	} else {
		userUidStr = *body.UserUID
	}

	if body.Username == "" || body.Token == "" {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "missing required args"})
		return
	}

	user := database.User{
		UserUid:  userUidStr,
		Username: &body.Username,
		Token:    &body.Token,
	}
	u.db.Register(user)

	context.JSON(200, gin.H{
		"userUID": userUidStr,
	})
}

func (u UserController) handleUpdate(context *gin.Context) {
	body := &UpdateRequest{}
	err := context.ShouldBindBodyWithJSON(body)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"Error": err.Error()})
		return
	}

	user := database.User{
		UserUid:  body.UserUID,
		Username: body.Username,
		Password: body.Password,
	}

	err = u.db.Update(user)
	if err != nil {
		if errors.Is(err, database.UserNotFound) {
			context.JSON(http.StatusNotFound, gin.H{"Error": err.Error()})
			return
		}

		context.JSON(http.StatusInternalServerError, gin.H{"Error": err.Error()})
	}
}
