package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/WD-ux-666/edu-mobile/backend/config"
	"github.com/WD-ux-666/edu-mobile/backend/models"
)

type AnnouncementItem struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	PublishedAt string `json:"published_at"`
}

func GetAnnouncements(c *gin.Context) {
	var rows []models.Announcement
	if err := config.DB.Order("published_at DESC").Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 1, "message": "查询公告失败"})
		return
	}

	items := make([]AnnouncementItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, AnnouncementItem{
			ID:          r.ID,
			Title:       r.Title,
			Category:    r.Category,
			PublishedAt: r.PublishedAt.Format("2006-01-02"),
		})
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"list": items}})
}

func GetAnnouncementsDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "公告ID错误"})
		return
	}

	var a models.Announcement
	if err := config.DB.First(&a, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 1, "message": "公告不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{
		"id":           a.ID,
		"title":        a.Title,
		"content":      a.Content,
		"category":     a.Category,
		"published_at": a.PublishedAt.Format("2006-01-02 15:04"),
	}})
}
