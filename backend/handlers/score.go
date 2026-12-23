package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WD-ux-666/edu-mobile/backend/config"
	"github.com/WD-ux-666/edu-mobile/backend/models"
)

// 返回给前端的结构，字段名和小程序页面里用的保持一致

type ScoreItem struct {
	ID         uint     `json:"id"`
	CourseCode string   `json:"course_code"`
	Name       string   `json:"name"`
	Teacher    string   `json:"teacher"`
	Credit     float32  `json:"credit"`
	Term       string   `json:"term"` // 数据库里叫 semester，前端叫 term
	Score      *float64 `json:"score"`
}

func GetScores(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	q := config.DB.Preload("Course").Where("user_id = ?", userID)
	if s := c.Query("semester"); s != "" {
		q = q.Where("semester =?", s)
	}

	var rows []models.Score
	if err := q.Order("semester DESC, id ASC").Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 1, "message": "查询成绩失败"})
		return
	}

	items := make([]ScoreItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, ScoreItem{
			ID:         r.ID,
			CourseCode: r.Course.CourseCode,
			Name:       r.Course.Name,
			Teacher:    r.Course.Teacher,
			Credit:     r.Course.Credit,
			Term:       r.Semester,
			Score:      r.Score,
		})
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"list": items}})
}
