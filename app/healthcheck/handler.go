package healthcheck

import (
	"jupiter-innovations/app/common/firestore"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HealthCheckHandler(c *gin.Context) {
	// เช็คสถานะ Database เบื้องต้น (เช็คว่า Client ไม่เป็น nil)
	dbStatus := "disconnected"
	if firestore.Client != nil {
		dbStatus = "connected"
	}

	// ถ้า Database ต่อไม่ติด อาจจะ return 503 Service Unavailable ก็ได้
	// แต่ในที่นี้ขอ return 200 เพื่อบอกว่า Service นี้ "Alive" อยู่
	c.JSON(http.StatusOK, gin.H{
		"status":   "UP",
		"database": dbStatus,
	})
}