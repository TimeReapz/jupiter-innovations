package register

import (
	"context"
	"jupiter-innovations/app/common/firestore" // Import Path ที่ถูกต้องตาม GitHub ของคุณ
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Struct สำหรับรับค่า JSON
type RegisterRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func RegisterHandler(c *gin.Context) {
	var req RegisterRequest

	// 1. รับค่าและตรวจสอบความถูกต้อง (Bind JSON)
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. เข้ารหัสรหัสผ่าน (Hash Password)
	// ใช้ bcrypt.DefaultCost เพื่อความปลอดภัยมาตรฐาน
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// 3. เตรียมข้อมูลที่จะบันทึก
	userData := map[string]interface{}{
		"email":      req.Email,
		"password":   string(hashedPwd),
		"created_at": time.Now(), // เพิ่มเวลาที่สมัครสมาชิก
	}

	// 4. บันทึกลง Firestore
	// เรียกใช้ firebase.Client ที่มาจาก package common/firebase
	ctx := context.Background()
	_, _, err = firestore.Client.Collection("users").Add(ctx, userData)

	if err != nil {
		// กรณีบันทึกไม่สำเร็จ
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save user to database"})
		return
	}

	// 5. ส่ง Response กลับเมื่อสำเร็จ (201 Created)
	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"email":   req.Email,
	})
}