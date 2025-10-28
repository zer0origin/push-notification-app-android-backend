package web

import (
	"jsonEval/service/database"

	"github.com/gin-gonic/gin"
)

func CreateRouter(db database.Database) *gin.Engine {
	router := gin.Default()
	router.Handle("GET", "/ping", func(context *gin.Context) {
		context.JSON(200, gin.H{"message": "pong!"})
	})

	//TODO: Check that token has not already been registered (delete database entries older than x time)

	userController := UserController{db: db}
	router.Handle("POST", "/register", userController.handleRegister)
	router.Handle("POST", "/update", userController.handleUpdate)

	return router
}
