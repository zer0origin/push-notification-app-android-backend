package service

import (
	"context"
	"fmt"
	"log"

	"firebase.google.com/go/v4/messaging"
	"github.com/appleboy/go-fcm"
)

func SendNotification(title, body, image string) {
	ctx := context.Background()
	client, err := fcm.NewClient(
		ctx,
		fcm.WithCredentialsFile("./serviceAccountKey.json"),
	)

	if err != nil {
		log.Fatal(err)
		return
	}

	// Send to a single device
	token := "d-2atYu1TaGUGobe3M6sFX:APA91bEAxvCS_5sRMEsGlaewFBGoXZC5UOymc2LILgkp-9yphi5iC6j4zerq6i4PSwGvGchI7fXaofK0t-IdozhLpZ_u21GIpYGivIOWO5b6BvQ9_hzY15s"
	resp, err := client.Send(
		ctx,
		&messaging.Message{
			Token: token,
			Notification: &messaging.Notification{
				Title:    title,
				Body:     body,
				ImageURL: image,
			},
			Android: &messaging.AndroidConfig{
				Notification: &messaging.AndroidNotification{
					Sound: "false",
				},
			},
		},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Success:", resp.SuccessCount, "Failure:", resp.FailureCount)
}
