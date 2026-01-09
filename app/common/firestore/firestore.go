package firestore

import (
	"context"
	"log"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
)

// ตัวแปร Global สำหรับเรียกใช้ Client จากที่อื่น
var Client *firestore.Client

// Init รับ projectID มาจาก Config
func Init(projectID string) {
	ctx := context.Background()

	// ใช้ ProjectID ที่ส่งเข้ามา
	conf := &firebase.Config{ProjectID: projectID}

	app, err := firebase.NewApp(ctx, conf)
	if err != nil {
		log.Fatalln("Error initializing app:", err)
	}

	client, err := app.Firestore(ctx)
	if err != nil {
		log.Fatalln("Error initializing firestore:", err)
	}

	Client = client
	log.Println("Firestore connected successfully")
}