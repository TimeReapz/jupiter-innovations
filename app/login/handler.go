package login

import (
	"context"
	"jupiter-innovations/app/common/firestore"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/api/iterator"
)

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func LoginHandler(c *gin.Context) {
	var req LoginRequest

	// 1. รับค่าและตรวจสอบ Input
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := context.Background()

	// 2. ค้นหา User จาก Email ใน Firestore
	// ใช้ Limit(1) เพื่อประสิทธิภาพ เพราะ Email ไม่ควรซ้ำกัน
	iter := firestore.Client.Collection("users").Where("email", "==", req.Email).Limit(1).Documents(ctx)
	
	doc, err := iter.Next()
	if err == iterator.Done {
		// กรณีไม่เจอ Email นี้ในระบบ
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}
	if err != nil {
		// กรณีเกิด Error อื่นๆ ตอน Query
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// 3. ดึงค่า Password ที่ Hash ไว้จาก Database
	data := doc.Data()
	storedPwd, ok := data["password"].(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user data"})
		return
	}

	// 4. ตรวจสอบ Password (เอาค่าที่ส่งมาเทียบกับ Hash)
	err = bcrypt.CompareHashAndPassword([]byte(storedPwd), []byte(req.Password))
	if err != nil {
		// กรณี Password ไม่ตรง
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// 5. Login สำเร็จ
	// ตรงนี้คุณสามารถเพิ่ม Logic การสร้าง JWT Token ได้ในอนาคต
	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"user_id": doc.Ref.ID,
		"email":   data["email"],
	})
}