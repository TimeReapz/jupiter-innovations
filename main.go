package main

import (
	"jupiter-innovations/app"
	"jupiter-innovations/app/common/firestore"
	"jupiter-innovations/app/login"
	"jupiter-innovations/app/register"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. โหลด Config จาก YAML
	cfg := app.LoadConfig()

	// 2. ส่ง Project ID ไปเริ่มการเชื่อมต่อ Firestore
	firestore.Init(cfg.Firebase.ProjectID)
	defer firestore.Client.Close()

	r := gin.Default()

	// 3. Setup Routes
	r.POST("/register", register.RegisterHandler)
	r.POST("/login", login.LoginHandler)

	// 4. รัน Server ตาม Port ที่ระบุใน YAML
	r.Run(":" + cfg.Server.Port)
}