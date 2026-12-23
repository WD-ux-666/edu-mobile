package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WD-ux-666/edu-mobile/backend/config"
	"github.com/WD-ux-666/edu-mobile/backend/models"
)

func GetProfile(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 1, "message": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": user})
}
