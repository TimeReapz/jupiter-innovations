package main

import (
	"jupiter-innovations/app"
	"jupiter-innovations/app/common/firestore"
	"jupiter-innovations/app/healthcheck"
	"jupiter-innovations/app/login"
	"jupiter-innovations/app/register"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := app.LoadConfig()

	firestore.Init(cfg.Firebase.ProjectID)
	defer firestore.Client.Close()

	r := gin.Default()

	// Setup Routes
	r.GET("/healthz", healthcheck.HealthCheckHandler)
	
	r.POST("/register", register.RegisterHandler)
	r.POST("/login", login.LoginHandler)

	r.Run(":" + cfg.Server.Port)
}