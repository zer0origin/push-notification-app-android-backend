package main

import (
	"fmt"
	"jsonEval/service/database"
	"jsonEval/web"
	"os"
)

var (
	username = os.Getenv("USERNAME")
	password = os.Getenv("PASSWORD")
)

func main() {
	//arr, _ := scraper.GetTimetableArray(username, password)
	//fmt.Println(arr[0].Title)
	//fmt.Println(arr[0].Room)
	//fmt.Println(arr[0].Start)
	//fmt.Println(arr[0].End)

	//service.SendNotification(fmt.Sprintf("Next: %s", arr[0].Title), arr[0].Room, "")

	db := database.NewMemoryDatabase()
	router := web.CreateRouter(db)
	err := router.Run("localhost:8082")
	if err != nil {
		fmt.Printf("router encountered an issue during start: %v", err)
		return
	}
}
