package register

import (
	"context"
	"net/http"
	
	// Import path ใหม่
	"jupiter-innovations/app/common/firestore" 

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// ... (Struct เหมือนเดิม) ...

func RegisterHandler(c *gin.Context) {
	// ... (Code ส่วน Bind JSON เหมือนเดิม) ...

	// เรียกใช้ firebase.Client จาก package ใหม่
	_, _, err := firestore.Client.Collection("users").Add(context.Background(), map[string]interface{}{
		"email":    req.Email,
		"password": string(hashedPwd),
	})

    // ... (Code ส่วน response เหมือนเดิม) ...
}