package web

import (
	"jsonEval/service/database"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateRouter(db database.Database) *gin.Engine {
	router := gin.Default()
	router.Handle("GET", "/ping", func(context *gin.Context) {
		context.JSON(200, gin.H{"message": "pong!"})
	})

	//TODO: Check that token has not already been registered (delete database entries older than x time)

	userController := UserController{db: db}
	router.Handle("POST", "/register", userController.handleRegister)

	return router
}

type RegisterRequest struct {
	Token    string
	Username string
	userUID  *uuid.UUID
}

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

	var userUUID uuid.UUID
	if body.userUID == nil {
		userUUID = uuid.New()
	} else {
		userUUID = *body.userUID
	}

	if body.Username == "" || body.Token == "" {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "missing required args"})
		return
	}

	user := database.User{
		Uuid:     userUUID.String(),
		Username: body.Username,
		Token:    body.Token,
		LastAuth: time.Now(),
	}
	u.db.Register(user)

	context.JSON(200, gin.H{
		"userUID": userUUID.String(),
	})
}
